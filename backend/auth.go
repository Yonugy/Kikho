package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

// --- credential rules (2026-11) -------------------------------------------
//
// Checked when an account is created or a value is changed. Accounts that
// already exist are never re-checked, so an older username that does not
// fit the rule below keeps working.

const (
	maxEmailLength    = 254
	minPasswordLength = 8
	// bcrypt only reads the first 72 bytes of a password. Longer ones are
	// refused with a clear message rather than silently cut short (or, as
	// before this check existed, failing with a 500 from the hash call).
	maxPasswordLength = 72
)

var usernamePattern = regexp.MustCompile(`^[A-Za-z0-9._-]{3,30}$`)

// normalizeEmail is applied everywhere an email comes in (signup, login,
// forgot password, change email), so "Me@Example.com " and
// "me@example.com" are the same account. Stored emails are lowercase too
// (see migrations/00002_accounts.sql).
func normalizeEmail(raw string) string {
	return strings.ToLower(strings.TrimSpace(raw))
}

func validEmail(email string) bool {
	if email == "" || len(email) > maxEmailLength || strings.ContainsAny(email, " \t\r\n") {
		return false
	}
	at := strings.Index(email, "@")
	return at > 0 && at == strings.LastIndex(email, "@") && at < len(email)-1
}

// passwordProblem returns "" when the password is acceptable, otherwise
// the sentence to show.
func passwordProblem(password string) string {
	if len(password) < minPasswordLength || len(password) > maxPasswordLength {
		return "Password must be 8 to 72 characters."
	}
	return ""
}

func isUniqueViolation(err error) bool {
	var pqErr *pq.Error
	return errors.As(err, &pqErr) && pqErr.Code == "23505"
}

// A real bcrypt hash of a throwaway value. Login compares against it when
// the email has no account, so "no such email" takes as long as "wrong
// password" and the two cannot be told apart by timing.
var (
	dummyHashOnce sync.Once
	dummyHash     []byte
)

func burnPasswordCheck(password string) {
	dummyHashOnce.Do(func() {
		dummyHash, _ = bcrypt.GenerateFromPassword([]byte("keycount-timing-placeholder"), bcrypt.DefaultCost)
	})
	_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(password))
}

type signupRequest struct {
	Email    string `json:"email"`
	Username string `json:"username"`
	Password string `json:"password"`
	// Must be true (2026-11). See terms.go.
	AcceptTerms bool `json:"accept_terms"`
}

type authResponse struct {
	Token        string `json:"token"`
	RefreshToken string `json:"refresh_token"`
	UserID       int64  `json:"user_id"`
	Username     string `json:"username"`
	// Added 2026-11. Older agents ignore it. false means "signed in, but
	// some features stay off until the emailed link is opened" -- sign-in
	// itself is never refused for an unverified email.
	EmailVerified bool `json:"email_verified"`
}

func (s *Server) handleSignup(w http.ResponseWriter, r *http.Request) {
	var req signupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	email := normalizeEmail(req.Email)
	username := strings.TrimSpace(req.Username)
	if !validEmail(email) {
		writeErrorCode(w, http.StatusBadRequest, codeValidation, "Enter a valid email address.")
		return
	}
	if !usernamePattern.MatchString(username) {
		writeErrorCode(w, http.StatusBadRequest, codeValidation, "Username must be 3 to 30 characters: letters, numbers, dot, underscore or hyphen.")
		return
	}
	if msg := passwordProblem(req.Password); msg != "" {
		writeErrorCode(w, http.StatusBadRequest, codeValidation, msg)
		return
	}
	if !req.AcceptTerms {
		writeErrorCode(w, http.StatusBadRequest, codeTermsNotAccepted, s.termsNotAcceptedMessage())
		return
	}

	// Counted only once the form itself is valid, so a typo does not use
	// up an attempt.
	if ok, wait := s.authLimiter.allow("signup-ip:"+s.clientIP(r), ruleSignupIP); !ok {
		writeRateLimited(w, wait)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not hash password")
		return
	}

	// email_verified_at is left NULL: a new account starts unverified.
	// The terms acceptance is recorded with the account (terms.go).
	var userID int64
	err = s.DB.QueryRowContext(r.Context(),
		`INSERT INTO users (email, username, password_hash, terms_accepted_at, terms_version)
		 VALUES ($1, $2, $3, now(), $4) RETURNING id`,
		email, username, string(hash), TermsVersion,
	).Scan(&userID)
	if isUniqueViolation(err) {
		writeErrorCode(w, http.StatusConflict, codeConflict, "email or username already in use")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create account")
		return
	}

	access, refresh, err := s.issueTokenPair(r.Context(), userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not issue token")
		return
	}

	// The account exists and is signed in either way. If the link cannot
	// be created or sent, the user can ask for another one from the
	// dashboard ("Resend").
	if token, err := createEmailToken(r.Context(), s.DB, userID, purposeVerifyEmail, "", verifyEmailTTL); err != nil {
		log.Printf("signup: could not create verification token for user %d: %v", userID, err)
	} else {
		s.sendEmail(s.verifyEmailMessage(email, username, token))
	}

	writeJSON(w, http.StatusCreated, authResponse{Token: access, RefreshToken: refresh, UserID: userID, Username: username, EmailVerified: false})
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	email := normalizeEmail(req.Email)
	if email == "" || req.Password == "" {
		writeErrorCode(w, http.StatusBadRequest, codeValidation, "Enter your email and password.")
		return
	}
	if len(email) > maxEmailLength {
		email = email[:maxEmailLength]
	}

	// Two limits. Per IP: every attempt counts. Per email: only failures
	// count, and a correct password clears them, so one person mistyping
	// is not locked out for long but guessing at one account is.
	if ok, wait := s.authLimiter.allow("login-ip:"+s.clientIP(r), ruleLoginIP); !ok {
		writeRateLimited(w, wait)
		return
	}
	failKey := "login-fail:" + email
	if blocked, wait := s.authLimiter.blocked(failKey, ruleLoginFailEmail); blocked {
		writeRateLimited(w, wait)
		return
	}

	// Unknown email and wrong password give the same answer, and take the
	// same time (burnPasswordCheck), so this endpoint cannot be used to
	// find out which emails have accounts.
	var userID int64
	var username, hash string
	var verifiedAt sql.NullTime
	err := s.DB.QueryRowContext(r.Context(),
		`SELECT id, username, password_hash, email_verified_at FROM users WHERE email = $1`, email,
	).Scan(&userID, &username, &hash, &verifiedAt)
	if err == sql.ErrNoRows {
		burnPasswordCheck(req.Password)
		s.authLimiter.record(failKey, ruleLoginFailEmail)
		writeErrorCode(w, http.StatusUnauthorized, codeInvalidCredentials, "invalid email or password")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not look up account")
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.Password)); err != nil {
		s.authLimiter.record(failKey, ruleLoginFailEmail)
		writeErrorCode(w, http.StatusUnauthorized, codeInvalidCredentials, "invalid email or password")
		return
	}
	s.authLimiter.clear(failKey)

	access, refresh, err := s.issueTokenPair(r.Context(), userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not issue token")
		return
	}

	writeJSON(w, http.StatusOK, authResponse{Token: access, RefreshToken: refresh, UserID: userID, Username: username, EmailVerified: verifiedAt.Valid})
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

// handleRefresh serves POST /v1/auth/refresh -- no bearer auth of its own,
// the refresh token in the body IS the credential (same trust model as a
// device token). Rotates on every use: the presented token is revoked and
// a brand new (access, refresh) pair is issued, rather than minting a
// fresh access token off the same refresh token indefinitely. That means a
// stolen-but-unused refresh token becomes useless the moment the real
// client refreshes again (its own next refresh attempt fails with "already
// used"), which is the standard signal that a token has leaked -- see the
// note on refresh_tokens in db.go.
func (s *Server) handleRefresh(w http.ResponseWriter, r *http.Request) {
	var req refreshRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.RefreshToken == "" {
		writeError(w, http.StatusBadRequest, "refresh_token is required")
		return
	}

	hash := hashToken(req.RefreshToken)

	ctx := r.Context()
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not start transaction")
		return
	}
	defer tx.Rollback() //nolint:errcheck -- no-op once committed

	var tokenID, userID int64
	var expiresAt time.Time
	var revokedAt sql.NullTime
	err = tx.QueryRowContext(ctx,
		`SELECT id, user_id, expires_at, revoked_at FROM refresh_tokens WHERE token_hash = $1`, hash,
	).Scan(&tokenID, &userID, &expiresAt, &revokedAt)
	if err == sql.ErrNoRows {
		writeError(w, http.StatusUnauthorized, "invalid refresh token")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not look up refresh token")
		return
	}
	if revokedAt.Valid {
		writeError(w, http.StatusUnauthorized, "refresh token already used")
		return
	}
	if time.Now().After(expiresAt) {
		writeError(w, http.StatusUnauthorized, "refresh token expired")
		return
	}

	var username string
	var verifiedAt sql.NullTime
	if err := tx.QueryRowContext(ctx, `SELECT username, email_verified_at FROM users WHERE id = $1`, userID).Scan(&username, &verifiedAt); err != nil {
		writeError(w, http.StatusInternalServerError, "could not load user")
		return
	}

	if _, err := tx.ExecContext(ctx, `UPDATE refresh_tokens SET revoked_at = now() WHERE id = $1`, tokenID); err != nil {
		writeError(w, http.StatusInternalServerError, "could not revoke refresh token")
		return
	}

	newRefresh, err := issueRefreshTokenTx(ctx, tx, userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not issue refresh token")
		return
	}

	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "could not commit transaction")
		return
	}

	access, err := s.issueAccessToken(userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not issue token")
		return
	}

	writeJSON(w, http.StatusOK, authResponse{Token: access, RefreshToken: newRefresh, UserID: userID, Username: username, EmailVerified: verifiedAt.Valid})
}

// accessTokenTTL is deliberately short -- the whole point of adding a
// refresh flow (2026-09-02, the multi-user/leaderboards phase) is that a
// leaked access token now only has a 15-minute blast radius instead of the
// old flat 7 days, since other people's browsers/devices are talking to
// this API for the first time as of this phase. refreshTokenTTL is the
// "how long can you stay signed in without re-entering your password"
// window -- 30 days, rotated on every use (see handleRefresh).
const (
	accessTokenTTL  = 15 * time.Minute
	refreshTokenTTL = 30 * 24 * time.Hour
)

// issueTokenPair is the entry point used by signup/login -- there's no
// existing refresh_tokens row to revoke yet (unlike handleRefresh's
// rotation), so it just issues fresh access + refresh tokens straight
// against s.DB.
func (s *Server) issueTokenPair(ctx context.Context, userID int64) (access, refresh string, err error) {
	access, err = s.issueAccessToken(userID)
	if err != nil {
		return "", "", err
	}
	refresh, err = issueRefreshTokenTx(ctx, s.DB, userID)
	if err != nil {
		return "", "", err
	}
	return access, refresh, nil
}

// issueAccessToken hands back a short-lived JWT -- see accessTokenTTL.
func (s *Server) issueAccessToken(userID int64) (string, error) {
	claims := jwt.MapClaims{
		"sub": userID,
		"exp": time.Now().Add(accessTokenTTL).Unix(),
		"iat": time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.JWTSecret)
}

// dbTx is satisfied by both *sql.DB and *sql.Tx -- issueRefreshTokenTx runs
// either as its own implicit transaction (signup/login, via s.DB) or as
// part of an existing one (handleRefresh's rotation, via its own tx), the
// same pattern the rest of this codebase uses for ExecContext on either
// interchangeably.
type dbTx interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// issueRefreshTokenTx generates a fresh opaque refresh token (the same
// randomToken() helper devices.go uses for device tokens), stores its hash
// (never the raw value -- see db.go's note on refresh_tokens), and returns
// the raw token for the response body. The raw value is the only place it
// ever exists outside the client -- it can't be recovered from the stored
// hash, same as a device token or a bcrypt'd password.
func issueRefreshTokenTx(ctx context.Context, db dbTx, userID int64) (string, error) {
	raw, err := randomToken(32)
	if err != nil {
		return "", err
	}
	_, err = db.ExecContext(ctx,
		`INSERT INTO refresh_tokens (user_id, token_hash, expires_at) VALUES ($1, $2, $3)`,
		userID, hashToken(raw), time.Now().Add(refreshTokenTTL),
	)
	if err != nil {
		return "", err
	}
	return raw, nil
}

func hashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

type ctxKey string

const (
	userIDKey       ctxKey = "user_id"
	userVerifiedKey ctxKey = "user_email_verified"
)

// requireUser wraps a handler so it only runs for requests carrying a valid
// "Authorization: Bearer <jwt>" header issued by issueAccessToken, and
// exposes the authenticated user's id via userIDKey in the request context.
//
// Since 2026-11 it also looks the user up on every request (one primary
// key read, the same cost requireDevice has always paid). That is what
// makes two things take effect at once instead of up to 15 minutes later,
// when the access token would have expired by itself:
//   - a deleted account: no row, so the token is refused;
//   - a password reset or change: the token was issued before
//     sessions_valid_after, so it is refused with code session_ended.
//
// It also puts "is this email verified" in the context for requireVerified.
func (s *Server) requireUser(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if !strings.HasPrefix(authHeader, "Bearer ") {
			writeError(w, http.StatusUnauthorized, "missing bearer token")
			return
		}
		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")

		token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
			return s.JWTSecret, nil
		})
		if err != nil || !token.Valid {
			writeError(w, http.StatusUnauthorized, "invalid or expired token")
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			writeError(w, http.StatusUnauthorized, "invalid token claims")
			return
		}
		sub, ok := claims["sub"].(float64)
		if !ok {
			writeError(w, http.StatusUnauthorized, "invalid token subject")
			return
		}

		userID := int64(sub)

		var validAfter time.Time
		var verifiedAt sql.NullTime
		err = s.DB.QueryRowContext(r.Context(),
			`SELECT sessions_valid_after, email_verified_at FROM users WHERE id = $1`, userID,
		).Scan(&validAfter, &verifiedAt)
		if err == sql.ErrNoRows {
			writeErrorCode(w, http.StatusUnauthorized, codeSessionEnded, "This account no longer exists.")
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not check session")
			return
		}
		// iat is whole seconds and sessions_valid_after is stored cut to
		// the second (see endAllSessions), so a token issued in the same
		// second as the cut-off is still accepted. That is what lets
		// "change password" hand this browser a fresh token straight away.
		iat, _ := claims["iat"].(float64)
		if time.Unix(int64(iat), 0).Before(validAfter) {
			writeErrorCode(w, http.StatusUnauthorized, codeSessionEnded, "You were signed out. Please sign in again.")
			return
		}

		ctx := context.WithValue(r.Context(), userIDKey, userID)
		ctx = context.WithValue(ctx, userVerifiedKey, verifiedAt.Valid)
		next(w, r.WithContext(ctx))
	}
}

// requireVerified goes inside requireUser and refuses users whose email is
// not verified yet. 403, not 401: the session is fine, the feature is
// what is locked (and the web app treats every 401 as "session expired").
func (s *Server) requireVerified(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if verified, _ := r.Context().Value(userVerifiedKey).(bool); !verified {
			writeErrorCode(w, http.StatusForbidden, codeEmailNotVerified, "Verify your email to use this. Check your inbox for the link, or resend it from the dashboard.")
			return
		}
		next(w, r)
	}
}

// viewerID is for pages anyone may open but that show more to some
// signed-in users (the profile page, 2026-12). It runs the same checks
// as requireUser, but a missing, bad, expired or ended token just means
// "signed out" (ok false). It never answers 401, because the website
// clears the session on any 401 and a visitor reading someone's profile
// must not be signed out by it.
func (s *Server) viewerID(r *http.Request) (userID int64, ok bool) {
	authHeader := r.Header.Get("Authorization")
	if !strings.HasPrefix(authHeader, "Bearer ") {
		return 0, false
	}
	token, err := jwt.Parse(strings.TrimPrefix(authHeader, "Bearer "), func(t *jwt.Token) (interface{}, error) {
		return s.JWTSecret, nil
	})
	if err != nil || !token.Valid {
		return 0, false
	}
	claims, isMap := token.Claims.(jwt.MapClaims)
	if !isMap {
		return 0, false
	}
	sub, isNum := claims["sub"].(float64)
	if !isNum {
		return 0, false
	}
	var validAfter time.Time
	if err := s.DB.QueryRowContext(r.Context(),
		`SELECT sessions_valid_after FROM users WHERE id = $1`, int64(sub),
	).Scan(&validAfter); err != nil {
		return 0, false
	}
	iat, _ := claims["iat"].(float64)
	if time.Unix(int64(iat), 0).Before(validAfter) {
		return 0, false
	}
	return int64(sub), true
}

// endAllSessions signs the user out everywhere: every refresh token is
// revoked, and access tokens issued before `at` stop being accepted (see
// requireUser). `at` comes from this server's clock, the same clock that
// stamps a token's iat, and is cut to the second to match iat.
func endAllSessions(ctx context.Context, db dbQuerier, userID int64, at time.Time) error {
	if err := revokeAllRefreshTokens(ctx, db, userID); err != nil {
		return err
	}
	_, err := db.ExecContext(ctx,
		`UPDATE users SET sessions_valid_after = $1 WHERE id = $2`, at.Truncate(time.Second), userID)
	return err
}

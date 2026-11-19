package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// Account features for real users (2026-11): forgot / reset password,
// email verification, change password, change email, delete account.
// The README's "Accounts and sign-in" section walks through every
// scenario below in plain language.
//
// Status codes used here, and why:
//   400  the request itself is wrong (bad form value, or a link that is
//        invalid, expired or already used)
//   403  signed in, but the current password given was wrong, or the
//        email is not verified. Never 401 for these: the web app treats
//        every 401 as "your session expired" and signs the user out.
//   409  the email is already taken
//   429  too many attempts (see authlimit.go)

const invalidLinkMessage = "This link is invalid or has expired. Please request a new one."

// --- forgot / reset password ----------------------------------------------

type forgotPasswordRequest struct {
	Email string `json:"email"`
}

// handleForgotPassword serves POST /v1/auth/forgot-password.
//
// The answer is the same whether or not the email has an account: same
// status, same body, same timing. Everything that differs (looking the
// user up, creating the token, sending the email) happens in the
// background after the response has been decided, so nothing about the
// response can be used to find out which emails are registered. The
// per-email limit is counted on the typed address for the same reason.
func (s *Server) handleForgotPassword(w http.ResponseWriter, r *http.Request) {
	var req forgotPasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	email := normalizeEmail(req.Email)
	if !validEmail(email) {
		writeErrorCode(w, http.StatusBadRequest, codeValidation, "Enter a valid email address.")
		return
	}

	if ok, wait := s.authLimiter.allow("forgot-ip:"+s.clientIP(r), ruleForgotIP); !ok {
		writeRateLimited(w, wait)
		return
	}
	if ok, wait := s.authLimiter.allow("forgot-email:"+email, ruleForgotEmail); !ok {
		writeRateLimited(w, wait)
		return
	}

	work := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		var userID int64
		var username string
		err := s.DB.QueryRowContext(ctx, `SELECT id, username FROM users WHERE email = $1`, email).Scan(&userID, &username)
		if err == sql.ErrNoRows {
			return // no account: nothing is sent, and nothing reveals that
		}
		if err != nil {
			log.Printf("forgot-password: lookup failed: %v", err)
			return
		}
		token, err := createEmailToken(ctx, s.DB, userID, purposeResetPassword, "", resetPasswordTTL)
		if err != nil {
			log.Printf("forgot-password: could not create token for user %d: %v", userID, err)
			return
		}
		s.sendEmail(s.resetPasswordMessage(email, username, token))
	}
	if s.SyncEmail {
		work()
	} else {
		go work()
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"status":  "ok",
		"message": "If that email has a KeyCount account, a reset link is on its way.",
	})
}

type resetPasswordRequest struct {
	Token       string `json:"token"`
	NewPassword string `json:"new_password"`
}

// handleResetPassword serves POST /v1/auth/reset-password. In one
// transaction: accept the link (once), set the new password, sign the
// user out everywhere, and cancel any other reset links. Device tokens
// are left alone on purpose: they can only upload counts, and revoking
// them would silently stop tracking on every computer. A user who wants
// a device gone removes it from Settings.
func (s *Server) handleResetPassword(w http.ResponseWriter, r *http.Request) {
	var req resetPasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if ok, wait := s.authLimiter.allow("token-ip:"+s.clientIP(r), ruleTokenIP); !ok {
		writeRateLimited(w, wait)
		return
	}
	// Checked before the link is used up, so a too-short password does
	// not burn the link.
	if msg := passwordProblem(req.NewPassword); msg != "" {
		writeErrorCode(w, http.StatusBadRequest, codeValidation, msg)
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not hash password")
		return
	}

	ctx := r.Context()
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not start transaction")
		return
	}
	defer tx.Rollback() //nolint:errcheck -- no-op once committed

	userID, _, ok, err := consumeEmailToken(ctx, tx, req.Token, purposeResetPassword)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not check the link")
		return
	}
	if !ok {
		writeErrorCode(w, http.StatusBadRequest, codeInvalidToken, invalidLinkMessage)
		return
	}

	// Opening a link sent to the address also proves the address is
	// theirs, so an unverified email becomes verified here.
	var email, username string
	err = tx.QueryRowContext(ctx,
		`UPDATE users SET password_hash = $1, email_verified_at = COALESCE(email_verified_at, now())
		 WHERE id = $2 RETURNING email, username`,
		string(hash), userID,
	).Scan(&email, &username)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not update password")
		return
	}
	if err := endAllSessions(ctx, tx, userID, time.Now()); err != nil {
		writeError(w, http.StatusInternalServerError, "could not end sessions")
		return
	}
	// Other reset links, and any pending change of email, stop working.
	// An email change started by someone who knew the old password must
	// not survive the reset.
	if err := cancelEmailTokens(ctx, tx, userID, purposeResetPassword, purposeChangeEmail); err != nil {
		writeError(w, http.StatusInternalServerError, "could not cancel other links")
		return
	}
	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "could not commit transaction")
		return
	}

	// A fresh start for this account's failed-login count too.
	s.authLimiter.clear("login-fail:" + email)
	s.sendEmail(s.passwordChangedMessage(email, username))
	writeJSON(w, http.StatusOK, map[string]string{"status": "password_reset"})
}

// --- email verification -----------------------------------------------------

type tokenRequest struct {
	Token string `json:"token"`
}

// handleVerifyEmail serves POST /v1/auth/verify-email. No sign-in needed:
// the link may be opened on a different device than the one that signed up.
func (s *Server) handleVerifyEmail(w http.ResponseWriter, r *http.Request) {
	var req tokenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if ok, wait := s.authLimiter.allow("token-ip:"+s.clientIP(r), ruleTokenIP); !ok {
		writeRateLimited(w, wait)
		return
	}

	ctx := r.Context()
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not start transaction")
		return
	}
	defer tx.Rollback() //nolint:errcheck -- no-op once committed

	userID, _, ok, err := consumeEmailToken(ctx, tx, req.Token, purposeVerifyEmail)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not check the link")
		return
	}
	if !ok {
		writeErrorCode(w, http.StatusBadRequest, codeInvalidToken, invalidLinkMessage)
		return
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE users SET email_verified_at = COALESCE(email_verified_at, now()) WHERE id = $1`, userID,
	); err != nil {
		writeError(w, http.StatusInternalServerError, "could not verify email")
		return
	}
	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "could not commit transaction")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "verified"})
}

// handleResendVerification serves POST /v1/auth/resend-verification for
// the signed-in user. A new link cancels the previous one.
func (s *Server) handleResendVerification(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(userIDKey).(int64)

	var email, username string
	var verifiedAt sql.NullTime
	err := s.DB.QueryRowContext(r.Context(),
		`SELECT email, username, email_verified_at FROM users WHERE id = $1`, userID,
	).Scan(&email, &username, &verifiedAt)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load account")
		return
	}
	if verifiedAt.Valid {
		writeJSON(w, http.StatusOK, map[string]string{"status": "already_verified"})
		return
	}

	if ok, wait := s.authLimiter.allow("resend-ip:"+s.clientIP(r), ruleResendIP); !ok {
		writeRateLimited(w, wait)
		return
	}
	if ok, wait := s.authLimiter.allow("resend-user:"+strconv.FormatInt(userID, 10), ruleResendUser); !ok {
		writeRateLimited(w, wait)
		return
	}

	token, err := createEmailToken(r.Context(), s.DB, userID, purposeVerifyEmail, "", verifyEmailTTL)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create a new link")
		return
	}
	s.sendEmail(s.verifyEmailMessage(email, username, token))
	writeJSON(w, http.StatusOK, map[string]string{"status": "sent"})
}

// --- signed-in account changes ---------------------------------------------

// checkCurrentPassword is shared by change password, change email and
// delete account. It writes the response itself when the check fails and
// returns ok=false. Wrong guesses are limited per user.
func (s *Server) checkCurrentPassword(w http.ResponseWriter, r *http.Request, userID int64, password string) (email, username string, ok bool) {
	key := "password-user:" + strconv.FormatInt(userID, 10)
	if blocked, wait := s.authLimiter.blocked(key, rulePasswordUser); blocked {
		writeRateLimited(w, wait)
		return "", "", false
	}
	var hash string
	err := s.DB.QueryRowContext(r.Context(),
		`SELECT email, username, password_hash FROM users WHERE id = $1`, userID,
	).Scan(&email, &username, &hash)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load account")
		return "", "", false
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		s.authLimiter.record(key, rulePasswordUser)
		writeErrorCode(w, http.StatusForbidden, codeWrongPassword, "That password is not correct.")
		return "", "", false
	}
	s.authLimiter.clear(key)
	return email, username, true
}

type changePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

// handleChangePassword serves POST /v1/me/change-password. Every session
// is ended, including this one, and this browser is handed a fresh token
// pair in the response so it stays signed in while all others are out.
func (s *Server) handleChangePassword(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(userIDKey).(int64)

	var req changePasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if msg := passwordProblem(req.NewPassword); msg != "" {
		writeErrorCode(w, http.StatusBadRequest, codeValidation, msg)
		return
	}
	email, username, ok := s.checkCurrentPassword(w, r, userID, req.CurrentPassword)
	if !ok {
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not hash password")
		return
	}

	ctx := r.Context()
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not start transaction")
		return
	}
	defer tx.Rollback() //nolint:errcheck -- no-op once committed

	if _, err := tx.ExecContext(ctx, `UPDATE users SET password_hash = $1 WHERE id = $2`, string(hash), userID); err != nil {
		writeError(w, http.StatusInternalServerError, "could not update password")
		return
	}
	if err := endAllSessions(ctx, tx, userID, time.Now()); err != nil {
		writeError(w, http.StatusInternalServerError, "could not end sessions")
		return
	}
	// A reset link still waiting in an inbox, or a pending change of
	// email, stops working once the password has changed.
	if err := cancelEmailTokens(ctx, tx, userID, purposeResetPassword, purposeChangeEmail); err != nil {
		writeError(w, http.StatusInternalServerError, "could not cancel waiting links")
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
	verified, _ := r.Context().Value(userVerifiedKey).(bool)
	s.sendEmail(s.passwordChangedMessage(email, username))
	writeJSON(w, http.StatusOK, authResponse{Token: access, RefreshToken: newRefresh, UserID: userID, Username: username, EmailVerified: verified})
}

type changeEmailRequest struct {
	Password string `json:"password"`
	NewEmail string `json:"new_email"`
}

// handleChangeEmail serves POST /v1/me/change-email. Nothing changes yet:
// a link goes to the NEW address, and the account only switches when that
// link is opened (handleConfirmEmailChange). The current address gets a
// notice so an owner who did not ask for this finds out.
func (s *Server) handleChangeEmail(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(userIDKey).(int64)

	var req changeEmailRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	newEmail := normalizeEmail(req.NewEmail)
	if !validEmail(newEmail) {
		writeErrorCode(w, http.StatusBadRequest, codeValidation, "Enter a valid email address.")
		return
	}
	currentEmail, username, ok := s.checkCurrentPassword(w, r, userID, req.Password)
	if !ok {
		return
	}
	// Without this the person would be told their own address is "already
	// in use", which reads as if someone else has it.
	if newEmail == currentEmail {
		writeErrorCode(w, http.StatusBadRequest, codeValidation, "That is already your email.")
		return
	}

	var taken bool
	if err := s.DB.QueryRowContext(r.Context(),
		`SELECT EXISTS (SELECT 1 FROM users WHERE email = $1)`, newEmail,
	).Scan(&taken); err != nil {
		writeError(w, http.StatusInternalServerError, "could not check email")
		return
	}
	if taken {
		writeErrorCode(w, http.StatusConflict, codeConflict, "That email is already in use.")
		return
	}

	token, err := createEmailToken(r.Context(), s.DB, userID, purposeChangeEmail, newEmail, changeEmailTTL)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create the confirmation link")
		return
	}
	s.sendEmail(s.confirmEmailChangeMessage(newEmail, username, token))
	s.sendEmail(s.emailChangeRequestedMessage(currentEmail, username, newEmail))
	writeJSON(w, http.StatusOK, map[string]string{"status": "sent", "pending_email": newEmail})
}

// handleConfirmEmailChange serves POST /v1/auth/confirm-email-change, the
// link sent to the new address. No sign-in needed.
func (s *Server) handleConfirmEmailChange(w http.ResponseWriter, r *http.Request) {
	var req tokenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if ok, wait := s.authLimiter.allow("token-ip:"+s.clientIP(r), ruleTokenIP); !ok {
		writeRateLimited(w, wait)
		return
	}

	ctx := r.Context()
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not start transaction")
		return
	}
	defer tx.Rollback() //nolint:errcheck -- no-op once committed

	userID, newEmail, ok, err := consumeEmailToken(ctx, tx, req.Token, purposeChangeEmail)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not check the link")
		return
	}
	if !ok || newEmail == "" {
		writeErrorCode(w, http.StatusBadRequest, codeInvalidToken, invalidLinkMessage)
		return
	}

	var oldEmail, username string
	if err := tx.QueryRowContext(ctx, `SELECT email, username FROM users WHERE id = $1`, userID).Scan(&oldEmail, &username); err != nil {
		writeError(w, http.StatusInternalServerError, "could not load account")
		return
	}
	// Opening the link proves the new address, so it is verified from the
	// start. The unique rule on users.email is the final word if someone
	// else took the address between the request and this click.
	_, err = tx.ExecContext(ctx,
		`UPDATE users SET email = $1, email_verified_at = now() WHERE id = $2`, newEmail, userID)
	if isUniqueViolation(err) {
		writeErrorCode(w, http.StatusConflict, codeConflict, "That email is now used by another account. Your email was not changed.")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not change email")
		return
	}
	// Every other unused link was sent to the old address, which may not
	// be the user's any more, so none of them may keep working.
	if err := cancelEmailTokens(ctx, tx, userID); err != nil {
		writeError(w, http.StatusInternalServerError, "could not cancel old links")
		return
	}
	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "could not commit transaction")
		return
	}

	s.sendEmail(s.emailChangedMessage(oldEmail, username, newEmail))
	writeJSON(w, http.StatusOK, map[string]string{"status": "email_changed", "email": newEmail})
}

type deleteAccountRequest struct {
	Password string `json:"password"`
}

// handleDeleteAccount serves POST /v1/me/delete-account (POST rather than
// DELETE because it carries the password in a body).
//
// Deleting the users row removes, through ON DELETE CASCADE, every row
// that belongs to the user:
//
//	devices            every registered computer (their tokens stop working)
//	activity_buckets   all per-minute counts
//	daily_rollups      all per-day totals
//	streaks            current and longest streak
//	refresh_tokens     every signed-in session
//	friendships        friends and pending requests, in both directions
//	email_tokens       any unused emailed links
//
// Nothing is kept. What the desktop app stored on the user's own
// computers is not reachable from here and is not touched.
func (s *Server) handleDeleteAccount(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(userIDKey).(int64)

	var req deleteAccountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	email, username, ok := s.checkCurrentPassword(w, r, userID, req.Password)
	if !ok {
		return
	}

	if _, err := s.DB.ExecContext(r.Context(), `DELETE FROM users WHERE id = $1`, userID); err != nil {
		writeError(w, http.StatusInternalServerError, "could not delete account")
		return
	}
	s.sendEmail(s.accountDeletedMessage(email, username))
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

package main

import (
	"context"
	"database/sql"
	"time"
)

// Emailed links (2026-11): verify email, reset password, confirm a change
// of email. One table, email_tokens, with a purpose column.
//
// The same rules as refresh tokens apply: the link carries a random token,
// the database stores only its SHA-256 hash, so a leaked row cannot be
// turned back into a working link. On top of that every token is
//
//   - single use: used_at is set the moment it is accepted, in the same
//     statement that checks it, so two requests racing with the same link
//     cannot both win;
//   - expiring: see the lifetimes below;
//   - replaced by a newer one: asking for a new link of the same kind
//     cancels the older unused ones.

const (
	purposeVerifyEmail   = "verify_email"
	purposeResetPassword = "reset_password"
	purposeChangeEmail   = "change_email"

	verifyEmailTTL   = 24 * time.Hour
	resetPasswordTTL = time.Hour
	changeEmailTTL   = time.Hour
)

// dbQuerier is the read+write subset shared by *sql.DB and *sql.Tx.
type dbQuerier interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// createEmailToken cancels the user's older unused tokens of this purpose
// and stores a new one. Returns the raw token for the link. newEmail is
// only used for purposeChangeEmail.
func createEmailToken(ctx context.Context, db dbQuerier, userID int64, purpose, newEmail string, ttl time.Duration) (string, error) {
	if _, err := db.ExecContext(ctx,
		`UPDATE email_tokens SET used_at = now() WHERE user_id = $1 AND purpose = $2 AND used_at IS NULL`,
		userID, purpose,
	); err != nil {
		return "", err
	}
	raw, err := randomToken(32)
	if err != nil {
		return "", err
	}
	var newEmailArg any
	if newEmail != "" {
		newEmailArg = newEmail
	}
	_, err = db.ExecContext(ctx,
		`INSERT INTO email_tokens (user_id, purpose, token_hash, new_email, expires_at) VALUES ($1, $2, $3, $4, $5)`,
		userID, purpose, hashToken(raw), newEmailArg, time.Now().Add(ttl),
	)
	if err != nil {
		return "", err
	}
	return raw, nil
}

// consumeEmailToken accepts a token exactly once. It returns ok=false for
// a token that does not exist, is for another purpose, was already used,
// was cancelled by a newer one, or has expired. Callers answer all of
// those with the same message on purpose.
func consumeEmailToken(ctx context.Context, db dbQuerier, raw, purpose string) (userID int64, newEmail string, ok bool, err error) {
	if raw == "" {
		return 0, "", false, nil
	}
	var newEmailCol sql.NullString
	err = db.QueryRowContext(ctx,
		`UPDATE email_tokens SET used_at = now()
		 WHERE token_hash = $1 AND purpose = $2 AND used_at IS NULL AND expires_at > now()
		 RETURNING user_id, new_email`,
		hashToken(raw), purpose,
	).Scan(&userID, &newEmailCol)
	if err == sql.ErrNoRows {
		return 0, "", false, nil
	}
	if err != nil {
		return 0, "", false, err
	}
	return userID, newEmailCol.String, true, nil
}

// cancelEmailTokens makes every unused link of the given purposes stop
// working at once (all purposes when none are given). Used whenever an
// account change makes waiting links unsafe to leave alive:
//   - password reset or change: reset links and email-change links, so a
//     link requested before the change (possibly by someone who knew the
//     old password) cannot be used after it;
//   - email change confirmed: every link, since they were sent to the old
//     address, which may no longer belong to the user.
func cancelEmailTokens(ctx context.Context, db dbQuerier, userID int64, purposes ...string) error {
	if len(purposes) == 0 {
		_, err := db.ExecContext(ctx,
			`UPDATE email_tokens SET used_at = now() WHERE user_id = $1 AND used_at IS NULL`, userID)
		return err
	}
	for _, p := range purposes {
		if _, err := db.ExecContext(ctx,
			`UPDATE email_tokens SET used_at = now() WHERE user_id = $1 AND purpose = $2 AND used_at IS NULL`,
			userID, p,
		); err != nil {
			return err
		}
	}
	return nil
}

// revokeAllRefreshTokens ends every stay-signed-in session for the user.
func revokeAllRefreshTokens(ctx context.Context, db dbQuerier, userID int64) error {
	_, err := db.ExecContext(ctx,
		`UPDATE refresh_tokens SET revoked_at = now() WHERE user_id = $1 AND revoked_at IS NULL`, userID)
	return err
}

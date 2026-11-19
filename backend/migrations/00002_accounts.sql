-- +goose Up
-- Accounts for real users (2026-11): email verification, password reset,
-- email change, session ending, device removal.

-- Emails are stored lowercase from now on. Stop, without changing
-- anything, if two accounts would end up with the same address.
-- +goose StatementBegin
DO $$
DECLARE
    clash TEXT;
BEGIN
    SELECT string_agg(ids, '; ') INTO clash
    FROM (
        SELECT string_agg(id::text, ',' ORDER BY id) AS ids
        FROM users
        GROUP BY lower(btrim(email))
        HAVING count(*) > 1
    ) d;
    IF clash IS NOT NULL THEN
        RAISE EXCEPTION 'cannot lowercase emails: these user ids share an email address once case and spaces are ignored: %', clash;
    END IF;
END
$$;
-- +goose StatementEnd

UPDATE users SET email = lower(btrim(email)) WHERE email <> lower(btrim(email));
ALTER TABLE users ADD CONSTRAINT users_email_lowercase CHECK (email = lower(email));

-- NULL means the email has not been verified. Every account that existed
-- before this migration counts as verified.
ALTER TABLE users ADD COLUMN email_verified_at TIMESTAMPTZ;
UPDATE users SET email_verified_at = created_at;

-- Access tokens issued before this moment are rejected. Moved forward by
-- a password reset or password change, which is what signs a user out
-- everywhere at once.
ALTER TABLE users ADD COLUMN sessions_valid_after TIMESTAMPTZ NOT NULL DEFAULT 'epoch';

-- Set when the user removes a device. The token stops working but the
-- device's history stays.
ALTER TABLE devices ADD COLUMN revoked_at TIMESTAMPTZ;

-- Single-use, expiring links sent by email. token_hash is SHA-256 of the
-- token in the link, never the token itself. new_email is only set for
-- purpose 'change_email'.
CREATE TABLE email_tokens (
    id BIGSERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    purpose TEXT NOT NULL CHECK (purpose IN ('verify_email', 'reset_password', 'change_email')),
    token_hash TEXT UNIQUE NOT NULL,
    new_email TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at TIMESTAMPTZ NOT NULL,
    used_at TIMESTAMPTZ
);
CREATE INDEX email_tokens_user_purpose ON email_tokens (user_id, purpose);

-- +goose Down
DROP TABLE email_tokens;
ALTER TABLE devices DROP COLUMN revoked_at;
ALTER TABLE users DROP COLUMN sessions_valid_after;
ALTER TABLE users DROP COLUMN email_verified_at;
ALTER TABLE users DROP CONSTRAINT users_email_lowercase;

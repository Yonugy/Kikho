-- +goose Up
-- Terms of Use and Privacy Policy (2026-11): when a user accepted them at
-- signup, and which version (TermsVersion in terms.go). Accounts that
-- existed before this stay NULL: they were never asked, and nothing
-- blocks them.
ALTER TABLE users ADD COLUMN terms_accepted_at TIMESTAMPTZ;
ALTER TABLE users ADD COLUMN terms_version TEXT;

-- +goose Down
ALTER TABLE users DROP COLUMN terms_version;
ALTER TABLE users DROP COLUMN terms_accepted_at;

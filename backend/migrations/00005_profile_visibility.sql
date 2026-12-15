-- +goose Up
-- Who can see a profile page (2026-12). Three choices instead of the old
-- on/off public_profile switch:
--   everyone : anyone with the link, signed in or not
--   friends  : only accepted friends (and the owner)
--   only_me  : nobody but the owner
-- New accounts start as 'friends'. Existing accounts keep what they had:
-- a public profile becomes 'everyone', a private one becomes 'only_me'.
-- public_profile stays and is kept in step by the backend (true only for
-- 'everyone'), so older code paths and a rollback still work.
ALTER TABLE users ADD COLUMN profile_visibility TEXT NOT NULL DEFAULT 'friends'
    CHECK (profile_visibility IN ('everyone', 'friends', 'only_me'));
UPDATE users SET profile_visibility = CASE WHEN public_profile THEN 'everyone' ELSE 'only_me' END;

-- +goose Down
ALTER TABLE users DROP COLUMN profile_visibility;

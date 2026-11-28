-- +goose Up
-- Which version of the desktop app each device runs (2026-11). Kikho
-- 0.3.0 and later report it when registering and with every upload.
-- KeyCount 0.2.x and the Python agent never do, so their devices stay
-- NULL, which the website shows as "an older KeyCount app".
ALTER TABLE devices ADD COLUMN app_version TEXT;

-- +goose Down
ALTER TABLE devices DROP COLUMN app_version;

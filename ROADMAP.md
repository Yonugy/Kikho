# Kikho roadmap and status

The one place in the repo that says where the project stands. Update it in the same commit as the work it describes. Details of each piece are in `README.md`, `backend/README.md`, `web/README.md` and `tauri/README.md`.

Last updated: 6 December 2026.

## Live today

| Piece | Where | Notes |
|---|---|---|
| Website | `https://kikho.app` (Vercel) | `https://key-count.vercel.app` still serves the same site on purpose, because KeyCount 0.2.x apps only connect the Keys tab from there |
| Backend | `https://keycount.onrender.com` (Render) | Address kept after the rename: every installed app calls it |
| Database | Neon Postgres | Migrations 00001 to 00004 live, 00005 (profile visibility) waiting for the next deploy, applied on backend start. Direct connection string, never the `-pooler` one (see `backend/README.md`, "Database connection") |
| Emails | Brevo, sender `noreply@kikho.app` | Console sender in local development |
| Desktop app | Kikho v0.3.0 on GitHub Releases (`Yonugy/Kikho`) | `Kikho_v0.3.0.exe`, `Kikho_v0.3.0.dmg`. Older releases are `KeyCount_v...` |

## Done

- **2026-09 to 10:** Go backend with accounts, ingest, stats, history, streaks, leaderboards, friends and public profiles. React dashboard. Python agent, then the Tauri desktop app (tray, start at login, local Keys API).
- **2026-11, accounts for real users:** versioned migrations (goose), email verification, forgot and reset password, change email and password, delete account, devices list, attempt limits with a proxy-safe client address (`TRUSTED_PROXY_HOPS=3` on Render), Brevo email.
- **2026-11, Help Center and download page:** `/help` with 19 articles, `/download` with setup guide and checksum check.
- **2026-11, rename KeyCount to Kikho:** new name, domain kikho.app, app identifier `app.kikho.agent`, data folder copied once from `KeyCount` to `Kikho`, old login item removed, warning while old KeyCount still runs. Database, tables, environment variable names, sign-in tokens and the backend address unchanged.
- **2026-11, Privacy Policy and Terms of Use:** `/privacy` and `/terms`, signup requires accepting them and records when and which version (migration 00003). Contact chamoisly@gmail.com, governing law Malaysia, last updated 26 November 2026.
- **2026-11, app versions:** each device reports its app version (migration 00004), Settings shows it, the dashboard warns about out-of-date computers and shows a one-time "KeyCount is now Kikho" notice, and the app checks GitHub for newer releases from v0.3.0 on.
- **2026-12, friend polish:** cancel a sent request from the profile, friend lists refresh when you switch back to a tab, friend messages as full sentences, a clearly disabled Send request button, the profile link with Copy on the Profile and Friends tabs, hover on button-style links.
- **2026-12, friend button on public profiles:** `/u/name` has Add friend, Request sent, Friends or Accept, and sends visitors who are not signed in through sign-in and back, so a profile link can be shared to get added.
- **2026-12, profile visibility (built, not deployed yet):** Settings offers Everyone, Friends only (new accounts) or Only me (migration 00005). Visitors who may not see the stats get the username, join date, a "private" line and the friend button. Every leaderboard and friend list name links to its profile. Existing public profiles became Everyone, private ones Only me. Privacy Policy updated, last updated 6 December 2026, no re-acceptance.
- **2026-12, interactive Features page (built, not deployed yet):** a "Try it" box at the top of `/features` counts keystrokes and clicks like the app and lights up a keyboard. Nothing is kept or sent. Four out-of-date feature lines corrected.
- **2026-12, share cards (built, not deployed yet):** Profile tab > Share card makes a 1080x1920 picture of your stats in the browser (period, light or dark, calendar, profile link, top 3 apps off by default) to download, copy or share. Top apps use the existing period totals as they are (start at UTC midnight, older data less exact), his choice.
- **2026-12, logo, amber, dark only:** his logo (wordmark plus amber keycap) on the website, the share card, the browser tab and the desktop app icon; the site's orange became the logo's amber with dark text on amber buttons; the light theme is gone, the site is always dark. The Kikho app window was restyled to match the website (same dark palette, amber, Jersey 10, logo). The app icon and the app window only reach users with the next app release. The landing page's sample dashboard picture was retaken in the new look, without the three-dot window bar.
- **2026-12, new font:** the whole website uses Jersey 10, served from the site itself (`web/public/fonts/`), not from Google, with all text scaled up to the old size (`font-size-adjust`). Tried before it: Bitcount Grid Double and Single, Pixelify Sans, Tiny5, Handjet, VT323. Stat tile numbers size by length so long totals fit.
- **2026-12, Get started card:** the Today tab tells accounts with no computer linked how to download and sign in to the app, and new users no longer see the "KeyCount is now Kikho" notice.
- **Privacy decision, kept:** per-key counts (`key_counts`) stay on the computer and are never synced. The Keys tab reads them from the app on the same machine.

## Still to check after the v0.3.0 release

- After the next deploy: Render log shows migration 00005 applied. Settings shows the three choices, and a friend's `/u/name` page shows the stats while a stranger's shows the private view.
- Render log shows migrations 00003 and 00004 applied. Render values `APP_URL`, `ALLOWED_ORIGINS`, `EMAIL_FROM`, `EMAIL_FROM_NAME` set as in `backend/README.md`, "The rename to Kikho".
- Vercel: kikho.app as the main address, www redirecting to it, key-count.vercel.app without a redirect.
- Brevo: `noreply@kikho.app` confirmed as a sender.
- A full account run on the live site with a spare email: signup with the terms box, verification email, reset, change email, delete.
- Kikho v0.3.0 on real Windows and macOS: counts and sign-in carried over from KeyCount, old login item gone, warning while KeyCount runs, Keys tab on kikho.app, Settings shows the version.
- Delete the Neon branch `backup-before-accounts` once everything has worked for a few days. It holds a full copy of all data.

## Open problems

- **Swapped query results (fixed 2026-12-06, watching):** By app sometimes showed timestamps instead of app names and the dashboard showed red errors on first open. Cause: Neon's pooled connection string with the `lib/pq` driver. Render's `DATABASE_URL` now uses the direct string. Keep an eye on By app and the Render log for `pq:` errors for a few days.

- **macOS keystrokes:** reported not counting on a Mac with v0.2.1 even after allowing Input Monitoring (clicks count). Not re-tested since. Windows works.
- **Phone layout:** the dashboard tab bar runs off the screen on narrow phones.

## Next

Nothing agreed yet. The ideas below are not planned.

## Ideas, not started

- A setting to stay off the global leaderboard. Today every verified user is listed.
- Move the backend to its own domain (`api.kikho.app`). Steps in `backend/README.md`, "Moving the backend to its own domain".
- A one-time notice for existing users about the new Privacy Policy and Terms.
- Signed and notarized installers, which would also allow automatic updates.

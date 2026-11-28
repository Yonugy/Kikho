Task: rename the project from KeyCount to Kikho across the whole repo, safely.

Values:
- Display name: Kikho
- Lowercase slug (for files, repo, identifiers): kikho
- Domain: kikho.app (already bought and added to Vercel as the website address)

Current state outside the repo, so you do not redo or break it:
- The website is on Vercel and now also answers on kikho.app.
- The backend stays on Render at https://keycount.onrender.com. Installed agents (v0.2.x) call that address, so it must keep working.
- Brevo is being set up for the domain kikho.app with the sender noreply@kikho.app. I may already have changed APP_URL, ALLOWED_ORIGINS and EMAIL_FROM on Render. Do not assume either way. Tell me what the final values should be and I will check them.
- A Privacy Policy and Terms of Use are being added in a separate task. If they already exist in the repo when you start, rename inside them too and read the product name and contact email from siteConfig.ts.

Read first: README.md, ROADMAP.md, tauri/README.md, tauri/src-tauri/tauri.conf.json, tauri/src-tauri/Cargo.toml, tauri/src-tauri/src/store.rs, tauri/src-tauri/src/sync.rs, tauri/src-tauri/src/lib.rs, .github/workflows/release-tauri.yml, web/src/components/DownloadPage.tsx, web/src/content/siteConfig.ts, backend/.env.example, backend/README.md, backend/email.go.

Do not commit. Leave everything uncommitted so I can review the diff. Do not touch the production database or any Render, Vercel or Brevo settings.

Before changing anything, run a search for "keycount" (any case) across the repo, excluding node_modules, target and .git, and give me the list grouped by type: display text, identifiers, file and folder names, URLs, env vars, database names, workflow files, docs. Then propose what to change and what to deliberately keep. Wait for my approval before editing.

Things that must be handled carefully, not with a blind find and replace:

1. Local data folder. tauri/src-tauri/src/store.rs stores data in a folder named "KeyCount" with keycount.db. Existing installed users would lose their counts if the folder name changed silently. Add a one-time migration on first launch: if the new folder does not exist and the old one does, move or copy it, and never delete the old data automatically. Add a test for this.

2. App identifier. The Tauri identifier is app.keycount.agent. Changing it makes macOS ask for Input Monitoring permission again, may leave a duplicate autostart entry, and changes the Windows install and uninstall entry. Tell me the trade-off and recommend whether to change it now. If it changes, remove or replace the old autostart entry on first launch. Also check the single-instance setting and the tray.

3. Backend address. Installed agents point at https://keycount.onrender.com (DEFAULT_BACKEND_URL in sync.rs). Do not remove or break it. The new default URL should only change in a later release, and only after the old address is confirmed to keep working. Tell me the exact Render steps in order if I later add a custom backend domain such as api.kikho.app, and explain how old agents keep working during the switch.

4. Installer names. release-tauri.yml names files KeyCount_<tag>.exe and .dmg, and DownloadPage.tsx finds them with a regex. Update both together and make sure the download page still finds the latest release. The first release under the new name should be v0.3.0, with files named Kikho_v0.3.0.exe and Kikho_v0.3.0.dmg. Keep old releases as they are. Tell me how a user on the old KeyCount app upgrades to Kikho (install over it, or uninstall first) and what happens to their data and autostart.

5. GitHub repo name. If I rename the repo, GitHub redirects the old address, but check every hard-coded repo URL (download page, release API URL, README, help articles, workflow).

6. Website and email. Update the name in siteConfig.ts, page titles, favicon text, landing and features copy, help articles, the Privacy and Terms pages if they exist, and the email subjects and bodies in backend/email.go. Where the code or docs show a domain, use kikho.app. List the environment variables that must have these final values on Render and Vercel: APP_URL (https://kikho.app), ALLOWED_ORIGINS (comma separated, keep the old Vercel address during the transition and add https://kikho.app and the www version if used), EMAIL_FROM (noreply@kikho.app) and the sender name. Also tell me if anything in the web code has the old address hard-coded, and whether I should set a main address (kikho.app or www) with a redirect in Vercel. Keep the existing database, table names and environment variable names as they are unless there is a strong reason.

7. Things to keep unchanged: database name and tables, JWT behaviour, existing refresh tokens (users must not be logged out by the rename), the old backend address, the Python agent folder name unless it is user-visible, git history.

8. Docs. Update README.md, tauri/README.md, backend/README.md, ROADMAP.md and the help content. Do not edit anything in the Claude Project docs, I will do that myself.

After the changes: run the Go tests, the web type check and build, cargo check for the Tauri app, and search again for any leftover "keycount". Explain each remaining hit (intentional or missed).

When you finish, list exactly which files are new, changed, renamed and removed. Call out as its own line anything that needs a restart (backend, web dev server, agent). Call out as its own line every manual step I must do outside the repo, in order: GitHub repo rename, Render environment values, Vercel main address and redirect, Brevo sender, the new tag and release.

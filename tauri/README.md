# Kikho (Tauri agent)

A small desktop agent that counts keystrokes and mouse clicks (never what you type), keeps the numbers in a local SQLite file, and syncs them to the Kikho backend. It sits in the tray, can start at login, and has a lightweight window for signing in and checking status.

It uses the same database layout as the Python agent (`agent.py`). **Do not run both agents at the same time:** counts would double and both want port 8787.

Up to version 0.2.1, the last release before the rename, the app was called KeyCount (0.2.2 was built but never released). See "Upgrading from KeyCount" below.

## What it does

- Counts key presses by key name and app, mouse clicks, and mouse distance, in one-minute buckets.
- Syncs every 60 seconds once signed in.
- Serves per-key counts on `127.0.0.1:8787` for the dashboard (access code shown in the window).
- Closing the window hides it to the tray. Quit from the tray menu.
- "Start Kikho when I sign in to this computer" is switched on the first time an installed copy opens. Untick it in the window's Settings box and the choice is kept.

## Look

Since 2026-12 the window matches the website: the same dark palette, the logo's amber (`#e8a44a`, near-black text on amber buttons), the Jersey 10 font and the Kikho logo at the top. The font files (`src/fonts/`, SIL Open Font License) and `src/kikho-logo.svg` sit next to `src/index.html`, so nothing is loaded from the internet. The app icon in `src-tauri/icons/` is the logo's keycap on a dark rounded square, made with `tauri icon` from a 1024px picture; the tray and menu bar use the same icon.

## Signing in

The window signs in with your Kikho email and password, registers this computer, and then keeps only a device token. The password is not stored.

- A wrong email or password shows "Wrong email or password."
- Too many tries shows the backend's own sentence, which says how long to wait.
- An account whose email is not verified yet still signs in and syncs. The window adds "Check your email to verify your account." as a reminder.
- If the computer is removed from the account in the dashboard's Settings, or the account is deleted, syncing shows "This device was removed from your account. Sign in again." Counting carries on locally.

Creating an account from the window shows one line under the button: creating an account means agreeing to the Terms of Use and Privacy Policy, with links that open both pages in the browser. The app then sends `accept_terms: true`, which the backend requires since 2026-11. KeyCount 0.2.x does not send it, so creating an account from those versions is refused with a sentence pointing to the website. Signing in works from every version.

These messages are in Kikho 0.3.0 and later. KeyCount 0.2.1 and older keep working and show the backend's text with its status code instead.

## Version reporting and update check

Since 0.3.0:

- Every request to the backend carries an `X-App-Version` header, and registration sends `app_version`. The backend stores it per device, so the website's Settings shows each computer's version and the dashboard can say when one needs an update.
- About 30 seconds after starting, and then every 12 hours, the app asks GitHub for the latest release (`update.rs`, `https://api.github.com/repos/Yonugy/kikho/releases/latest`). Pre-releases are skipped, so a version only counts once its pre-release box is unticked on GitHub. If the latest version is newer, the window shows a box with **Download**, which opens `https://kikho.app/download`, and **Not now**, which hides it until an even newer version comes out (saved as `update_dismissed_version` in the data file). Nothing is downloaded or installed automatically. A failed check (offline, rate limited) shows nothing.
- Installing a newer Kikho over an older one keeps the data file, so counts and sign-in stay.

## Where the data is

One SQLite file, shown at the bottom of the window next to **Data file**:

- Windows: `%LOCALAPPDATA%\Kikho\kikho.db`
- macOS: `~/Library/Application Support/Kikho/kikho.db`
- Linux (development only): `~/.local/share/Kikho/kikho.db`

Uninstalling does not delete it.

## Upgrading from KeyCount

Kikho 0.3.0 is the first version under the new name. To the operating system it is a different app (new name and new identifier, `app.kikho.agent` instead of `app.keycount.agent`), so installing it does not replace KeyCount. They would install side by side.

Recommended way to upgrade:

1. Quit KeyCount from its tray or menu bar icon.
2. Uninstall it. Windows: **Settings > Apps > KeyCount > Uninstall**. This also removes its startup entry. The "Delete the application data" box only clears its window settings, never the counts. macOS: drag KeyCount from Applications to the Trash.
3. Install Kikho and open it.
4. macOS: allow Input Monitoring for Kikho and click **Restart Kikho**. The old KeyCount entry in that list can be removed with the minus button.

What Kikho does on first launch (`store.rs` `prepare_db_in`, `legacy.rs`):

- **Data:** if `Kikho/kikho.db` does not exist and `KeyCount/keycount.db` does, it copies the old file across with SQLite's `VACUUM INTO` (a consistent copy even while KeyCount is still running). Counts, sign-in and the dashboard access code are all in that file, so nobody has to sign in again or paste a new code. The old file is never deleted or changed. If the copy fails, Kikho uses the old file where it is and tries again next launch. This happens only once: once the Kikho file exists, it is never overwritten.
- **Start at login:** after the copy, Kikho turns on its own start-at-login entry, like any first launch. Someone who had switched it off in KeyCount has to untick it once more.
- **Old startup entry:** at every launch of an installed build, Kikho removes KeyCount's start-at-login entry if one is left: on macOS a launch agent in `~/Library/LaunchAgents` that starts `KeyCount.app` (dragging the app to the Trash leaves it behind), on Windows the `KeyCount` value under the current user's Run key.
- **KeyCount still running:** Kikho checks every 20 seconds. While the old app runs, both count every key and the dashboard shows double, so the window shows a red box asking to quit and uninstall KeyCount. Kikho never stops the old app itself. If KeyCount still holds port 8787, the Keys tab link also shows as off until KeyCount is quit and Kikho reopened.

If someone installs Kikho without uninstalling KeyCount, the data is still copied and KeyCount no longer starts at login, but both run until KeyCount is quit.

Things that reset once with the new identifier: the window's sound mute choice. Counts made by KeyCount after the copy stay in the old file (they were uploaded already if KeyCount was signed in).

**Website addresses:** the local Keys server accepts `https://kikho.app`, `https://www.kikho.app` and the old `https://key-count.vercel.app`. KeyCount 0.2.x only accepts the old address, which is why that address keeps serving the site for now. The **Open dashboard** button goes to `https://kikho.app/app`.

**Backend address:** still `https://keycount.onrender.com` (`DEFAULT_BACKEND_URL` in `sync.rs`), the same as every KeyCount version. Change it only in a later release, after a new address has been set up in Render and checked. See `backend/README.md`, "Moving the backend to its own domain".

## Permissions

- macOS: Input Monitoring (System Settings, Privacy & Security). Turn it on, then quit and reopen the app.
- Windows: none needed.

## Develop

    cd src-tauri
    cargo test            # core logic
    cargo tauri dev       # needs: cargo install tauri-cli --version "^2" --locked
    cargo tauri build     # installers in src-tauri/target/release/bundle

Layout: `src-tauri/src/` holds the Rust code (`tracker`, `store`, `sync`, `keys_server`, `hooks/` for the per-OS listeners, `appdetect`, `legacy` for the KeyCount leftovers), and `src/index.html` is the whole window UI.

Releases are built by `.github/workflows/release-tauri.yml` when a `v*` tag is pushed, producing `Kikho_vX.Y.Z.exe` and `Kikho_vX.Y.Z.dmg`. Releases up to v0.2.x, from before the rename, are named `KeyCount_vX.Y.Z` and are left as they are. Before tagging, run the workflow by hand from the Actions tab: it runs the tests and builds both installers on real Windows and macOS machines without publishing anything.

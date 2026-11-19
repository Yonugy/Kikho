# KeyCount (Tauri agent)

A small desktop agent that counts keystrokes and mouse clicks (never what you type), keeps the numbers in a local SQLite file, and syncs them to the KeyCount backend. It sits in the tray, can start at login, and has a lightweight window for signing in and checking status.

It reads and writes the same database as the Python agent (`agent.py`), so an existing registration and history carry over. **Do not run both agents at the same time:** counts would double and both want port 8787.

## What it does

- Counts key presses by key name and app, mouse clicks, and mouse distance, in one-minute buckets.
- Syncs every 60 seconds once signed in.
- Serves per-key counts on `127.0.0.1:8787` for the dashboard (access code shown in the window).
- Closing the window hides it to the tray. Quit from the tray menu.
- "Start KeyCount when I sign in to this computer" is switched on the first time an installed copy opens. Untick it in the window's Settings box and the choice is kept.

## Signing in

The window signs in with your KeyCount email and password, registers this computer, and then keeps only a device token. The password is not stored.

- A wrong email or password shows "Wrong email or password."
- Too many tries shows the backend's own sentence, which says how long to wait.
- An account whose email is not verified yet still signs in and syncs. The window adds "Check your email to verify your account." as a reminder.
- If the computer is removed from the account in the dashboard's Settings, or the account is deleted, syncing shows "This device was removed from your account. Sign in again." Counting carries on locally.

These messages are in version 0.2.2 and later. Older versions keep working and show the backend's text with its status code instead.

## Permissions

- macOS: Input Monitoring (System Settings, Privacy & Security). Turn it on, then quit and reopen the app.
- Windows: none needed.

## Develop

    cd src-tauri
    cargo test            # core logic
    cargo tauri dev       # needs: cargo install tauri-cli --version "^2" --locked
    cargo tauri build     # installers in src-tauri/target/release/bundle

Layout: `src-tauri/src/` holds the Rust code (`tracker`, `store`, `sync`, `keys_server`, `hooks/` for the per-OS listeners, `appdetect`), and `src/index.html` is the whole window UI.

Releases are built by `.github/workflows/release-tauri.yml` when a `v*` tag is pushed, producing `KeyCount_vX.Y.Z.exe` and `KeyCount_vX.Y.Z.dmg`.

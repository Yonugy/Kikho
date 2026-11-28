//! Kikho desktop agent (called KeyCount up to 0.2.x): counts keystrokes and
//! clicks, stores them in a local SQLite file, and syncs to the backend.

pub mod appdetect;
pub mod hooks;
pub mod keys_server;
pub mod legacy;
pub mod store;
pub mod sync;
pub mod tracker;
pub mod update;

use hooks::{HookStatus, Sink};
use serde_json::{json, Value};
use std::sync::atomic::{AtomicBool, Ordering};
use std::sync::{Arc, Mutex, RwLock};
use std::time::Duration;
use store::Store;
use tauri::menu::{Menu, MenuItem};
use tauri::tray::{MouseButton, MouseButtonState, TrayIconBuilder, TrayIconEvent};
use tauri::{AppHandle, Manager, State, WindowEvent};
use tauri_plugin_autostart::{MacosLauncher, ManagerExt};
use tracker::{now_secs, Tracker};

const SYNC_INTERVAL: Duration = Duration::from_secs(60);
const SYNC_BATCH: i64 = 500;
const DASHBOARD_URL: &str = "https://kikho.app/app";
/// The website's Terms of Use and Privacy Policy, linked from the sign-up form.
const TERMS_URL: &str = "https://kikho.app/terms";
const PRIVACY_URL: &str = "https://kikho.app/privacy";
/// How often to look for the old KeyCount app still running.
const OLD_APP_CHECK_INTERVAL: Duration = Duration::from_secs(20);

#[derive(Default, Clone)]
struct SyncInfo {
    at: Option<f64>,
    synced: usize,
    error: Option<String>,
}

struct AppState {
    store: Arc<Store>,
    tracker: Arc<Tracker>,
    hook: Arc<Mutex<HookStatus>>,
    keys_error: Arc<Mutex<Option<String>>>,
    last_sync: Arc<Mutex<SyncInfo>>,
    db_path: String,
    /// The old KeyCount app is running too (see legacy.rs).
    old_app_running: Arc<AtomicBool>,
    /// The newest released version GitHub reported, once checked (update.rs).
    latest_version: Arc<Mutex<Option<String>>>,
}

/// Feeds raw input events into the tracker.
struct TrackerSink(Arc<Tracker>);

impl Sink for TrackerSink {
    fn key(&self, label: &str) {
        self.0.on_key(label, now_secs());
    }
    fn click(&self) {
        self.0.on_click(now_secs());
    }
    fn motion(&self, x: f64, y: f64) {
        self.0.on_move(x, y, now_secs());
    }
}

fn backend_url(store: &Store) -> String {
    store
        .get_setting("backend_url")
        .filter(|u| !u.trim().is_empty())
        .unwrap_or_else(|| sync::DEFAULT_BACKEND_URL.to_string())
}

fn run_sync(state: &AppState) -> SyncInfo {
    let info = match state.store.get_setting("device_token").filter(|t| !t.is_empty()) {
        None => SyncInfo { at: None, synced: 0, error: Some("Not signed in yet.".into()) },
        Some(token) => {
            let (n, err) = sync::sync_once(&state.store, &backend_url(&state.store), &token, SYNC_BATCH);
            SyncInfo { at: Some(now_secs()), synced: n, error: err }
        }
    };
    if let Ok(mut g) = state.last_sync.lock() {
        *g = info.clone();
    }
    info
}

fn hook_json(h: &HookStatus) -> Value {
    match h {
        HookStatus::Starting => json!({ "state": "starting" }),
        HookStatus::Running => json!({ "state": "running" }),
        HookStatus::NeedsPermission(m) => json!({ "state": "needs_permission", "message": m }),
        HookStatus::NeedsRestart(m) => json!({ "state": "needs_restart", "message": m }),
        HookStatus::Failed(m) => json!({ "state": "failed", "message": m }),
        HookStatus::Unsupported => json!({ "state": "unsupported" }),
    }
}

#[tauri::command]
fn get_status(app: AppHandle, state: State<'_, AppState>) -> Value {
    let today = state.tracker.today(now_secs());
    let hook = state.hook.lock().map(|h| hook_json(&h)).unwrap_or(json!({ "state": "failed" }));
    let sync_info = state.last_sync.lock().map(|g| g.clone()).unwrap_or_default();
    let keys_error = state.keys_error.lock().ok().and_then(|g| g.clone());
    let autostart = app.autolaunch().is_enabled().unwrap_or(false);
    json!({
        "version": env!("CARGO_PKG_VERSION"),
        "os": std::env::consts::OS,
        "keystrokes": today.keystrokes,
        "clicks": today.clicks,
        "active": today.active,
        "hook": hook,
        "registered": state.store.get_setting("device_token").map(|t| !t.is_empty()).unwrap_or(false),
        "dashboard_url": DASHBOARD_URL,
        "account": state.store.get_setting("account_name").filter(|n| !n.is_empty()),
        "last_sync": { "at": sync_info.at, "synced": sync_info.synced, "error": sync_info.error },
        "keys_error": keys_error,
        "tracker_error": state.tracker.last_error(),
        "access_code": state.store.local_token(),
        "db_path": state.db_path,
        "autostart": autostart,
        "old_app_running": state.old_app_running.load(Ordering::Relaxed),
        "update": update_json(&state),
    })
}

/// The update box for the window: null, or the newer version to offer.
fn update_json(state: &AppState) -> Value {
    let latest = state.latest_version.lock().ok().and_then(|g| g.clone());
    let dismissed = state.store.get_setting(update::DISMISSED_SETTING);
    match update::offer(latest.as_deref(), sync::APP_VERSION, dismissed.as_deref()) {
        Some(v) => json!({ "version": v }),
        None => Value::Null,
    }
}

/// "Not now" on the update box: stay quiet about this version. A newer
/// one shows the box again.
#[tauri::command]
fn dismiss_update(state: State<'_, AppState>, version: String) -> Result<(), String> {
    state.store.set_setting(update::DISMISSED_SETTING, version.trim()).map_err(|e| e.to_string())
}

/// "Download" on the update box: opens the website's download page.
#[tauri::command]
fn open_download(app: AppHandle) -> Result<(), String> {
    use tauri_plugin_opener::OpenerExt;
    app.opener().open_url(update::DOWNLOAD_PAGE, None::<&str>).map_err(|e| e.to_string())
}

#[tauri::command(async)]
fn register(
    state: State<'_, AppState>,
    has_account: bool,
    email: String,
    password: String,
    username: Option<String>,
) -> Result<String, String> {
    let msg = sync::register_device(&state.store, &backend_url(&state.store), has_account, email.trim(), &password, username.as_deref())?;
    run_sync(&state);
    Ok(msg)
}

#[tauri::command(async)]
fn sync_now(state: State<'_, AppState>) -> Value {
    let info = run_sync(&state);
    json!({ "at": info.at, "synced": info.synced, "error": info.error })
}

/// Forgets the device token so syncing stops until the user signs in again.
/// Counted data stays on this computer and uploads after the next sign in.
#[tauri::command]
fn sign_out(state: State<'_, AppState>) -> Result<(), String> {
    state.store.set_setting("device_token", "").map_err(|e| e.to_string())?;
    state.store.set_setting("account_name", "").map_err(|e| e.to_string())?;
    if let Ok(mut g) = state.last_sync.lock() {
        *g = SyncInfo::default();
    }
    Ok(())
}

#[tauri::command]
fn open_dashboard(app: AppHandle) -> Result<(), String> {
    use tauri_plugin_opener::OpenerExt;
    app.opener().open_url(DASHBOARD_URL, None::<&str>).map_err(|e| e.to_string())
}

/// Opens the Terms of Use ("terms") or the Privacy Policy ("privacy") in
/// the browser. Only these two fixed addresses, never one from the window.
#[tauri::command]
fn open_legal(app: AppHandle, page: String) -> Result<(), String> {
    use tauri_plugin_opener::OpenerExt;
    let url = match page.as_str() {
        "terms" => TERMS_URL,
        "privacy" => PRIVACY_URL,
        _ => return Err("unknown page".into()),
    };
    app.opener().open_url(url, None::<&str>).map_err(|e| e.to_string())
}

/// Opens the macOS Input Monitoring list (System Settings > Privacy &
/// Security > Input Monitoring). Other systems have no such page.
#[tauri::command]
fn open_input_settings(app: AppHandle) -> Result<(), String> {
    #[cfg(target_os = "macos")]
    {
        use tauri_plugin_opener::OpenerExt;
        app.opener()
            .open_url("x-apple.systempreferences:com.apple.preference.security?Privacy_ListenEvent", None::<&str>)
            .map_err(|e| e.to_string())
    }
    #[cfg(not(target_os = "macos"))]
    {
        let _ = app;
        Err("There is no input permission page on this system.".into())
    }
}

/// Relaunches Kikho, for after macOS input access was granted. Goes
/// through the normal exit path, so today's counts are flushed and the
/// single-instance lock is released before the new copy starts. The new
/// copy opens its window even if this one was started hidden at login.
#[tauri::command]
fn restart_app(app: AppHandle, state: State<'_, AppState>) {
    let _ = state.store.set_setting("show_after_restart", "1");
    app.request_restart();
}

#[tauri::command]
fn set_autostart(app: AppHandle, enabled: bool) -> Result<bool, String> {
    let manager = app.autolaunch();
    if enabled {
        manager.enable().map_err(|e| e.to_string())?;
    } else {
        manager.disable().map_err(|e| e.to_string())?;
    }
    manager.is_enabled().map_err(|e| e.to_string())
}

fn show_main(app: &AppHandle) {
    if let Some(w) = app.get_webview_window("main") {
        let _ = w.show();
        let _ = w.unminimize();
        let _ = w.set_focus();
    }
}

fn spawn_background(state: &AppState, current_app: Arc<RwLock<String>>) {
    // Foreground-app watcher: hook callbacks read this, never the OS.
    let tracker = state.tracker.clone();
    std::thread::Builder::new()
        .name("kikho-app-watch".into())
        .spawn(move || loop {
            let app = appdetect::foreground_app();
            if let Ok(mut g) = current_app.write() {
                if *g != app {
                    *g = app;
                }
            }
            let idle = tracker.idle_for(now_secs());
            std::thread::sleep(Duration::from_millis(if idle > 5.0 { 1000 } else { 150 }));
        })
        .ok();

    let tracker = state.tracker.clone();
    std::thread::Builder::new()
        .name("kikho-tick".into())
        .spawn(move || loop {
            std::thread::sleep(Duration::from_secs(1));
            tracker.tick(now_secs());
        })
        .ok();

    // Update check: once shortly after start, then every 12 hours. A failed
    // check (offline, rate limited) keeps the last known answer.
    let latest = state.latest_version.clone();
    std::thread::Builder::new()
        .name("kikho-update-check".into())
        .spawn(move || {
            std::thread::sleep(update::FIRST_CHECK_DELAY);
            loop {
                match update::fetch_latest(update::LATEST_RELEASE_API) {
                    Ok(v) => {
                        if let Ok(mut g) = latest.lock() {
                            *g = Some(v);
                        }
                    }
                    Err(e) => eprintln!("update check: {e}"),
                }
                std::thread::sleep(update::CHECK_INTERVAL);
            }
        })
        .ok();

    // Old KeyCount app still running? The window warns while it is.
    let flag = state.old_app_running.clone();
    std::thread::Builder::new()
        .name("kikho-old-app-check".into())
        .spawn(move || loop {
            flag.store(legacy::old_app_running(), Ordering::Relaxed);
            std::thread::sleep(OLD_APP_CHECK_INTERVAL);
        })
        .ok();
}

pub fn run() {
    // Picks the Kikho database, copying the KeyCount one across on the
    // first launch after the rename (see store::prepare_db_in).
    let (db_path, db_source) = store::prepare_default_db();
    let store = Arc::new(Store::open(&db_path).expect("could not open the Kikho database"));
    match &db_source {
        store::DbSource::CopiedFromOld => {
            // The copy carries KeyCount's settings. Treat this as Kikho's
            // first launch so it sets up its own start-at-login entry (the
            // old one belongs to KeyCount and is removed below), and drop a
            // pending "show after restart" meant for the old app.
            let _ = store.set_setting("autostart_initialized", "");
            let _ = store.set_setting("show_after_restart", "");
            let _ = store.set_setting("copied_from_keycount_at", &format!("{}", now_secs() as i64));
        }
        store::DbSource::OldInPlace(reason) => {
            eprintln!("Using the KeyCount data file in place, the copy will be tried again next launch: {reason}");
        }
        store::DbSource::Existing | store::DbSource::Fresh => {}
    }
    let current_app = Arc::new(RwLock::new(String::from("unknown")));
    let tracker = Arc::new(Tracker::new(store.clone(), current_app.clone(), now_secs()));

    let state = AppState {
        store: store.clone(),
        tracker: tracker.clone(),
        hook: Arc::new(Mutex::new(HookStatus::Starting)),
        keys_error: Arc::new(Mutex::new(None)),
        last_sync: Arc::new(Mutex::new(SyncInfo::default())),
        db_path: db_path.display().to_string(),
        old_app_running: Arc::new(AtomicBool::new(false)),
        latest_version: Arc::new(Mutex::new(None)),
    };

    // Input hooks.
    let hook_slot = state.hook.clone();
    hooks::start(
        Arc::new(TrackerSink(tracker.clone())),
        Arc::new(move |s| {
            if let Ok(mut g) = hook_slot.lock() {
                *g = s;
            }
        }),
    );

    // Local keys API for the dashboard.
    match keys_server::start(store.clone(), keys_server::LOCAL_API_PORT) {
        Ok(_server) => {}
        Err(e) => {
            if let Ok(mut g) = state.keys_error.lock() {
                *g = Some(e);
            }
        }
    }

    spawn_background(&state, current_app);

    // Periodic sync.
    {
        let store = store.clone();
        let last_sync = state.last_sync.clone();
        std::thread::Builder::new()
            .name("kikho-sync".into())
            .spawn(move || loop {
                std::thread::sleep(SYNC_INTERVAL);
                if let Some(token) = store.get_setting("device_token").filter(|t| !t.is_empty()) {
                    let (n, err) = sync::sync_once(&store, &backend_url(&store), &token, SYNC_BATCH);
                    if let Ok(mut g) = last_sync.lock() {
                        *g = SyncInfo { at: Some(now_secs()), synced: n, error: err };
                    }
                }
            })
            .ok();
    }

    let start_hidden = std::env::args().any(|a| a == "--hidden");

    let app = tauri::Builder::default()
        .plugin(tauri_plugin_single_instance::init(|app, _args, _cwd| show_main(app)))
        .plugin(tauri_plugin_opener::init())
        .plugin(tauri_plugin_autostart::init(MacosLauncher::LaunchAgent, Some(vec!["--hidden"])))
        .manage(state)
        .invoke_handler(tauri::generate_handler![
            get_status,
            register,
            sync_now,
            sign_out,
            open_dashboard,
            open_legal,
            open_download,
            dismiss_update,
            open_input_settings,
            restart_app,
            set_autostart
        ])
        .setup(move |app| {
            let show = MenuItem::with_id(app, "show", "Open Kikho", true, None::<&str>)?;
            let quit = MenuItem::with_id(app, "quit", "Quit", true, None::<&str>)?;
            let menu = Menu::with_items(app, &[&show, &quit])?;
            let mut tray = TrayIconBuilder::new()
                .tooltip("Kikho")
                .menu(&menu)
                .show_menu_on_left_click(false)
                .on_menu_event(|app, event| match event.id.as_ref() {
                    "show" => show_main(app),
                    "quit" => app.exit(0),
                    _ => {}
                })
                .on_tray_icon_event(|tray, event| {
                    if let TrayIconEvent::Click { button: MouseButton::Left, button_state: MouseButtonState::Up, .. } = event {
                        show_main(tray.app_handle());
                    }
                });
            if let Some(icon) = app.default_window_icon() {
                tray = tray.icon(icon.clone());
            }
            tray.build(app)?;

            // First launch of an installed build: add Kikho to the login
            // items once. After that the Settings checkbox decides, so
            // unticking it sticks. An empty value counts as not done yet
            // (set right after copying KeyCount's data, see above). Also
            // removes the old KeyCount login entry, every launch, so the
            // old app never starts next to Kikho. Skipped in debug builds
            // so `cargo tauri dev` neither registers a development binary
            // nor touches the real login items.
            #[cfg(not(debug_assertions))]
            {
                let state = app.state::<AppState>();
                if state.store.get_setting("autostart_initialized").map_or(true, |v| v.is_empty()) {
                    let _ = app.autolaunch().enable();
                    let _ = state.store.set_setting("autostart_initialized", "1");
                }
                if let Err(e) = legacy::remove_old_autostart() {
                    eprintln!("{e}");
                }
            }

            let state = app.state::<AppState>();
            let after_restart = state.store.get_setting("show_after_restart").as_deref() == Some("1");
            if after_restart {
                let _ = state.store.set_setting("show_after_restart", "");
            }
            if !start_hidden || after_restart {
                show_main(app.handle());
            }
            Ok(())
        })
        .on_window_event(|window, event| {
            if let WindowEvent::CloseRequested { api, .. } = event {
                api.prevent_close();
                let _ = window.hide();
            }
        })
        .build(tauri::generate_context!())
        .expect("error while building Kikho");

    app.run(|app_handle, event| {
        if let tauri::RunEvent::Exit = event {
            if let Some(state) = app_handle.try_state::<AppState>() {
                state.tracker.shutdown(now_secs());
            }
        }
    });
}

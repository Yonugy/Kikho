//! Leftovers from before the rename (KeyCount 0.2.x -> Kikho 0.3.0).
//!
//! Kikho is a separate app to the operating system (new name, new
//! identifier), so installing it does not replace KeyCount. Two things are
//! handled here:
//!
//!   - KeyCount's start-at-login entry. Uninstalling KeyCount on Windows
//!     removes it, but dragging KeyCount.app to the Trash on macOS leaves
//!     ~/Library/LaunchAgents/KeyCount.plist behind, and someone who never
//!     uninstalls would get both apps at every login. Kikho removes the old
//!     entry at startup (installed builds only). Only entries that belong to
//!     the old app are touched: on macOS a launch agent that starts
//!     KeyCount.app, on Windows the "KeyCount" value in the current user's
//!     Run key. Kikho's own entry is called "Kikho".
//!   - KeyCount still running. Both apps would count every key and both
//!     would upload, so the dashboard would show double. Kikho checks for
//!     the old process every so often and its window shows a warning while
//!     it runs. Kikho never stops the old app itself.

/// Executable name of the old app (tauri.conf.json mainBinaryName up to 0.2.x).
pub const OLD_EXE: &str = "KeyCount";

/// True for a launch agent plist that starts the old KeyCount.app.
pub fn is_old_launch_agent(plist: &str) -> bool {
    plist.contains("/KeyCount.app/Contents/MacOS/")
}

/// True for the old app's process name ("KeyCount" on macOS,
/// "KeyCount.exe" on Windows, any letter case).
pub fn is_old_process_name(name: &str) -> bool {
    let name = name.strip_suffix(".exe").or_else(|| name.strip_suffix(".EXE")).unwrap_or(name);
    name.eq_ignore_ascii_case(OLD_EXE)
}

/// Removes KeyCount's start-at-login entry if there is one. Returns how
/// many entries were removed.
#[cfg(target_os = "macos")]
pub fn remove_old_autostart() -> Result<usize, String> {
    let Some(home) = dirs::home_dir() else { return Ok(0) };
    let dir = home.join("Library").join("LaunchAgents");
    let Ok(entries) = std::fs::read_dir(&dir) else { return Ok(0) };
    let mut removed = 0;
    for entry in entries.flatten() {
        let path = entry.path();
        if path.extension().and_then(|e| e.to_str()) != Some("plist") {
            continue;
        }
        let Ok(text) = std::fs::read_to_string(&path) else { continue };
        if is_old_launch_agent(&text) {
            std::fs::remove_file(&path).map_err(|e| format!("could not remove {}: {e}", path.display()))?;
            removed += 1;
        }
    }
    Ok(removed)
}

#[cfg(target_os = "windows")]
pub fn remove_old_autostart() -> Result<usize, String> {
    use windows::core::w;
    use windows::Win32::Foundation::{ERROR_FILE_NOT_FOUND, ERROR_SUCCESS};
    use windows::Win32::System::Registry::{RegDeleteKeyValueW, HKEY_CURRENT_USER};
    let rc = unsafe {
        RegDeleteKeyValueW(HKEY_CURRENT_USER, w!("Software\\Microsoft\\Windows\\CurrentVersion\\Run"), w!("KeyCount"))
    };
    if rc == ERROR_SUCCESS {
        Ok(1)
    } else if rc == ERROR_FILE_NOT_FOUND {
        Ok(0)
    } else {
        Err(format!("could not remove the old KeyCount startup entry (error {})", rc.0))
    }
}

#[cfg(not(any(target_os = "macos", target_os = "windows")))]
pub fn remove_old_autostart() -> Result<usize, String> {
    Ok(0)
}

/// Whether the old KeyCount app is running right now.
#[cfg(target_os = "macos")]
pub fn old_app_running() -> bool {
    // pgrep exits 0 when a process with exactly this name exists.
    std::process::Command::new("/usr/bin/pgrep")
        .args(["-x", OLD_EXE])
        .output()
        .map(|o| o.status.success())
        .unwrap_or(false)
}

#[cfg(target_os = "windows")]
pub fn old_app_running() -> bool {
    use windows::Win32::Foundation::CloseHandle;
    use windows::Win32::System::Diagnostics::ToolHelp::{
        CreateToolhelp32Snapshot, Process32FirstW, Process32NextW, PROCESSENTRY32W, TH32CS_SNAPPROCESS,
    };
    unsafe {
        let Ok(snapshot) = CreateToolhelp32Snapshot(TH32CS_SNAPPROCESS, 0) else { return false };
        let mut entry = PROCESSENTRY32W { dwSize: std::mem::size_of::<PROCESSENTRY32W>() as u32, ..Default::default() };
        let mut found = false;
        if Process32FirstW(snapshot, &mut entry).is_ok() {
            loop {
                let len = entry.szExeFile.iter().position(|&c| c == 0).unwrap_or(entry.szExeFile.len());
                if is_old_process_name(&String::from_utf16_lossy(&entry.szExeFile[..len])) {
                    found = true;
                    break;
                }
                if Process32NextW(snapshot, &mut entry).is_err() {
                    break;
                }
            }
        }
        let _ = CloseHandle(snapshot);
        found
    }
}

#[cfg(not(any(target_os = "macos", target_os = "windows")))]
pub fn old_app_running() -> bool {
    false
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_the_old_apps_launch_agent_matches() {
        let old = "<array><string>/Applications/KeyCount.app/Contents/MacOS/KeyCount</string><string>--hidden</string></array>";
        let new = "<array><string>/Applications/Kikho.app/Contents/MacOS/Kikho</string><string>--hidden</string></array>";
        let other = "<array><string>/Applications/Other.app/Contents/MacOS/Other</string></array>";
        assert!(is_old_launch_agent(old));
        assert!(!is_old_launch_agent(new));
        assert!(!is_old_launch_agent(other));
    }

    #[test]
    fn old_process_names() {
        for yes in ["KeyCount", "KeyCount.exe", "keycount.exe", "KEYCOUNT.EXE"] {
            assert!(is_old_process_name(yes), "{yes}");
        }
        for no in ["Kikho", "Kikho.exe", "keycount-agent", "keycount-agent.exe", "KeyCounter.exe", ""] {
            assert!(!is_old_process_name(no), "{no}");
        }
    }
}

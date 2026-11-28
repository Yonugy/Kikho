//! Update check (Kikho 0.3.0 and later).
//!
//! Asks GitHub for the latest release of the app, the same release the
//! website's download page offers, and tells the window when it is newer
//! than this copy. Pre-releases are never reported: GitHub's "latest
//! release" skips them, so a version only counts once its pre-release box
//! is unticked. Nothing is downloaded or installed here. The window offers
//! a button that opens the download page.
//!
//! PRIVACY: this is a plain request to GitHub with no account details.
//! GitHub sees the computer's network address, as with any download.

use serde_json::Value;
use std::time::Duration;

/// GitHub's API address for the newest non-pre-release release.
pub const LATEST_RELEASE_API: &str = "https://api.github.com/repos/Yonugy/kikho/releases/latest";
/// Where the window's Download button goes.
pub const DOWNLOAD_PAGE: &str = "https://kikho.app/download";

/// First check this long after start, so starting at login stays quick.
pub const FIRST_CHECK_DELAY: Duration = Duration::from_secs(30);
/// Then check again this often.
pub const CHECK_INTERVAL: Duration = Duration::from_secs(12 * 60 * 60);

/// The `settings` key holding the version whose box was closed with
/// "Not now". That version stays quiet; a newer one shows again.
pub const DISMISSED_SETTING: &str = "update_dismissed_version";

/// Splits "v0.3.1", "0.3.1" or "0.3.1-beta.2" into (major, minor, patch).
/// Anything after the patch number is ignored. None if it is not a version.
pub fn parse_version(v: &str) -> Option<(u64, u64, u64)> {
    let v = v.trim().trim_start_matches(['v', 'V']);
    let core = v.split(['-', '+']).next()?;
    let mut parts = core.split('.');
    let major = parts.next()?.parse().ok()?;
    let minor = parts.next().unwrap_or("0").parse().ok()?;
    let patch = parts.next().unwrap_or("0").parse().ok()?;
    if parts.next().is_some() {
        return None;
    }
    Some((major, minor, patch))
}

/// True when `latest` is a higher version than `current`. False when
/// either cannot be read, so a strange tag never nags anyone.
pub fn is_newer(latest: &str, current: &str) -> bool {
    match (parse_version(latest), parse_version(current)) {
        (Some(l), Some(c)) => l > c,
        _ => false,
    }
}

/// Reads the tag name ("v0.3.1") from GitHub's latest-release reply.
pub fn latest_tag_from(body: &Value) -> Option<String> {
    body.get("tag_name").and_then(Value::as_str).map(str::to_string).filter(|t| parse_version(t).is_some())
}

/// Asks `api_url` for the latest release and returns its version without
/// the leading "v" ("0.3.1"). Err for no answer, a non-200 answer (rate
/// limit, no releases yet) or a reply without a usable tag.
pub fn fetch_latest(api_url: &str) -> Result<String, String> {
    let agent: ureq::Agent = ureq::Agent::config_builder()
        .timeout_global(Some(Duration::from_secs(20)))
        .http_status_as_error(false)
        .build()
        .into();
    let mut resp = agent
        .get(api_url)
        .header("Accept", "application/vnd.github+json")
        .header("User-Agent", "Kikho-update-check")
        .call()
        .map_err(|e| e.to_string())?;
    let status = resp.status().as_u16();
    if status != 200 {
        return Err(format!("update check answered {status}"));
    }
    let text = resp.body_mut().read_to_string().map_err(|e| e.to_string())?;
    let body: Value = serde_json::from_str(&text).map_err(|e| e.to_string())?;
    let tag = latest_tag_from(&body).ok_or("no version in the latest release")?;
    Ok(tag.trim_start_matches(['v', 'V']).to_string())
}

/// What the window should show: Some(version) when `latest` is newer than
/// `current` and was not dismissed with "Not now".
pub fn offer(latest: Option<&str>, current: &str, dismissed: Option<&str>) -> Option<String> {
    let latest = latest?;
    if !is_newer(latest, current) {
        return None;
    }
    if dismissed.is_some_and(|d| parse_version(d) == parse_version(latest)) {
        return None;
    }
    Some(latest.to_string())
}

#[cfg(test)]
mod tests {
    use super::*;
    use serde_json::json;

    #[test]
    fn versions_are_compared_by_number_not_text() {
        assert_eq!(parse_version("v0.3.1"), Some((0, 3, 1)));
        assert_eq!(parse_version("0.3.1-beta.2"), Some((0, 3, 1)));
        assert_eq!(parse_version("1.2"), Some((1, 2, 0)));
        assert_eq!(parse_version("nightly"), None);
        assert_eq!(parse_version("1.2.3.4"), None);
        assert!(is_newer("v0.3.10", "0.3.9"));
        assert!(is_newer("0.4.0", "0.3.9"));
        assert!(is_newer("1.0.0", "0.99.99"));
        assert!(!is_newer("v0.3.0", "0.3.0"));
        assert!(!is_newer("0.2.2", "0.3.0"));
        assert!(!is_newer("garbage", "0.3.0"));
    }

    #[test]
    fn offer_respects_not_now_until_a_newer_version() {
        assert_eq!(offer(Some("0.3.1"), "0.3.0", None), Some("0.3.1".into()));
        assert_eq!(offer(Some("0.3.1"), "0.3.0", Some("0.3.1")), None);
        assert_eq!(offer(Some("0.3.2"), "0.3.0", Some("0.3.1")), Some("0.3.2".into()));
        assert_eq!(offer(Some("0.3.0"), "0.3.0", None), None);
        assert_eq!(offer(None, "0.3.0", None), None);
    }

    fn fake_github(status: u16, body: serde_json::Value) -> (String, std::sync::Arc<tiny_http::Server>) {
        let server = std::sync::Arc::new(tiny_http::Server::http("127.0.0.1:0").unwrap());
        let port = server.server_addr().to_ip().unwrap().port();
        let srv = server.clone();
        std::thread::spawn(move || {
            for req in srv.incoming_requests() {
                let has_agent = req.headers().iter().any(|h| h.field.equiv("User-Agent"));
                // GitHub refuses requests without a User-Agent.
                let (code, text) = if has_agent { (status, body.to_string()) } else { (403, "{}".to_string()) };
                let _ = req.respond(tiny_http::Response::from_string(text).with_status_code(code));
            }
        });
        (format!("http://127.0.0.1:{port}/repos/x/y/releases/latest"), server)
    }

    #[test]
    fn reads_the_latest_release_from_github() {
        let (url, server) = fake_github(200, json!({ "tag_name": "v0.3.1", "prerelease": false }));
        assert_eq!(fetch_latest(&url).unwrap(), "0.3.1");
        server.unblock();
    }

    #[test]
    fn errors_are_quiet_and_never_offer_an_update() {
        let (url, server) = fake_github(403, json!({ "message": "API rate limit exceeded" }));
        assert!(fetch_latest(&url).is_err());
        server.unblock();
        let (url, server) = fake_github(200, json!({ "tag_name": "latest-build" }));
        assert!(fetch_latest(&url).is_err());
        server.unblock();
        assert!(fetch_latest("http://127.0.0.1:1/unreachable").is_err());
    }
}

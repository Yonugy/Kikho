package main

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"
)

// Each device's desktop app version (migration 00004, devices.go).

func TestCleanAppVersion(t *testing.T) {
	keep := []string{"0.3.0", "0.3.1-beta.2", "1.0.0+build.7", "10.20.30", " 0.3.0 "}
	for _, v := range keep {
		if got := cleanAppVersion(v); got == "" {
			t.Errorf("cleanAppVersion(%q) should keep it", v)
		}
	}
	drop := []string{"", "v0.3.0", "abc", "0.3.0<script>", "0.3 .0", "0.3.0/../x", "1234567890123456789012345678901234"}
	for _, v := range drop {
		if got := cleanAppVersion(v); got != "" {
			t.Errorf("cleanAppVersion(%q) should drop it, got %q", v, got)
		}
	}
}

func deviceVersions(t *testing.T, e *testEnv, access string) map[string]*string {
	t.Helper()
	res := e.call("GET", "/v1/me/devices", access, nil)
	e.want(res, http.StatusOK, "list devices")
	var list []deviceEntry
	if err := json.Unmarshal([]byte(res.Raw), &list); err != nil {
		t.Fatalf("devices list: %v (%s)", err, res.Raw)
	}
	out := map[string]*string{}
	for _, d := range list {
		out[d.Name] = d.AppVersion
	}
	return out
}

func versionText(v *string) string {
	if v == nil {
		return "<null>"
	}
	return *v
}

func TestDeviceVersionFromRegistrationAndUploads(t *testing.T) {
	e := newTestEnv(t)
	u := e.signup("versions@example.com", "versions", "password-one")

	// Kikho 0.3.0 reports its version when registering.
	newApp := e.call("POST", "/v1/agent/register-device", u.Access, map[string]string{"name": "kikho-mac", "platform": "darwin", "app_version": "0.3.0"})
	e.want(newApp, http.StatusCreated, "register Kikho 0.3.0")
	// KeyCount 0.2.x sends no version.
	oldApp := e.call("POST", "/v1/agent/register-device", u.Access, map[string]string{"name": "keycount-pc", "platform": "win32"})
	e.want(oldApp, http.StatusCreated, "register KeyCount 0.2.x")
	// Junk is not stored.
	junk := e.call("POST", "/v1/agent/register-device", u.Access, map[string]string{"name": "junk", "platform": "win32", "app_version": "<b>hi</b>"})
	e.want(junk, http.StatusCreated, "register with a junk version")

	got := deviceVersions(t, e, u.Access)
	if versionText(got["kikho-mac"]) != "0.3.0" || got["keycount-pc"] != nil || got["junk"] != nil {
		t.Fatalf("after registering: kikho-mac=%s keycount-pc=%s junk=%s", versionText(got["kikho-mac"]), versionText(got["keycount-pc"]), versionText(got["junk"]))
	}

	now := time.Now().Unix()
	bucket := []map[string]any{{"bucket_start_ts": now - now%60, "app_name": "Editor", "keystrokes": 5, "backspaces": 0, "mouse_clicks": 0, "mouse_distance_px": 0}}
	upload := func(token, version string) {
		t.Helper()
		headers := map[string]string{}
		if version != "" {
			headers[AppVersionHeader] = version
		}
		e.want(e.callWithHeaders("POST", "/v1/ingest/batch", token, headers, bucket), http.StatusOK, "upload with version "+version)
	}

	// Updated in place to 0.3.1: the next upload says so.
	upload(newApp.str("device_token"), "0.3.1")
	// An upload without the header keeps what is known.
	upload(newApp.str("device_token"), "")
	// A junk header is ignored, the old value stays.
	upload(newApp.str("device_token"), "drop table devices")
	// The old app keeps uploading without a version.
	upload(oldApp.str("device_token"), "")

	got = deviceVersions(t, e, u.Access)
	if versionText(got["kikho-mac"]) != "0.3.1" {
		t.Errorf("kikho-mac should report 0.3.1, got %s", versionText(got["kikho-mac"]))
	}
	if got["keycount-pc"] != nil {
		t.Errorf("the old app's device should have no version, got %s", versionText(got["keycount-pc"]))
	}

	// Upgrading that computer from KeyCount to Kikho keeps its device token
	// (Kikho copies the old data file), so the first upload from Kikho
	// fills in the version on the same device.
	upload(oldApp.str("device_token"), "0.3.0")
	got = deviceVersions(t, e, u.Access)
	if versionText(got["keycount-pc"]) != "0.3.0" {
		t.Errorf("after upgrading in place the device should report 0.3.0, got %s", versionText(got["keycount-pc"]))
	}
}

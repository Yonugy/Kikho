import { useState } from "react";
import { Link } from "react-router-dom";
import { useQuery } from "@tanstack/react-query";
import { fetchDevices, type Device } from "../api";
import { fetchLatestVersion, isNewer } from "../lib/appVersion";

// Dashboard banners about the desktop app (2026-11). At most one shows:
//
//   1. Outdated devices: a device that uploaded in the last 30 days and
//      was not removed runs an older app. Either it reports no version,
//      which means KeyCount 0.2.x or the Python agent, or its Kikho
//      version is behind the latest release on GitHub. Dismissing it is
//      remembered per latest version, so it comes back for a newer release.
//   2. Otherwise the rename notice, once per browser until dismissed.
//      Never for an account with no computer linked: that is a new user
//      who never had KeyCount, and the Today tab's Get started card
//      (GetStartedCard.tsx) tells them what to do instead.
//      Dismissing banner 1 dismisses this one too, so closing one banner
//      never makes another appear.
//
// Both are dismissable and remembered in this browser's local storage.
// Reads the same ["devices"] query as Settings > Devices.

const ACTIVE_DAYS = 30;
const UPDATE_DISMISSED_KEY = "kikho:updateBannerDismissed"; // holds the latest version it was dismissed for
const RENAME_DISMISSED_KEY = "kikho:renameBannerDismissed";
// Anything newer than this is a Kikho release (0.3.0 was the first).
const FIRST_KIKHO_VERSION_MINUS = "0.2.999";

function readKey(key: string): string | null {
  try {
    return window.localStorage.getItem(key);
  } catch {
    return null;
  }
}

function writeKey(key: string, value: string) {
  try {
    window.localStorage.setItem(key, value);
  } catch {
    // Storage blocked (private browsing): the banner just closes for now.
  }
}

function isActive(d: Device, now: number): boolean {
  if (!d.last_seen_at) return false;
  return now - new Date(d.last_seen_at).getTime() <= ACTIVE_DAYS * 24 * 60 * 60 * 1000;
}

// The devices that should update, given the latest release (null if
// GitHub could not be asked: then only old KeyCount apps are listed).
export function outdatedDevices(devices: Device[], latest: string | null, now = Date.now()): Device[] {
  return devices.filter((d) => isActive(d, now) && (d.app_version === null || isNewer(latest, d.app_version)));
}

export default function AppUpdateBanner() {
  const devicesQuery = useQuery({ queryKey: ["devices"], queryFn: fetchDevices });
  const latestQuery = useQuery({
    queryKey: ["latest-app-version"],
    queryFn: fetchLatestVersion,
    staleTime: 60 * 60 * 1000,
    retry: false,
  });
  // Bumped when a banner is dismissed, so the component re-reads storage.
  const [, setDismissals] = useState(0);

  if (!devicesQuery.data || latestQuery.isLoading) return null;
  // Releases before 0.3.0 are KeyCount, not Kikho. Until Kikho 0.3.0 is
  // the latest release, act as if the latest version is unknown, so the
  // banner never offers "Kikho 0.2.2".
  const fetched = latestQuery.data ?? null;
  const latest = fetched && isNewer(fetched, FIRST_KIKHO_VERSION_MINUS) ? fetched : null;
  const outdated = outdatedDevices(devicesQuery.data, latest);
  const dismissTag = latest ?? "unknown";

  if (outdated.length > 0 && readKey(UPDATE_DISMISSED_KEY) !== dismissTag) {
    const target = latest ? `Kikho v${latest}` : "Kikho";
    return (
      <Banner
        title={outdated.length === 1 ? "A computer needs an update." : `${outdated.length} computers need an update.`}
        onDismiss={() => {
          writeKey(UPDATE_DISMISSED_KEY, dismissTag);
          // The rename notice would only repeat what this banner said.
          writeKey(RENAME_DISMISSED_KEY, "1");
          setDismissals((n) => n + 1);
        }}
      >
        <ul style={{ margin: "6px 0 0", paddingLeft: 18 }}>
          {outdated.map((d) => (
            <li key={d.id}>
              <strong>{d.name}</strong>{" "}
              {d.app_version === null
                ? "runs the old KeyCount app. KeyCount is now Kikho."
                : `runs Kikho v${d.app_version}.`}
            </li>
          ))}
        </ul>
        <div style={{ marginTop: 6 }}>
          <Link to="/download" data-click-sound style={{ color: "var(--accent)" }}>
            Download {target}
          </Link>{" "}
          and install it on {outdated.length === 1 ? "that computer" : "those computers"}. Counts and sign-in carry over.
        </div>
      </Banner>
    );
  }

  if (devicesQuery.data.length > 0 && readKey(RENAME_DISMISSED_KEY) !== "1") {
    return (
      <Banner
        title="KeyCount is now Kikho."
        onDismiss={() => {
          writeKey(RENAME_DISMISSED_KEY, "1");
          setDismissals((n) => n + 1);
        }}
      >
        The website is now kikho.app and the desktop app is called Kikho. Your account, counts and streaks are
        unchanged. Using the old KeyCount app?{" "}
        <Link to="/download" data-click-sound style={{ color: "var(--accent)" }}>
          Download Kikho
        </Link>{" "}
        and install it.
      </Banner>
    );
  }

  return null;
}

function Banner({ title, onDismiss, children }: { title: string; onDismiss: () => void; children: React.ReactNode }) {
  return (
    <div
      role="status"
      style={{
        background: "var(--surface-1)",
        border: "1px solid var(--accent)",
        borderRadius: 10,
        padding: "14px 16px",
        marginBottom: 24,
        display: "flex",
        justifyContent: "space-between",
        alignItems: "flex-start",
        gap: 12,
      }}
    >
      <div style={{ fontSize: 13, color: "var(--text-secondary)", lineHeight: 1.5, flex: "1 1 auto", minWidth: 0 }}>
        <strong style={{ color: "var(--text-primary)" }}>{title}</strong> {children}
      </div>
      <button
        onClick={onDismiss}
        aria-label="Dismiss"
        title="Dismiss"
        style={{
          background: "none",
          border: "1px solid var(--border)",
          borderRadius: 6,
          padding: "4px 10px",
          color: "var(--text-secondary)",
          fontSize: 13,
          cursor: "pointer",
          flexShrink: 0,
        }}
      >
        Dismiss
      </button>
    </div>
  );
}

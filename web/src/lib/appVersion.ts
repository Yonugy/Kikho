// Desktop app versions (2026-11): the latest release on GitHub, and
// comparing it with what each device reports (backend devices.app_version).
// Same rules as the app's own update check (tauri/src-tauri/src/update.rs).

// The GitHub repo the installers are released from. The download page
// reads it from here too.
export const GITHUB_REPO = "Yonugy/kikho";
export const LATEST_RELEASE_API = `https://api.github.com/repos/${GITHUB_REPO}/releases/latest`;

// "v0.3.1", "0.3.1" or "0.3.1-beta.2" -> [0, 3, 1]. Anything after the
// patch number is ignored. null if it is not a version.
export function parseVersion(v: string | null | undefined): [number, number, number] | null {
  if (!v) return null;
  const core = v.trim().replace(/^[vV]/, "").split(/[-+]/)[0];
  const parts = core.split(".");
  if (parts.length > 3 || parts.some((p) => !/^\d+$/.test(p))) return null;
  const [major, minor = "0", patch = "0"] = parts;
  return [Number(major), Number(minor), Number(patch)];
}

// True when `latest` is a higher version than `current`. False when
// either cannot be read, so a strange value never nags anyone.
export function isNewer(latest: string | null | undefined, current: string | null | undefined): boolean {
  const l = parseVersion(latest);
  const c = parseVersion(current);
  if (!l || !c) return false;
  for (let i = 0; i < 3; i++) {
    if (l[i] !== c[i]) return l[i] > c[i];
  }
  return false;
}

// The latest released version ("0.3.1"), or null if GitHub cannot be
// asked (offline, rate limited, no release yet). Pre-releases never count:
// GitHub's "latest release" skips them.
export async function fetchLatestVersion(): Promise<string | null> {
  try {
    const res = await fetch(LATEST_RELEASE_API, { headers: { Accept: "application/vnd.github+json" } });
    if (!res.ok) return null;
    const body = (await res.json()) as { tag_name?: string };
    const tag = body.tag_name ?? "";
    return parseVersion(tag) ? tag.replace(/^[vV]/, "") : null;
  } catch {
    return null;
  }
}

// How the website names the app a device runs.
export function appVersionLabel(version: string | null): string {
  return version ? `Kikho v${version}` : "Older KeyCount app";
}

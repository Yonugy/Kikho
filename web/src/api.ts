// Thin fetch wrapper around the Kikho Go backend (see ../backend).
// No axios/etc -- the API surface is small enough that plain fetch is
// simpler and has zero extra dependencies.

export const API_URL = import.meta.env.VITE_API_URL || "http://localhost:8080";

// The storage keys keep the old KeyCount names on purpose: renaming them
// would sign everyone out of the website.
const TOKEN_KEY = "keycount_token";
const REFRESH_TOKEN_KEY = "keycount_refresh_token";
const USERNAME_KEY = "keycount_username";

export function getToken(): string | null {
  return localStorage.getItem(TOKEN_KEY);
}

export function getRefreshToken(): string | null {
  return localStorage.getItem(REFRESH_TOKEN_KEY);
}

export function getUsername(): string | null {
  return localStorage.getItem(USERNAME_KEY);
}

export function setSession(token: string, refreshToken: string, username: string) {
  localStorage.setItem(TOKEN_KEY, token);
  localStorage.setItem(REFRESH_TOKEN_KEY, refreshToken);
  localStorage.setItem(USERNAME_KEY, username);
}

export function clearSession() {
  localStorage.removeItem(TOKEN_KEY);
  localStorage.removeItem(REFRESH_TOKEN_KEY);
  localStorage.removeItem(USERNAME_KEY);
}

// `code` and `retryAfterSeconds` were added 2026-11 with the account
// features: the backend now sends a machine-readable code next to the
// sentence (e.g. "rate_limited", "wrong_password", "email_not_verified",
// "invalid_or_expired_token"), and for a 429 how long to wait. Pages use
// the code to decide what to show; the sentence in `message` is already
// written for people and can be shown as it is.
export class ApiError extends Error {
  status: number;
  code?: string;
  retryAfterSeconds?: number;
  constructor(status: number, message: string, code?: string, retryAfterSeconds?: number) {
    super(message);
    this.status = status;
    this.code = code;
    this.retryAfterSeconds = retryAfterSeconds;
  }
}

// One place for "what do I show when a call failed": the backend's own
// sentence when there is one, otherwise a plain fallback (the request
// never got an answer, e.g. offline or the backend is still waking up).
export function errorMessage(err: unknown, fallback = "Could not reach the server. Check your connection and try again."): string {
  return err instanceof ApiError ? err.message : fallback;
}

// Added 2026-09-02 (the multi-user/leaderboards phase): the backend now
// issues a short-lived (15min) access token plus a long-lived (30-day,
// rotating) refresh token instead of one flat 7-day JWT -- see auth.go's
// own note on why. That means a request can now fail with 401 simply
// because the access token aged out mid-session, not just because the
// user was never signed in -- request() below transparently exchanges
// the refresh token for a new pair and retries once before giving up,
// so an expired access token is invisible to every call site; they still
// just get back data or a real ApiError.
//
// refreshPromise de-dupes concurrent refreshes: if three queries all hit
// a 401 around the same moment, only the first actually calls
// /v1/auth/refresh (which rotates and invalidates the token it's given --
// see auth.go) and the other two await that same in-flight promise
// instead of racing to spend an already-rotated refresh token against
// each other.
let refreshPromise: Promise<string> | null = null;

async function refreshAccessToken(): Promise<string> {
  const refreshToken = getRefreshToken();
  if (!refreshToken) {
    clearSession();
    throw new ApiError(401, "Not signed in.");
  }

  if (!refreshPromise) {
    refreshPromise = (async () => {
      const res = await fetch(`${API_URL}/v1/auth/refresh`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ refresh_token: refreshToken }),
      });
      if (!res.ok) {
        clearSession();
        throw new ApiError(res.status, "Your session expired -- please sign in again.");
      }
      const body: AuthResponse = await res.json();
      setSession(body.token, body.refresh_token, body.username);
      return body.token;
    })().finally(() => {
      refreshPromise = null;
    });
  }
  return refreshPromise;
}

async function request<T>(path: string, options: RequestInit = {}, isRetryAfterRefresh = false): Promise<T> {
  const token = getToken();
  const headers: Record<string, string> = {
    "Content-Type": "application/json",
    ...(options.headers as Record<string, string>),
  };
  if (token) headers["Authorization"] = `Bearer ${token}`;

  const res = await fetch(`${API_URL}${path}`, { ...options, headers });

  // Try exactly one silent refresh-and-retry per request -- never for the
  // refresh call itself (that would loop), never on a second attempt
  // (isRetryAfterRefresh), and only when there's actually a refresh token
  // to try (an anonymous call, e.g. fetchPublicProfile with nobody signed
  // in on this browser, should just surface its 401/404 normally).
  if (res.status === 401 && !isRetryAfterRefresh && path !== "/v1/auth/refresh" && getRefreshToken()) {
    await refreshAccessToken(); // throws (and clears session) if the refresh itself fails
    return request<T>(path, options, true);
  }

  if (!res.ok) {
    let message = `Request failed (${res.status})`;
    let code: string | undefined;
    let retryAfterSeconds: number | undefined;
    try {
      const body = await res.json();
      if (body?.error) message = body.error;
      if (typeof body?.code === "string") code = body.code;
      if (typeof body?.retry_after_seconds === "number") retryAfterSeconds = body.retry_after_seconds;
    } catch {
      // response wasn't JSON, keep the generic message
    }
    if (retryAfterSeconds === undefined) {
      const header = Number(res.headers.get("Retry-After"));
      if (Number.isFinite(header) && header > 0) retryAfterSeconds = header;
    }
    // Only a 401 ends the session. A 403 (wrong current password, email
    // not verified) and a 429 leave the user signed in.
    if (res.status === 401) clearSession();
    throw new ApiError(res.status, message, code, retryAfterSeconds);
  }

  if (res.status === 204) return undefined as T;
  return res.json();
}

// --- types, matching the backend's JSON shapes exactly -------------------

export interface AuthResponse {
  token: string;
  refresh_token: string;
  user_id: number;
  username: string;
  // Added 2026-11. false means signed in, but leaderboards, friends and
  // the public profile stay locked until the emailed link is opened.
  email_verified?: boolean;
}

export interface Stats {
  range: string;
  total_keystrokes: number;
  total_clicks: number;
  active_minutes: number;
  current_streak: number;
  longest_streak: number;
  // Added 2026-09-07 for the Week/Month/All-time "daily average" row --
  // active_days is how many days in the range had any recorded activity
  // (the avg_* fields are already divided by it, not by the range's full
  // calendar length -- see the backend's own comment on why).
  active_days: number;
  avg_keystrokes: number;
  avg_clicks: number;
  avg_active_minutes: number;
}

export interface AppStat {
  app_name: string;
  keystrokes: number;
  clicks: number;
}

export interface DayStat {
  date: string; // YYYY-MM-DD
  total_keystrokes: number;
  total_clicks: number;
  active_minutes: number;
}

// One point per minute that actually had activity (sparse -- a quiet
// minute just doesn't appear rather than showing up as a zero). The
// caller is responsible for supplying since/until in its OWN timezone
// terms and for bucketing bucket_start_ts back into local hours -- this
// endpoint does no timezone math at all, see day_buckets.go's handler
// comment on the backend.
export interface DayBucketPoint {
  bucket_start_ts: number; // unix seconds, UTC instant
  keystrokes: number;
  clicks: number;
}

export type Range = "today" | "week" | "month" | "all";

// --- leaderboards & public profiles (2026-09-02) --------------------------

// Global rankings -- every registered user, no friendship gating (see
// leaderboards.go's own note on that scope decision). Every name links
// to its profile page (2026-12): a profile the viewer may not see still
// shows the username and join date. `public_profile` is true when that
// user's profile visibility is "everyone".
export interface LeaderboardEntry {
  rank: number;
  username: string;
  value: number;
  public_profile: boolean;
}

export type LeaderboardWindow = "daily" | "weekly" | "alltime";

// "friends" scope added 2026-09-11 alongside the friendships feature
// (FriendsView.tsx) -- see leaderboards.go's own note on what it
// includes (you plus your accepted friends).
export type LeaderboardScope = "global" | "friends";

// Who can see your profile page (2026-12, backend migration 00005).
// New accounts start as "friends".
export type ProfileVisibility = "everyone" | "friends" | "only_me";

export interface Settings {
  username: string;
  // Kept for older code: true only when profile_visibility is "everyone".
  public_profile: boolean;
  profile_visibility: ProfileVisibility;
  // Added 2026-09-02 for the authenticated "Profile" tab, which shows
  // your own username and join date whatever your visibility setting.
  member_since: string; // YYYY-MM-DD
  // Added 2026-11 for the Account section of Settings and the "verify
  // your email" banner. pending_email is the address a not-yet-confirmed
  // change of email is waiting on, or null.
  email: string;
  email_verified: boolean;
  pending_email: string | null;
}

// One computer registered to upload counts (the desktop app), as listed
// in Settings. last_seen_at is an ISO timestamp, or null if it never synced.
export interface Device {
  id: number;
  name: string;
  platform: string;
  last_seen_at: string | null;
  // The desktop app's version (2026-11). null for KeyCount 0.2.x and the
  // Python agent, which never report one.
  app_version: string | null;
}

// What /u/:username gets (2026-12). The owner, and whoever the owner's
// visibility setting allows, get the full profile. Everyone else gets
// RestrictedProfile: the username and join date only. visibility is the
// owner's setting as this viewer should see it (an owner with an
// unverified email shows as "only_me" to others).
export type ProfileResponse = PublicProfile | RestrictedProfile;

export interface RestrictedProfile {
  username: string;
  member_since: string; // YYYY-MM-DD
  visibility: ProfileVisibility;
  restricted: true;
}

export interface PublicProfile {
  username: string;
  member_since: string; // YYYY-MM-DD
  visibility: ProfileVisibility;
  restricted: false;
  total_keystrokes: number;
  total_clicks: number;
  active_minutes: number;
  current_streak: number;
  longest_streak: number;
  // Last ~90 days of daily keystroke totals (days with no activity are
  // omitted) for the public profile's activity calendar.
  activity: { date: string; total_keystrokes: number; total_clicks?: number }[];
}

// Friendships (2026-09-11, request/accept model -- see backend/friends.go).
// Same shape used for an accepted friend, an incoming request, and an
// outgoing request -- which list it's in is what distinguishes them, the
// entry itself doesn't carry a status field.
export interface FriendEntry {
  username: string;
  public_profile: boolean;
}

export interface FriendsList {
  friends: FriendEntry[];
  incoming_requests: FriendEntry[];
  outgoing_requests: FriendEntry[];
}

// --- calls -----------------------------------------------------------

export function login(email: string, password: string) {
  return request<AuthResponse>("/v1/auth/login", {
    method: "POST",
    body: JSON.stringify({ email, password }),
  });
}

// accept_terms (2026-11): the backend refuses a signup without it and
// records when, and which version, the terms were accepted. The signup
// form only lets this be sent once the box is ticked.
export function signup(email: string, username: string, password: string, acceptTerms: boolean) {
  return request<AuthResponse>("/v1/auth/signup", {
    method: "POST",
    body: JSON.stringify({ email, username, password, accept_terms: acceptTerms }),
  });
}

// The viewer's local date, sent so the backend can tell whether the
// current streak is still alive ("today or yesterday was active") by the
// viewer's calendar instead of UTC. Same format as utils' toLocalISODate,
// inlined to keep api.ts free of imports from utils (which imports types
// from here).
function localToday(): string {
  const d = new Date();
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;
}

export function fetchStats(range: Range) {
  return request<Stats>(`/v1/me/stats?range=${range}&today=${localToday()}`);
}

export function fetchAppsBreakdown(range: Range) {
  return request<AppStat[]>(`/v1/me/apps-breakdown?range=${range}`);
}

export function fetchHistory(days: number) {
  return request<DayStat[]>(`/v1/me/history?days=${days}`);
}

// since/until are unix seconds bounding the exact window to fetch -- see
// utils.ts's localDayBoundsUnix() for computing "one local calendar day"
// in those terms.
export function fetchDayBuckets(sinceTs: number, untilTs: number) {
  return request<DayBucketPoint[]>(`/v1/me/day-buckets?since=${sinceTs}&until=${untilTs}`);
}

// Per-app keystroke/click totals for the exact same one-local-calendar-day
// window as fetchDayBuckets (same since/until contract -- see that
// function's own note). Added 2026-09-02 as the payoff of the per-app
// sync accuracy fix (see agent.py's flush_bucket and ingest.go's
// active_minutes dedup, both changed the same day): unlike
// fetchAppsBreakdown's `range` param (which resolves "today" as UTC
// midnight on the backend -- wrong for browsing a specific LOCAL day, the
// same bug the local_date fix addressed elsewhere), this always takes an
// exact instant window the caller already computed in local-day terms.
// Reuses AppStat's shape (`{app_name, keystrokes, clicks}`) since the
// backend's day-apps JSON is identical to apps-breakdown's.
export function fetchDayApps(sinceTs: number, untilTs: number) {
  return request<AppStat[]>(`/v1/me/day-apps?since=${sinceTs}&until=${untilTs}`);
}

export function fetchLeaderboardKeystrokes(window: LeaderboardWindow, scope: LeaderboardScope = "global") {
  return request<LeaderboardEntry[]>(`/v1/leaderboards/keystrokes?window=${window}&scope=${scope}`);
}

export function fetchLeaderboardStreak(scope: LeaderboardScope = "global") {
  return request<LeaderboardEntry[]>(`/v1/leaderboards/streak?scope=${scope}`);
}

export function fetchSettings() {
  return request<Settings>("/v1/me/settings");
}

export function updateProfileVisibility(visibility: ProfileVisibility) {
  return request<Settings>("/v1/me/settings", {
    method: "PATCH",
    body: JSON.stringify({ profile_visibility: visibility }),
  });
}

// True when the saved access token's expiry time has passed (or is about
// to). Only reads the token's own "exp" field, nothing is checked here.
function accessTokenExpired(): boolean {
  const token = getToken();
  if (!token) return false;
  try {
    const payload = JSON.parse(atob(token.split(".")[1].replace(/-/g, "+").replace(/_/g, "/")));
    return typeof payload.exp === "number" && payload.exp * 1000 < Date.now() + 10_000;
  } catch {
    return false;
  }
}

// Callable with nobody signed in. When someone is signed in, request()
// sends their token so a friend (or the owner) sees the full profile.
// The backend never answers 401 here, it treats an expired token as
// "signed out", so request() would never refresh it on its own. That
// would show a friend "only friends can see this" once their 15 minute
// access token ran out, so an expired token is refreshed first. If that
// refresh fails the visitor simply carries on signed out.
export async function fetchPublicProfile(username: string) {
  if (getRefreshToken() && accessTokenExpired()) {
    try {
      await refreshAccessToken();
    } catch {
      // refreshAccessToken already cleared the session
    }
  }
  return request<ProfileResponse>(`/v1/users/${encodeURIComponent(username)}/public-profile?today=${localToday()}`);
}

export function fetchFriends() {
  return request<FriendsList>("/v1/friends");
}

export function sendFriendRequest(username: string) {
  return request<{ status: string }>("/v1/friends/request", {
    method: "POST",
    body: JSON.stringify({ username }),
  });
}

// Also used to cancel a request YOU sent -- the backend's decline
// endpoint works from either side of a pending request, see its own
// comment. FriendsView.tsx calls this same function for both the
// addressee's "Decline" button and the requester's "Cancel" button.
export function declineFriendRequest(username: string) {
  return request<{ status: string }>(`/v1/friends/${encodeURIComponent(username)}/decline`, {
    method: "POST",
  });
}

export function acceptFriendRequest(username: string) {
  return request<{ status: string }>(`/v1/friends/${encodeURIComponent(username)}/accept`, {
    method: "POST",
  });
}

export function removeFriend(username: string) {
  return request<{ status: string }>(`/v1/friends/${encodeURIComponent(username)}`, {
    method: "DELETE",
  });
}

// --- account features (2026-11) --------------------------------------------
// See backend/README.md, "Accounts and sign-in", for what each one does
// and every way it can fail.

// Always resolves the same way whether or not the email has an account --
// the backend deliberately does not say which.
export function forgotPassword(email: string) {
  return request<{ status: string; message: string }>("/v1/auth/forgot-password", {
    method: "POST",
    body: JSON.stringify({ email }),
  });
}

export function resetPassword(token: string, newPassword: string) {
  return request<{ status: string }>("/v1/auth/reset-password", {
    method: "POST",
    body: JSON.stringify({ token, new_password: newPassword }),
  });
}

export function verifyEmail(token: string) {
  return request<{ status: string }>("/v1/auth/verify-email", {
    method: "POST",
    body: JSON.stringify({ token }),
  });
}

// status is "sent", or "already_verified" if there was nothing to do.
export function resendVerification() {
  return request<{ status: string }>("/v1/auth/resend-verification", { method: "POST" });
}

export function confirmEmailChange(token: string) {
  return request<{ status: string; email: string }>("/v1/auth/confirm-email-change", {
    method: "POST",
    body: JSON.stringify({ token }),
  });
}

// Changing the password signs every browser out, this one included. The
// response carries a fresh token pair for this browser, saved here so the
// user stays signed in on the device they made the change from.
export async function changePassword(currentPassword: string, newPassword: string) {
  const resp = await request<AuthResponse>("/v1/me/change-password", {
    method: "POST",
    body: JSON.stringify({ current_password: currentPassword, new_password: newPassword }),
  });
  setSession(resp.token, resp.refresh_token, resp.username);
  return resp;
}

// Sends a confirmation link to the new address. The email only changes
// once that link is opened.
export function changeEmail(password: string, newEmail: string) {
  return request<{ status: string; pending_email: string }>("/v1/me/change-email", {
    method: "POST",
    body: JSON.stringify({ password, new_email: newEmail }),
  });
}

export function deleteAccount(password: string) {
  return request<{ status: string }>("/v1/me/delete-account", {
    method: "POST",
    body: JSON.stringify({ password }),
  });
}

export function fetchDevices() {
  return request<Device[]>("/v1/me/devices");
}

export function removeDevice(id: number) {
  return request<{ status: string }>(`/v1/me/devices/${id}`, { method: "DELETE" });
}

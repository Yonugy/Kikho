import { useState } from "react";
import { Link, useLocation } from "react-router-dom";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import {
  acceptFriendRequest,
  ApiError,
  declineFriendRequest,
  fetchFriends,
  fetchSettings,
  getToken,
  getUsername,
  sendFriendRequest,
} from "../api";
import { friendErrorText } from "../lib/friendErrors";

// Friend button on a public profile page, /u/:username (2026-12). Lets a
// shared profile link turn into a friend request. Uses the same friends
// API and the same ["friends"] query as the dashboard's Friends tab, so
// both stay in step. What it shows:
//   not signed in            "Sign in to add as a friend", and back here after
//   your own profile         nothing
//   already friends          "Friends"
//   you sent a request       "Request sent" and "Cancel request"
//   they sent you a request  "Accept friend request"
//   email not verified       a note that friend requests need a verified email
//   otherwise                "Add friend"
export default function ProfileFriendButton({ username }: { username: string }) {
  const location = useLocation();
  const queryClient = useQueryClient();
  const signedIn = !!getToken();
  const isSelf = signedIn && getUsername() === username;

  // staleTime 0: coming back to this tab always reloads the friend lists,
  // so a request sent or cancelled in another tab shows up straight away.
  const friendsQuery = useQuery({
    queryKey: ["friends"],
    queryFn: fetchFriends,
    enabled: signedIn && !isSelf,
    staleTime: 0,
  });
  const settingsQuery = useQuery({ queryKey: ["settings"], queryFn: fetchSettings, enabled: signedIn && !isSelf });
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  if (!signedIn) {
    return (
      <Link
        to="/login"
        state={{ from: { pathname: location.pathname, search: location.search } }}
        data-click-sound
        className="kc-button-link"
        style={primaryStyle}
      >
        Sign in to add as a friend
      </Link>
    );
  }
  if (isSelf || !friendsQuery.data) return null;

  const list = friendsQuery.data;
  const has = (entries: { username: string }[]) => entries.some((f) => f.username === username);

  if (has(list.friends)) return <span style={statusStyle}>✓ Friends</span>;

  const outgoing = has(list.outgoing_requests);
  const incoming = has(list.incoming_requests);
  const unverified = settingsQuery.data ? !settingsQuery.data.email_verified : false;

  if (!incoming && !outgoing && unverified) {
    return <VerifyNote />;
  }

  // Every action reloads the friend lists afterwards, success or not, so
  // a change made in another tab meanwhile shows up instead of a stale
  // button.
  async function run(action: () => Promise<unknown>) {
    setBusy(true);
    setError(null);
    try {
      await action();
    } catch (err) {
      if (err instanceof ApiError && err.code === "email_not_verified") {
        setError("verify");
      } else {
        setError(friendErrorText(err));
      }
    } finally {
      setBusy(false);
      queryClient.invalidateQueries({ queryKey: ["friends"] });
      // Becoming friends can unlock a "friends only" profile (2026-12).
      queryClient.invalidateQueries({ queryKey: ["public-profile", username] });
    }
  }

  const errorLine =
    error === "verify" ? <VerifyNote /> : error && <div style={{ color: "#e34948", fontSize: 13 }}>{error}</div>;

  if (outgoing) {
    return (
      <div style={{ display: "flex", flexDirection: "column", alignItems: "flex-start", gap: 6 }}>
        <div style={{ display: "flex", alignItems: "center", gap: 8, flexWrap: "wrap" }}>
          <span style={statusStyle}>✓ Request sent</span>
          <button
            onClick={() => run(() => declineFriendRequest(username))}
            disabled={busy}
            style={{ ...quietStyle, opacity: busy ? 0.6 : 1, cursor: busy ? "default" : "pointer" }}
          >
            {busy ? "Cancelling..." : "Cancel request"}
          </button>
        </div>
        {errorLine}
      </div>
    );
  }

  return (
    <div style={{ display: "flex", flexDirection: "column", alignItems: "flex-start", gap: 6 }}>
      <button
        onClick={() => run(() => (incoming ? acceptFriendRequest(username) : sendFriendRequest(username)))}
        disabled={busy}
        style={{ ...primaryStyle, opacity: busy ? 0.6 : 1, cursor: busy ? "default" : "pointer" }}
      >
        {busy ? "Sending..." : incoming ? "Accept friend request" : "Add friend"}
      </button>
      {errorLine}
    </div>
  );
}

function VerifyNote() {
  return (
    <div style={{ fontSize: 13, color: "var(--text-secondary)", lineHeight: 1.5 }}>
      Friend requests need a verified email.{" "}
      <Link to="/app" data-click-sound style={{ color: "var(--accent)" }}>
        Open your dashboard
      </Link>{" "}
      to resend the verification email.
    </div>
  );
}

const primaryStyle: React.CSSProperties = {
  display: "inline-block",
  background: "var(--accent)",
  border: "none",
  borderRadius: 6,
  padding: "8px 16px",
  color: "var(--accent-ink)",
  fontSize: 14,
  fontWeight: 600,
  textDecoration: "none",
  cursor: "pointer",
};

const quietStyle: React.CSSProperties = {
  background: "none",
  border: "1px solid var(--border)",
  borderRadius: 6,
  padding: "7px 12px",
  color: "var(--text-secondary)",
  fontSize: 13,
  cursor: "pointer",
};

// A status, not a button (2026-12): no border, a soft filled pill, muted
// text and a tick, so it never looks clickable next to Cancel request,
// which keeps the bordered button look and the hover lift.
const statusStyle: React.CSSProperties = {
  display: "inline-block",
  background: "var(--gridline)",
  border: "none",
  borderRadius: 999,
  padding: "6px 12px",
  color: "var(--text-muted)",
  fontSize: 13,
  cursor: "default",
  userSelect: "none",
};

import { useState } from "react";
import { Link, useLocation } from "react-router-dom";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { friendErrorText } from "../lib/friendErrors";
import ProfileLinkRow from "./ProfileLinkRow";
import { visibilityLabel } from "../lib/profileVisibility";
import {
  fetchSettings,
  fetchFriends,
  sendFriendRequest,
  acceptFriendRequest,
  declineFriendRequest,
  removeFriend,
  type FriendEntry,
} from "../api";

// Request/accept friendships (2026-09-11, direct request) -- the last
// piece of the design doc's "multi-user + leaderboards" milestone, see
// backend/friends.go's own note. This tab owns all of search/add,
// incoming/outgoing requests, and the current friends list; the
// Leaderboards tab only gets a thin Global/Friends toggle, it doesn't
// duplicate any of this management UI.
//
// One query (["friends"]) backs all three lists, and every mutation
// below just invalidates it rather than hand-updating each list in
// place -- this tab is never going to see enough traffic for an extra
// round trip per action to matter, and invalidate-on-success is a lot
// less code to get wrong than reproducing the backend's request/accept/
// decline logic three times over on the client.
interface FriendsViewProps {
  // Opens Settings, where you choose who can see your profile.
  onManageVisibility: () => void;
}

export default function FriendsView({ onManageVisibility }: FriendsViewProps) {
  const queryClient = useQueryClient();
  const [usernameInput, setUsernameInput] = useState("");
  const [requestError, setRequestError] = useState<string | null>(null);
  const [requestSuccess, setRequestSuccess] = useState<string | null>(null);

  // staleTime 0 (2026-12): coming back to this tab always reloads the
  // lists, so a request sent or cancelled in another tab (for example
  // from a profile page) shows up straight away.
  const friendsQuery = useQuery({
    queryKey: ["friends"],
    queryFn: fetchFriends,
    staleTime: 0,
  });
  const settingsQuery = useQuery({ queryKey: ["settings"], queryFn: fetchSettings });
  const settings = settingsQuery.data;
  // Shown above the lists when Decline, Cancel or Remove fails (for
  // example because the other tab already did it).
  const [listError, setListError] = useState<string | null>(null);

  function invalidate() {
    queryClient.invalidateQueries({ queryKey: ["friends"] });
  }

  const sendMutation = useMutation({
    mutationFn: (username: string) => sendFriendRequest(username),
    onSuccess: () => {
      setRequestError(null);
      setRequestSuccess(`Friend request sent to ${usernameInput}.`);
      setUsernameInput("");
      invalidate();
    },
    onError: (err) => {
      setRequestSuccess(null);
      setRequestError(friendErrorText(err));
      invalidate();
    },
  });

  // Accepting can be refused since 2026-11 (403 while your email is not
  // verified), and before this it failed silently, so its error is shown
  // above the request list with the backend's own sentence.
  const [acceptError, setAcceptError] = useState<string | null>(null);
  const acceptMutation = useMutation({
    mutationFn: (username: string) => acceptFriendRequest(username),
    onSuccess: () => {
      setAcceptError(null);
      invalidate();
    },
    onError: (err) => {
      setAcceptError(friendErrorText(err));
      invalidate();
    },
  });

  const declineMutation = useMutation({
    mutationFn: (username: string) => declineFriendRequest(username),
    onSuccess: () => setListError(null),
    onError: (err) => setListError(friendErrorText(err)),
    onSettled: invalidate,
  });

  const removeMutation = useMutation({
    mutationFn: (username: string) => removeFriend(username),
    onSuccess: () => setListError(null),
    onError: (err) => setListError(friendErrorText(err)),
    onSettled: invalidate,
  });

  function handleSendRequest(e: React.FormEvent) {
    e.preventDefault();
    const trimmed = usernameInput.trim();
    if (!trimmed) return;
    setRequestError(null);
    setRequestSuccess(null);
    sendMutation.mutate(trimmed);
  }

  const data = friendsQuery.data;
  // Dimmed with a "not allowed" cursor until a username is typed (2026-12),
  // so it looks as unavailable as it is.
  const sendDisabled = sendMutation.isPending || !usernameInput.trim();

  return (
    <div style={{ display: "flex", flexDirection: "column", gap: 28, maxWidth: 560 }}>
      <section>
        <h2 style={{ fontSize: 15, color: "var(--text-secondary)", fontWeight: 600, margin: "0 0 12px" }}>
          Add a friend
        </h2>
        <form onSubmit={handleSendRequest} style={{ display: "flex", gap: 8 }}>
          <input
            type="text"
            placeholder="Username"
            value={usernameInput}
            onChange={(e) => setUsernameInput(e.target.value)}
            style={inputStyle}
          />
          <button
            type="submit"
            disabled={sendDisabled}
            title={usernameInput.trim() ? undefined : "Type a username first"}
            style={{ ...buttonStyle, opacity: sendDisabled ? 0.5 : 1, cursor: sendDisabled ? "not-allowed" : "pointer" }}
          >
            {sendMutation.isPending ? "..." : "Send request"}
          </button>
        </form>
        {requestError && <p style={{ margin: "8px 0 0", fontSize: 13, color: "#e34948" }}>{requestError}</p>}
        {requestSuccess && <p style={{ margin: "8px 0 0", fontSize: 13, color: "var(--success)" }}>{requestSuccess}</p>}
      </section>

      {friendsQuery.isLoading && <div style={{ color: "var(--text-muted)" }}>Loading...</div>}
      {friendsQuery.isError && <div style={{ color: "#e34948" }}>Couldn't load your friends.</div>}

      {acceptError && <div style={{ fontSize: 13, color: "#e34948" }}>{acceptError}</div>}
      {listError && <div style={{ fontSize: 13, color: "#e34948" }}>{listError}</div>}

      {data && data.incoming_requests.length > 0 && (
        <FriendListSection
          title="Requests waiting on you"
          entries={data.incoming_requests}
          renderActions={(entry) => (
            <>
              <SmallButton
                label="Accept"
                accent
                disabled={acceptMutation.isPending}
                onClick={() => acceptMutation.mutate(entry.username)}
              />
              <SmallButton
                label="Decline"
                disabled={declineMutation.isPending}
                onClick={() => declineMutation.mutate(entry.username)}
              />
            </>
          )}
        />
      )}

      {data && data.outgoing_requests.length > 0 && (
        <FriendListSection
          title="Requests you sent"
          entries={data.outgoing_requests}
          renderActions={(entry) => (
            <SmallButton
              label="Cancel"
              disabled={declineMutation.isPending}
              onClick={() => declineMutation.mutate(entry.username)}
            />
          )}
        />
      )}

      {data && (
        <FriendListSection
          title="Friends"
          entries={data.friends}
          emptyMessage="No friends yet -- send a request above to get started."
          renderActions={(entry) => (
            <SmallButton
              label="Remove"
              disabled={removeMutation.isPending}
              onClick={() => removeMutation.mutate(entry.username)}
            />
          )}
        />
      )}

      {/* Invite friends with your profile link (2026-12). */}
      {settings && (
        <section>
          <h2 style={{ fontSize: 15, color: "var(--text-secondary)", fontWeight: 600, margin: "0 0 8px" }}>
            Invite friends
          </h2>
          {/* Shown for every visibility choice: a private page still
              shows your username and lets people send a request. */}
          <p style={{ margin: "0 0 10px", fontSize: 13, color: "var(--text-muted)", lineHeight: 1.5 }}>
            Share your profile link. Anyone who opens it can send you a friend request.
          </p>
          <ProfileLinkRow username={settings.username} />
          <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between", gap: 12, flexWrap: "wrap", marginTop: 10 }}>
            <p style={{ margin: 0, fontSize: 13, color: "var(--text-muted)", lineHeight: 1.5 }}>
              Who can see your stats: {visibilityLabel(settings.profile_visibility)}
            </p>
            <SmallButton label="Change" onClick={onManageVisibility} />
          </div>
        </section>
      )}
    </div>
  );
}

interface FriendListSectionProps {
  title: string;
  entries: FriendEntry[];
  emptyMessage?: string;
  renderActions: (entry: FriendEntry) => React.ReactNode;
}

function FriendListSection({ title, entries, emptyMessage, renderActions }: FriendListSectionProps) {
  const location = useLocation();
  return (
    <section>
      <h2 style={{ fontSize: 15, color: "var(--text-secondary)", fontWeight: 600, margin: "0 0 12px" }}>
        {title}
      </h2>
      {entries.length === 0 && emptyMessage && (
        <p style={{ margin: 0, fontSize: 13, color: "var(--text-muted)" }}>{emptyMessage}</p>
      )}
      {entries.length > 0 && (
        <div
          style={{
            background: "var(--surface-1)",
            border: "1px solid var(--border)",
            borderRadius: 10,
            overflow: "hidden",
          }}
        >
          {entries.map((entry) => (
            <div
              key={entry.username}
              style={{
                display: "flex",
                alignItems: "center",
                justifyContent: "space-between",
                padding: "10px 16px",
                fontSize: 14,
                borderBottom: "1px solid var(--gridline)",
              }}
            >
              <span style={{ color: "var(--text-primary)" }}>
                {/* Every name links to its profile page (2026-12). What
                    it shows depends on that user's visibility setting. */}
                <Link
                  to={`/u/${encodeURIComponent(entry.username)}`}
                  data-click-sound
                  state={{ from: location.pathname + location.search }}
                  style={{ color: "inherit", textDecoration: "none" }}
                  onMouseEnter={(e) => (e.currentTarget.style.textDecoration = "underline")}
                  onMouseLeave={(e) => (e.currentTarget.style.textDecoration = "none")}
                >
                  {entry.username}
                </Link>
              </span>
              <div style={{ display: "flex", gap: 6 }}>{renderActions(entry)}</div>
            </div>
          ))}
        </div>
      )}
    </section>
  );
}

interface SmallButtonProps {
  label: string;
  onClick: () => void;
  disabled?: boolean;
  accent?: boolean;
}

function SmallButton({ label, onClick, disabled, accent }: SmallButtonProps) {
  return (
    <button
      onClick={onClick}
      disabled={disabled}
      style={{
        background: accent ? "var(--accent)" : "none",
        border: "1px solid " + (accent ? "var(--accent)" : "var(--border)"),
        borderRadius: 6,
        padding: "5px 10px",
        color: accent ? "var(--accent-ink)" : "var(--text-secondary)",
        fontSize: 12,
        cursor: disabled ? "default" : "pointer",
        opacity: disabled ? 0.6 : 1,
      }}
    >
      {label}
    </button>
  );
}

const inputStyle: React.CSSProperties = {
  flex: 1,
  background: "var(--plane)",
  border: "1px solid var(--border)",
  borderRadius: 6,
  padding: "10px 12px",
  color: "var(--text-primary)",
  fontSize: 14,
  outline: "none",
};

const buttonStyle: React.CSSProperties = {
  background: "var(--accent)",
  border: "none",
  borderRadius: 6,
  padding: "10px 14px",
  color: "var(--accent-ink)",
  fontSize: 14,
  fontWeight: 600,
  cursor: "pointer",
  whiteSpace: "nowrap",
};

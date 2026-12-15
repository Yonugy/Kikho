import { useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { appVersionLabel } from "../lib/appVersion";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import {
  changeEmail,
  changePassword,
  clearSession,
  deleteAccount,
  errorMessage,
  fetchDevices,
  removeDevice,
  resendVerification,
  type Device,
  type Settings,
} from "../api";

// The Account part of the Settings tab (2026-11): email, password,
// devices, delete account. Rendered by SettingsView below the public
// profile card, with the settings it has already loaded.
//
// Every form here follows the same pattern: a disabled button with a
// "...ing" label while the request runs, then either a green line saying
// what happened or the backend's own sentence in red. Entering a wrong
// current password never signs the user out (the backend answers 403 for
// that, not 401), and after five wrong tries it asks them to wait.

interface AccountSettingsProps {
  settings: Settings;
}

export default function AccountSettings({ settings }: AccountSettingsProps) {
  return (
    <>
      <SectionTitle>Email</SectionTitle>
      <EmailCard settings={settings} />

      <SectionTitle>Password</SectionTitle>
      <PasswordCard />

      <SectionTitle>Devices</SectionTitle>
      <DevicesCard />

      <SectionTitle>Delete account</SectionTitle>
      <DeleteAccountCard username={settings.username} />

      <div style={{ fontSize: 13, color: "var(--text-muted)", lineHeight: 1.5 }}>
        What is stored and who can see it:{" "}
        <Link to="/privacy" data-click-sound style={{ color: "var(--accent)" }}>
          Privacy Policy
        </Link>
        {" · "}
        <Link to="/terms" data-click-sound style={{ color: "var(--accent)" }}>
          Terms of Use
        </Link>
      </div>
    </>
  );
}

// --- email -------------------------------------------------------------------

function EmailCard({ settings }: { settings: Settings }) {
  const queryClient = useQueryClient();
  const [resend, setResend] = useState<FormState>(idle);
  const [open, setOpen] = useState(false);
  const [newEmail, setNewEmail] = useState("");
  const [password, setPassword] = useState("");
  const [change, setChange] = useState<FormState>(idle);

  async function handleResend() {
    setResend({ busy: true });
    try {
      const resp = await resendVerification();
      if (resp.status === "already_verified") {
        queryClient.invalidateQueries({ queryKey: ["settings"] });
        setResend({ busy: false, ok: "Your email is already verified." });
      } else {
        setResend({ busy: false, ok: "Sent. Check your inbox and your spam folder. Only the newest link works." });
      }
    } catch (err) {
      setResend({ busy: false, error: errorMessage(err) });
    }
  }

  async function handleChange(e: React.FormEvent) {
    e.preventDefault();
    setChange({ busy: true });
    try {
      const resp = await changeEmail(password, newEmail);
      setPassword("");
      setNewEmail("");
      setOpen(false);
      setChange({
        busy: false,
        ok: `We sent a confirmation link to ${resp.pending_email}. Your email changes when you open it. The link expires in 1 hour.`,
      });
      queryClient.invalidateQueries({ queryKey: ["settings"] });
    } catch (err) {
      setChange({ busy: false, error: errorMessage(err) });
    }
  }

  return (
    <Card>
      <div style={{ display: "flex", alignItems: "center", gap: 10, flexWrap: "wrap" }}>
        <span style={{ fontSize: 14, color: "var(--text-primary)", wordBreak: "break-all" }}>{settings.email}</span>
        <span
          style={{
            fontSize: 12,
            padding: "2px 8px",
            borderRadius: 999,
            border: "1px solid " + (settings.email_verified ? "var(--success)" : "var(--accent)"),
            color: settings.email_verified ? "var(--success)" : "var(--accent)",
          }}
        >
          {settings.email_verified ? "Verified" : "Not verified"}
        </span>
      </div>

      {!settings.email_verified && (
        <>
          <Hint>
            Open the link we emailed you to verify this address. Until then you won't appear on the global
            leaderboard, friend requests stay locked, and nobody else can see your profile stats.
          </Hint>
          <div>
            <button onClick={handleResend} disabled={resend.busy} style={quietButton}>
              {resend.busy ? "Sending..." : "Resend verification link"}
            </button>
          </div>
          <Result state={resend} />
        </>
      )}

      {settings.pending_email && (
        <Hint>
          Waiting for you to open the confirmation link sent to <strong>{settings.pending_email}</strong>. Until
          then your email stays as it is.
        </Hint>
      )}

      {!open ? (
        <div>
          <button
            onClick={() => {
              setOpen(true);
              setChange(idle);
            }}
            style={quietButton}
          >
            Change email
          </button>
        </div>
      ) : (
        <form onSubmit={handleChange} style={formColumn}>
          <input
            type="email"
            placeholder="New email"
            value={newEmail}
            onChange={(e) => setNewEmail(e.target.value)}
            required
            autoComplete="email"
            style={inputStyle}
          />
          <input
            type="password"
            placeholder="Current password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            required
            autoComplete="current-password"
            style={inputStyle}
          />
          <div style={{ display: "flex", gap: 8, flexWrap: "wrap" }}>
            <button type="submit" disabled={change.busy} style={primaryButton}>
              {change.busy ? "Sending..." : "Send confirmation link"}
            </button>
            <button
              type="button"
              onClick={() => {
                setOpen(false);
                setChange(idle);
              }}
              style={quietButton}
            >
              Cancel
            </button>
          </div>
        </form>
      )}
      <Result state={change} />
    </Card>
  );
}

// --- password ----------------------------------------------------------------

function PasswordCard() {
  const [current, setCurrent] = useState("");
  const [next, setNext] = useState("");
  const [confirm, setConfirm] = useState("");
  const [state, setState] = useState<FormState>(idle);

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    if (next !== confirm) {
      setState({ busy: false, error: "The two new passwords do not match." });
      return;
    }
    setState({ busy: true });
    try {
      // changePassword() also stores the fresh session the backend hands
      // back, so this browser stays signed in.
      await changePassword(current, next);
      setCurrent("");
      setNext("");
      setConfirm("");
      setState({ busy: false, ok: "Password changed. Every other browser was signed out." });
    } catch (err) {
      setState({ busy: false, error: errorMessage(err) });
    }
  }

  return (
    <Card>
      <form onSubmit={handleSubmit} style={formColumn}>
        <input
          type="password"
          placeholder="Current password"
          value={current}
          onChange={(e) => setCurrent(e.target.value)}
          required
          autoComplete="current-password"
          style={inputStyle}
        />
        <input
          type="password"
          placeholder="New password"
          value={next}
          onChange={(e) => setNext(e.target.value)}
          required
          minLength={8}
          maxLength={72}
          autoComplete="new-password"
          style={inputStyle}
        />
        <input
          type="password"
          placeholder="Repeat new password"
          value={confirm}
          onChange={(e) => setConfirm(e.target.value)}
          required
          minLength={8}
          maxLength={72}
          autoComplete="new-password"
          style={inputStyle}
        />
        <Hint>
          8 to 72 characters. Changing it signs you out of every other browser. The Kikho app on your
          computers keeps syncing.
        </Hint>
        <div>
          <button type="submit" disabled={state.busy} style={primaryButton}>
            {state.busy ? "Saving..." : "Change password"}
          </button>
        </div>
      </form>
      <Result state={state} />
    </Card>
  );
}

// --- devices -----------------------------------------------------------------

function platformLabel(platform: string): string {
  if (platform === "darwin") return "macOS";
  if (platform === "win32") return "Windows";
  if (platform === "linux") return "Linux";
  return platform;
}

function lastSeenLabel(iso: string | null): string {
  if (!iso) return "never synced";
  const seen = new Date(iso);
  if (Number.isNaN(seen.getTime())) return "last synced: unknown";
  return "last synced " + seen.toLocaleString(undefined, { dateStyle: "medium", timeStyle: "short" });
}

function DevicesCard() {
  const queryClient = useQueryClient();
  const devicesQuery = useQuery({ queryKey: ["devices"], queryFn: fetchDevices });
  // Two steps on purpose: the first click only arms the row.
  const [confirmId, setConfirmId] = useState<number | null>(null);
  const [state, setState] = useState<FormState>(idle);

  async function handleRemove(device: Device) {
    setState({ busy: true });
    try {
      await removeDevice(device.id);
      setConfirmId(null);
      setState({ busy: false, ok: `Removed ${device.name}. It can no longer upload to your account.` });
      queryClient.invalidateQueries({ queryKey: ["devices"] });
    } catch (err) {
      setState({ busy: false, error: errorMessage(err) });
    }
  }

  const devices = devicesQuery.data;

  return (
    <Card>
      <Hint>
        Computers signed in with the Kikho app. Removing one stops it uploading to your account. What it
        already uploaded stays, and signing in again on that computer adds it back.
      </Hint>
      {devicesQuery.isLoading && <div style={{ color: "var(--text-muted)", fontSize: 13 }}>Loading...</div>}
      {devicesQuery.isError && <div style={{ color: "#e34948", fontSize: 13 }}>Couldn't load your devices.</div>}
      {devices && devices.length === 0 && (
        <div style={{ color: "var(--text-muted)", fontSize: 13 }}>No devices yet. Sign in from the Kikho app to add one.</div>
      )}
      {devices && devices.length > 0 && (
        <div style={{ display: "flex", flexDirection: "column" }}>
          {devices.map((d) => (
            <div
              key={d.id}
              style={{
                display: "flex",
                justifyContent: "space-between",
                alignItems: "center",
                gap: 10,
                flexWrap: "wrap",
                padding: "10px 0",
                borderTop: "1px solid var(--gridline)",
              }}
            >
              <div style={{ minWidth: 0 }}>
                <div style={{ fontSize: 14, color: "var(--text-primary)", wordBreak: "break-all" }}>{d.name}</div>
                <div style={{ fontSize: 12, color: "var(--text-muted)" }}>
                  {platformLabel(d.platform)}, {appVersionLabel(d.app_version)}, {lastSeenLabel(d.last_seen_at)}
                </div>
              </div>
              {confirmId === d.id ? (
                <div style={{ display: "flex", gap: 6 }}>
                  <button onClick={() => handleRemove(d)} disabled={state.busy} style={dangerButton}>
                    {state.busy ? "Removing..." : "Yes, remove"}
                  </button>
                  <button onClick={() => setConfirmId(null)} disabled={state.busy} style={quietButton}>
                    Cancel
                  </button>
                </div>
              ) : (
                <button
                  onClick={() => {
                    setConfirmId(d.id);
                    setState(idle);
                  }}
                  style={quietButton}
                >
                  Remove
                </button>
              )}
            </div>
          ))}
        </div>
      )}
      <Result state={state} />
    </Card>
  );
}

// --- delete account ----------------------------------------------------------

function DeleteAccountCard({ username }: { username: string }) {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const [open, setOpen] = useState(false);
  const [password, setPassword] = useState("");
  const [typed, setTyped] = useState("");
  const [state, setState] = useState<FormState>(idle);

  // Second confirmation: the username has to be typed out exactly.
  const typedMatches = typed.trim() === username;

  async function handleDelete(e: React.FormEvent) {
    e.preventDefault();
    if (!typedMatches) return;
    setState({ busy: true });
    try {
      await deleteAccount(password);
      clearSession();
      queryClient.clear();
      navigate("/", { replace: true });
    } catch (err) {
      setState({ busy: false, error: errorMessage(err) });
    }
  }

  return (
    <Card danger>
      <Hint>
        Permanently deletes your account and everything stored for it on our server: your counts and daily
        totals, streaks, devices, friends and friend requests, and every signed-in session. This cannot be
        undone. Data the Kikho app keeps on your own computers is not touched.
      </Hint>
      {!open ? (
        <div>
          <button onClick={() => setOpen(true)} style={dangerButton}>
            Delete my account
          </button>
        </div>
      ) : (
        <form onSubmit={handleDelete} style={formColumn}>
          <input
            type="password"
            placeholder="Current password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            required
            autoComplete="current-password"
            style={inputStyle}
          />
          <label style={{ fontSize: 13, color: "var(--text-secondary)" }}>
            Type your username (<strong>{username}</strong>) to confirm:
            <input
              type="text"
              value={typed}
              onChange={(e) => setTyped(e.target.value)}
              autoComplete="off"
              style={{ ...inputStyle, marginTop: 6 }}
            />
          </label>
          <div style={{ display: "flex", gap: 8, flexWrap: "wrap" }}>
            <button
              type="submit"
              disabled={state.busy || !typedMatches || !password}
              style={{ ...dangerButton, opacity: state.busy || !typedMatches || !password ? 0.5 : 1 }}
            >
              {state.busy ? "Deleting..." : "Delete everything"}
            </button>
            <button
              type="button"
              onClick={() => {
                setOpen(false);
                setPassword("");
                setTyped("");
                setState(idle);
              }}
              disabled={state.busy}
              style={quietButton}
            >
              Cancel
            </button>
          </div>
        </form>
      )}
      <Result state={state} />
    </Card>
  );
}

// --- small shared pieces -------------------------------------------------------

interface FormState {
  busy: boolean;
  ok?: string;
  error?: string;
}

const idle: FormState = { busy: false };

function Result({ state }: { state: FormState }) {
  if (state.ok) return <div style={{ color: "var(--success)", fontSize: 13, lineHeight: 1.5 }}>{state.ok}</div>;
  if (state.error) return <div style={{ color: "#e34948", fontSize: 13, lineHeight: 1.5 }}>{state.error}</div>;
  return null;
}

function SectionTitle({ children }: { children: React.ReactNode }) {
  return <h2 style={{ fontSize: 15, color: "var(--text-secondary)", fontWeight: 600, margin: 0 }}>{children}</h2>;
}

function Hint({ children }: { children: React.ReactNode }) {
  return <p style={{ margin: 0, fontSize: 13, color: "var(--text-muted)", lineHeight: 1.5 }}>{children}</p>;
}

function Card({ children, danger }: { children: React.ReactNode; danger?: boolean }) {
  return (
    <div
      style={{
        background: "var(--surface-1)",
        border: "1px solid " + (danger ? "rgba(227, 73, 72, 0.5)" : "var(--border)"),
        borderRadius: 10,
        padding: 20,
        display: "flex",
        flexDirection: "column",
        gap: 14,
      }}
    >
      {children}
    </div>
  );
}

const formColumn: React.CSSProperties = { display: "flex", flexDirection: "column", gap: 10 };

const inputStyle: React.CSSProperties = {
  background: "var(--plane)",
  border: "1px solid var(--border)",
  borderRadius: 6,
  padding: "10px 12px",
  color: "var(--text-primary)",
  fontSize: 14,
  outline: "none",
  width: "100%",
  boxSizing: "border-box",
};

const primaryButton: React.CSSProperties = {
  background: "var(--accent)",
  border: "none",
  borderRadius: 6,
  padding: "8px 14px",
  color: "var(--accent-ink)",
  fontSize: 13,
  fontWeight: 600,
  cursor: "pointer",
};

const quietButton: React.CSSProperties = {
  background: "none",
  border: "1px solid var(--border)",
  borderRadius: 6,
  padding: "6px 12px",
  color: "var(--text-secondary)",
  fontSize: 13,
  cursor: "pointer",
};

const dangerButton: React.CSSProperties = {
  background: "none",
  border: "1px solid #e34948",
  borderRadius: 6,
  padding: "6px 12px",
  color: "#e34948",
  fontSize: 13,
  cursor: "pointer",
};

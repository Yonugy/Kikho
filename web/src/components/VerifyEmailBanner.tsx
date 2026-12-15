import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { errorMessage, fetchSettings, resendVerification } from "../api";

// Shown at the top of the dashboard while the signed-in user's email is
// not verified (2026-11). Unverified users can use their own dashboard
// and keep tracking; what stays locked is listed in the text. Reads the
// same ["settings"] query the Settings tab uses, so it disappears as soon
// as that query sees the email verified.
export default function VerifyEmailBanner() {
  const settingsQuery = useQuery({ queryKey: ["settings"], queryFn: fetchSettings });
  const [sending, setSending] = useState(false);
  const [notice, setNotice] = useState<{ ok: boolean; text: string } | null>(null);

  const settings = settingsQuery.data;
  if (!settings || settings.email_verified) return null;

  async function handleResend() {
    setSending(true);
    setNotice(null);
    try {
      const resp = await resendVerification();
      if (resp.status === "already_verified") {
        setNotice({ ok: true, text: "Your email is already verified." });
        settingsQuery.refetch();
      } else {
        setNotice({ ok: true, text: "Sent. Check your inbox and your spam folder. Only the newest link works." });
      }
    } catch (err) {
      setNotice({ ok: false, text: errorMessage(err) });
    } finally {
      setSending(false);
    }
  }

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
        alignItems: "center",
        gap: 12,
        flexWrap: "wrap",
      }}
    >
      <div style={{ fontSize: 13, color: "var(--text-secondary)", lineHeight: 1.5, flex: "1 1 260px" }}>
        <strong style={{ color: "var(--text-primary)" }}>Verify your email.</strong> We sent a link to{" "}
        <strong>{settings.email}</strong>. Until you open it you won't appear on the global leaderboard,
        friend requests stay locked, and nobody else can see your profile stats. Your counts keep syncing either way.
        {notice && (
          <div style={{ marginTop: 6, color: notice.ok ? "var(--success)" : "#e34948" }}>{notice.text}</div>
        )}
      </div>
      <button
        onClick={handleResend}
        disabled={sending}
        style={{
          background: "none",
          border: "1px solid var(--border)",
          borderRadius: 6,
          padding: "6px 12px",
          color: "var(--text-secondary)",
          fontSize: 13,
          cursor: sending ? "default" : "pointer",
          flexShrink: 0,
        }}
      >
        {sending ? "Sending..." : "Resend link"}
      </button>
    </div>
  );
}

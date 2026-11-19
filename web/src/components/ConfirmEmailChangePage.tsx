import { useState } from "react";
import { Link } from "react-router-dom";
import { useQueryClient } from "@tanstack/react-query";
import { confirmEmailChange, getToken } from "../api";
import AuthCard from "./AuthCard";
import { authButtonStyle, authErrorStyle, authNoteStyle } from "./authStyles";
import { useLinkAction } from "./useLinkAction";

// /confirm-email-change#token=... (2026-11), the page the link sent to a
// NEW address opens. Until this link is opened the account keeps its old
// email; opening it makes the switch.
export default function ConfirmEmailChangePage() {
  const queryClient = useQueryClient();
  const [newEmail, setNewEmail] = useState("");
  const state = useLinkAction(async (token) => {
    const resp = await confirmEmailChange(token);
    setNewEmail(resp.email);
    queryClient.invalidateQueries({ queryKey: ["settings"] });
  });
  const signedIn = !!getToken();
  const next = signedIn ? { to: "/app?tab=settings", label: "Back to settings" } : { to: "/login", label: "Sign in" };

  if (state.phase === "working") {
    return (
      <AuthCard title="Confirming your new email">
        <p style={authNoteStyle}>One moment...</p>
      </AuthCard>
    );
  }

  if (state.phase === "done") {
    return (
      <AuthCard title="Email changed">
        <p style={authNoteStyle}>
          Your KeyCount email is now <strong>{newEmail}</strong>. Use it the next time you sign in.
          Your old address no longer works for signing in.
        </p>
        <Link to={next.to} style={authButtonStyle} data-click-sound>
          {next.label}
        </Link>
      </AuthCard>
    );
  }

  return (
    <AuthCard title="Confirm your new email">
      {state.phase === "failed" ? (
        <div style={authErrorStyle}>{state.message}</div>
      ) : (
        <p style={authNoteStyle}>This page needs the link from the confirmation email.</p>
      )}
      <p style={{ ...authNoteStyle, fontSize: 13, color: "var(--text-muted)" }}>
        Your email has not been changed. To try again, start a new change of email from Settings in
        your dashboard.
      </p>
      <Link to={next.to} style={authButtonStyle} data-click-sound>
        {next.label}
      </Link>
    </AuthCard>
  );
}

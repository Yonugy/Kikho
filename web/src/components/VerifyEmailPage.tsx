import { Link } from "react-router-dom";
import { useQueryClient } from "@tanstack/react-query";
import { getToken, verifyEmail } from "../api";
import AuthCard from "./AuthCard";
import { authButtonStyle, authErrorStyle, authNoteStyle } from "./authStyles";
import { useLinkAction } from "./useLinkAction";

// /verify-email#token=... (2026-11), the page the "verify your email"
// link opens. It verifies straight away and says what happened. It works
// whether or not this browser is signed in, since the link is often
// opened on a phone while the account was created on a computer.
export default function VerifyEmailPage() {
  const queryClient = useQueryClient();
  const state = useLinkAction(async (token) => {
    await verifyEmail(token);
    // If the dashboard is open in this browser, its "verify your email"
    // banner reads the settings query -- refresh it so the banner goes.
    queryClient.invalidateQueries({ queryKey: ["settings"] });
  });
  const signedIn = !!getToken();
  const next = signedIn ? { to: "/app", label: "Go to my dashboard" } : { to: "/login", label: "Sign in" };

  if (state.phase === "working") {
    return (
      <AuthCard title="Verifying your email">
        <p style={authNoteStyle}>One moment...</p>
      </AuthCard>
    );
  }

  if (state.phase === "done") {
    return (
      <AuthCard title="Email verified">
        <p style={authNoteStyle}>
          Thanks, your email is confirmed. Leaderboards, friends and the public profile are now
          unlocked.
        </p>
        <Link to={next.to} style={authButtonStyle} data-click-sound>
          {next.label}
        </Link>
      </AuthCard>
    );
  }

  return (
    <AuthCard title="Verify your email">
      {state.phase === "failed" ? (
        <div style={authErrorStyle}>{state.message}</div>
      ) : (
        <p style={authNoteStyle}>This page needs the link from the verification email.</p>
      )}
      <p style={{ ...authNoteStyle, fontSize: 13, color: "var(--text-muted)" }}>
        {signedIn
          ? "If your email is already verified there is nothing more to do. If not, open your dashboard and press Resend in the banner at the top."
          : "If your email is already verified there is nothing more to do. If not, sign in and press Resend in the banner at the top of your dashboard."}
      </p>
      <Link to={next.to} style={authButtonStyle} data-click-sound>
        {next.label}
      </Link>
    </AuthCard>
  );
}

import { useState } from "react";
import { Link, useLocation } from "react-router-dom";
import { ApiError, clearSession, errorMessage, resetPassword } from "../api";
import AuthCard from "./AuthCard";
import { authButtonStyle, authErrorStyle, authInputStyle, authLinkStyle, authNoteStyle } from "./authStyles";
import { tokenFromHash } from "./useLinkAction";

// /reset-password#token=... (2026-11), the page an emailed reset link
// opens. Sets a new password using the single-use token in the link.
//
// What can go wrong, and what is shown:
//  - opened without a token (typed the address by hand): explained, with
//    a way to request a link
//  - link expired, already used, or replaced by a newer one: the
//    backend's message plus a button to request a new link
//  - passwords do not match / too short / too long: fixed on this page,
//    the link is not used up by a refused password
//  - too many attempts or no connection: the message, and the form stays
export default function ResetPasswordPage() {
  const location = useLocation();
  const token = tokenFromHash(location.hash);

  const [password, setPassword] = useState("");
  const [confirm, setConfirm] = useState("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [linkDead, setLinkDead] = useState(false);
  const [done, setDone] = useState(false);

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError(null);
    if (password !== confirm) {
      setError("The two passwords do not match.");
      return;
    }
    setLoading(true);
    try {
      await resetPassword(token, password);
      // A reset signs every browser out, this one included, so drop any
      // session this browser still thinks it has.
      clearSession();
      setDone(true);
    } catch (err) {
      setError(errorMessage(err));
      if (err instanceof ApiError && err.code === "invalid_or_expired_token") setLinkDead(true);
    } finally {
      setLoading(false);
    }
  }

  if (done) {
    return (
      <AuthCard title="Password changed">
        <p style={authNoteStyle}>
          Your new password is set and every browser was signed out. The KeyCount app on your
          computers keeps syncing as before.
        </p>
        <Link to="/login" style={authButtonStyle} data-click-sound>
          Sign in
        </Link>
      </AuthCard>
    );
  }

  if (!token || linkDead) {
    return (
      <AuthCard title="Reset password">
        <p style={authNoteStyle}>
          {token
            ? error
            : "This page needs the link from a password reset email. Request one below and open the link it contains."}
        </p>
        <Link to="/forgot-password" style={authButtonStyle} data-click-sound>
          Request a new link
        </Link>
        <Link to="/login" style={authLinkStyle} data-click-sound>
          Back to sign in
        </Link>
      </AuthCard>
    );
  }

  return (
    <AuthCard title="Choose a new password">
      <form onSubmit={handleSubmit} style={{ display: "flex", flexDirection: "column", gap: 14 }}>
        <input
          type="password"
          placeholder="New password"
          value={password}
          onChange={(e) => setPassword(e.target.value)}
          required
          minLength={8}
          maxLength={72}
          autoFocus
          autoComplete="new-password"
          style={authInputStyle}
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
          style={authInputStyle}
        />
        <div style={{ fontSize: 12, color: "var(--text-muted)" }}>8 to 72 characters.</div>
        {error && <div style={authErrorStyle}>{error}</div>}
        <button type="submit" disabled={loading} style={{ ...authButtonStyle, opacity: loading ? 0.7 : 1 }}>
          {loading ? "Saving..." : "Set new password"}
        </button>
      </form>
      <Link to="/login" style={authLinkStyle} data-click-sound>
        Back to sign in
      </Link>
    </AuthCard>
  );
}

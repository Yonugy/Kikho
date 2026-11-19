import { useState } from "react";
import { Link } from "react-router-dom";
import { forgotPassword, errorMessage } from "../api";
import AuthCard from "./AuthCard";
import { authButtonStyle, authErrorStyle, authInputStyle, authLinkStyle, authNoteStyle } from "./authStyles";

// /forgot-password (2026-11). Asks for an email and always ends on the
// same "check your inbox" message, because the backend answers the same
// way whether or not that email has an account. The only errors shown
// are a badly formed address, too many requests, or no connection.
export default function ForgotPasswordPage() {
  const [email, setEmail] = useState("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [sentTo, setSentTo] = useState<string | null>(null);

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError(null);
    setLoading(true);
    try {
      await forgotPassword(email);
      setSentTo(email.trim());
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setLoading(false);
    }
  }

  if (sentTo) {
    return (
      <AuthCard title="Check your email">
        <p style={authNoteStyle}>
          If <strong>{sentTo}</strong> has a KeyCount account, a link to choose a new password is on
          its way. It works once and expires in 1 hour.
        </p>
        <p style={{ ...authNoteStyle, fontSize: 13, color: "var(--text-muted)" }}>
          Nothing after a few minutes? Check your spam folder, and that this is the address you
          signed up with.
        </p>
        <Link to="/login" style={authButtonStyle} data-click-sound>
          Back to sign in
        </Link>
      </AuthCard>
    );
  }

  return (
    <AuthCard title="Forgot password">
      <p style={authNoteStyle}>Enter your account's email and we'll send a link to choose a new password.</p>
      <form onSubmit={handleSubmit} style={{ display: "flex", flexDirection: "column", gap: 14 }}>
        <input
          type="email"
          placeholder="Email"
          value={email}
          onChange={(e) => setEmail(e.target.value)}
          required
          autoFocus
          autoComplete="email"
          style={authInputStyle}
        />
        {error && <div style={authErrorStyle}>{error}</div>}
        <button type="submit" disabled={loading} style={{ ...authButtonStyle, opacity: loading ? 0.7 : 1 }}>
          {loading ? "Sending..." : "Send reset link"}
        </button>
      </form>
      <Link to="/login" style={authLinkStyle} data-click-sound>
        Back to sign in
      </Link>
    </AuthCard>
  );
}

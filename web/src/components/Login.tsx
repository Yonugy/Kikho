import { useState } from "react";
import { Link } from "react-router-dom";
import { login, signup, ApiError } from "../api";
import KikhoLogo from "./KikhoLogo";

// Turns a failed sign in / sign up into one plain sentence (2026-11).
// The backend sends a `code` with each error; a few of its sentences are
// terse because the desktop agent shows them too, so they are reworded
// here. Anything else (form problems, "too many attempts, try again in N
// minutes") is already written for people and shown as it is.
function authErrorText(err: unknown): string {
  if (!(err instanceof ApiError)) {
    return "Could not reach the server. It may be waking up, so wait a moment and try again.";
  }
  if (err.code === "invalid_credentials") return "Wrong email or password.";
  if (err.code === "conflict") return "That email or username is already in use.";
  return err.message;
}

interface LoginProps {
  onAuthed: (token: string, refreshToken: string, username: string) => void;
}

export default function Login({ onAuthed }: LoginProps) {
  const [mode, setMode] = useState<"login" | "signup">("login");
  const [email, setEmail] = useState("");
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  // Terms of Use and Privacy Policy (2026-11): signup only, required.
  const [acceptTerms, setAcceptTerms] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  // Sign up stays disabled until the terms box is ticked. Sign in never
  // asks for it.
  const submitBlocked = loading || (mode === "signup" && !acceptTerms);

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError(null);
    setLoading(true);
    try {
      const resp =
        mode === "login"
          ? await login(email, password)
          : await signup(email, username, password, acceptTerms);
      onAuthed(resp.token, resp.refresh_token, resp.username);
    } catch (err) {
      setError(authErrorText(err));
    } finally {
      setLoading(false);
    }
  }

  return (
    <div
      style={{
        minHeight: "100vh",
        display: "flex",
        alignItems: "center",
        justifyContent: "center",
      }}
    >
      <form
        onSubmit={handleSubmit}
        style={{
          background: "var(--surface-1)",
          border: "1px solid var(--border)",
          borderRadius: 12,
          padding: 32,
          width: 320,
          display: "flex",
          flexDirection: "column",
          gap: 14,
        }}
      >
        <h1 style={{ fontSize: 22, margin: 0, color: "var(--text-primary)" }}>
          <KikhoLogo height={34} />
        </h1>
        <p style={{ margin: 0, color: "var(--text-secondary)", fontSize: 14 }}>
          {mode === "login" ? "Sign in to your dashboard" : "Create an account"}
        </p>

        <input
          type="email"
          placeholder="Email"
          value={email}
          onChange={(e) => setEmail(e.target.value)}
          required
          style={inputStyle}
        />

        {mode === "signup" && (
          <input
            type="text"
            placeholder="Username"
            value={username}
            onChange={(e) => setUsername(e.target.value)}
            required
            minLength={3}
            maxLength={30}
            pattern="[A-Za-z0-9._\-]+"
            title="3 to 30 characters: letters, numbers, dot, underscore or hyphen"
            style={inputStyle}
          />
        )}

        <input
          type="password"
          placeholder="Password"
          value={password}
          onChange={(e) => setPassword(e.target.value)}
          required
          minLength={8}
          maxLength={72}
          style={inputStyle}
        />

        {mode === "signup" && (
          <div style={{ fontSize: 12, color: "var(--text-muted)", lineHeight: 1.5 }}>
            Password: 8 to 72 characters. We'll email you a link to verify your address.
          </div>
        )}

        {mode === "signup" && (
          <label style={{ display: "flex", gap: 8, alignItems: "flex-start", fontSize: 13, color: "var(--text-secondary)", lineHeight: 1.45 }}>
            <input
              type="checkbox"
              checked={acceptTerms}
              onChange={(e) => setAcceptTerms(e.target.checked)}
              required
              style={{ marginTop: 2, accentColor: "var(--accent)" }}
            />
            <span>
              I agree to the{" "}
              <Link to="/terms" target="_blank" rel="noopener noreferrer" data-click-sound style={{ color: "var(--accent)" }}>
                Terms of Use
              </Link>{" "}
              and{" "}
              <Link to="/privacy" target="_blank" rel="noopener noreferrer" data-click-sound style={{ color: "var(--accent)" }}>
                Privacy Policy
              </Link>
            </span>
          </label>
        )}

        {error && (
          <div style={{ color: "#e34948", fontSize: 13 }}>{error}</div>
        )}

        <button
          type="submit"
          disabled={submitBlocked}
          style={{ ...buttonStyle, opacity: submitBlocked ? 0.5 : 1, cursor: submitBlocked ? "not-allowed" : "pointer" }}
        >
          {loading ? "..." : mode === "login" ? "Sign in" : "Sign up"}
        </button>

        <button
          type="button"
          onClick={() => {
            setMode(mode === "login" ? "signup" : "login");
            setError(null);
          }}
          style={{
            background: "none",
            border: "none",
            color: "var(--text-muted)",
            fontSize: 13,
            cursor: "pointer",
            padding: 0,
          }}
        >
          {mode === "login"
            ? "Need an account? Sign up"
            : "Already have an account? Sign in"}
        </button>

        {mode === "login" && (
          <Link
            to="/forgot-password"
            data-click-sound
            style={{ color: "var(--text-muted)", fontSize: 13, textDecoration: "none", textAlign: "center" }}
          >
            Forgot password?
          </Link>
        )}
      </form>
    </div>
  );
}

const inputStyle: React.CSSProperties = {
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
  padding: "10px 12px",
  color: "var(--accent-ink)",
  fontSize: 14,
  fontWeight: 600,
  cursor: "pointer",
};

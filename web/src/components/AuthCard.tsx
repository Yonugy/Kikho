import type { ReactNode } from "react";
import { Link } from "react-router-dom";
import KikhoLogo from "./KikhoLogo";

// Shared shell for the small account pages added 2026-11 (forgot
// password, reset password, verify email, confirm email change): the same
// centered card Login.tsx uses, so they read as part of the same flow.
// Login.tsx keeps its own copy of these styles and is not built on this.
// The shared style objects live in authStyles.ts.

interface AuthCardProps {
  title: string;
  children: ReactNode;
}

export default function AuthCard({ title, children }: AuthCardProps) {
  return (
    <div
      style={{
        minHeight: "100vh",
        display: "flex",
        alignItems: "center",
        justifyContent: "center",
        padding: 16,
        boxSizing: "border-box",
      }}
    >
      <div
        style={{
          background: "var(--surface-1)",
          border: "1px solid var(--border)",
          borderRadius: 12,
          padding: 32,
          width: 320,
          maxWidth: "100%",
          boxSizing: "border-box",
          display: "flex",
          flexDirection: "column",
          gap: 14,
        }}
      >
        <Link to="/" style={{ color: "var(--text-muted)", fontSize: 13, textDecoration: "none", width: "fit-content" }} data-click-sound>
          <KikhoLogo height={22} />
        </Link>
        <h1 style={{ fontSize: 22, margin: 0, color: "var(--text-primary)" }}>{title}</h1>
        {children}
      </div>
    </div>
  );
}

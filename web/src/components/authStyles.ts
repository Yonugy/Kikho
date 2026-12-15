// Style objects shared by the small account pages (see AuthCard.tsx).
// In their own file, not AuthCard.tsx, because a file that exports a
// component should export nothing else (fast refresh).

export const authInputStyle: React.CSSProperties = {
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

export const authButtonStyle: React.CSSProperties = {
  background: "var(--accent)",
  border: "none",
  borderRadius: 6,
  padding: "10px 12px",
  color: "var(--accent-ink)",
  fontSize: 14,
  fontWeight: 600,
  cursor: "pointer",
  textAlign: "center",
  textDecoration: "none",
  display: "block",
};

export const authErrorStyle: React.CSSProperties = { color: "#e34948", fontSize: 13, lineHeight: 1.5 };
export const authNoteStyle: React.CSSProperties = { color: "var(--text-secondary)", fontSize: 14, lineHeight: 1.5, margin: 0 };
export const authLinkStyle: React.CSSProperties = { color: "var(--text-muted)", fontSize: 13, textDecoration: "none" };

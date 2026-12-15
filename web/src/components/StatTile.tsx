interface StatTileProps {
  label: string;
  value: string;
  accent?: boolean;
}

// The site's pixel font (2026-12) draws short figures small but long ones
// wide, so the size follows the length: big for "0" or "3,046", smaller
// for "1,234,567" so it still fits a narrow tile. Was a flat 32.
function valueFontSize(value: string): number {
  if (value.length <= 7) return 36;
  if (value.length <= 9) return 28;
  return 24;
}

// Stat tile contract (dataviz skill): label (sentence case, no trailing
// colon), value in proportional figures (not tabular -- this is a hero-ish
// figure, not a table column).
export default function StatTile({ label, value, accent }: StatTileProps) {
  return (
    <div
      style={{
        background: "var(--surface-1)",
        border: "1px solid var(--border)",
        borderRadius: 10,
        padding: "18px 20px",
        minWidth: 140,
        flex: "1 1 140px",
      }}
    >
      <div style={{ color: "var(--text-muted)", fontSize: 13, marginBottom: 6 }}>
        {label}
      </div>
      <div
        style={{
          fontSize: valueFontSize(value),
          fontWeight: 600,
          color: accent ? "var(--accent)" : "var(--text-primary)",
          lineHeight: 1.1,
        }}
      >
        {value}
      </div>
    </div>
  );
}

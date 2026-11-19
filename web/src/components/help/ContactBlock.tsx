import { SUPPORT_EMAIL } from "../../content/siteConfig";

// "Still stuck?" box at the bottom of every Help page. The address comes
// from content/siteConfig.ts.
export default function ContactBlock() {
  return (
    <section
      aria-labelledby="help-contact-title"
      style={{
        background: "var(--surface-1)",
        border: "1px solid var(--border)",
        borderRadius: 10,
        padding: "18px 20px",
        display: "flex",
        flexDirection: "column",
        gap: 6,
      }}
    >
      <h2 id="help-contact-title" style={{ fontSize: 16, margin: 0, color: "var(--text-primary)" }}>
        Still stuck? Contact me
      </h2>
      <p style={{ margin: 0, fontSize: 14, lineHeight: 1.6, color: "var(--text-secondary)" }}>
        Email{" "}
        <a href={`mailto:${SUPPORT_EMAIL}`} data-click-sound style={{ color: "var(--accent)" }}>
          {SUPPORT_EMAIL}
        </a>
        . Say which system you use (Windows or macOS), what you tried, and what the KeyCount window shows.
        Never send your password.
      </p>
    </section>
  );
}

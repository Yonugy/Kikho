import { Link } from "react-router-dom";
import PublicNav from "../PublicNav";
import PublicFooter from "../PublicFooter";
import HelpBlocks from "../help/HelpBlocks";
import { LEGAL_LAST_UPDATED } from "../../content/legal/meta";
import { privacyPolicy } from "../../content/legal/privacy";
import { termsOfUse } from "../../content/legal/terms";
import type { LegalDoc } from "../../content/legal/types";

// /privacy and /terms (2026-11). Same layout as a help article. The text
// lives in content/legal/, the date in content/legal/meta.ts, and the
// product name and contact address in content/siteConfig.ts.

export function PrivacyPage() {
  return <LegalPage doc={privacyPolicy} other={{ to: "/terms", label: "Terms of Use" }} />;
}

export function TermsPage() {
  return <LegalPage doc={termsOfUse} other={{ to: "/privacy", label: "Privacy Policy" }} />;
}

function LegalPage({ doc, other }: { doc: LegalDoc; other: { to: string; label: string } }) {
  return (
    <div style={{ minHeight: "100vh", display: "flex", flexDirection: "column" }}>
      <PublicNav />

      <main
        style={{
          maxWidth: 760,
          width: "100%",
          boxSizing: "border-box",
          alignSelf: "center",
          padding: "24px 32px 64px",
        }}
      >
        <article>
          <h1 style={{ fontSize: 28, margin: "0 0 8px", color: "var(--text-primary)", lineHeight: 1.25 }}>
            {doc.title}
          </h1>
          <p style={{ fontSize: 14, margin: "0 0 22px", color: "var(--text-muted)" }}>
            Last updated: {LEGAL_LAST_UPDATED}
          </p>
          <HelpBlocks blocks={doc.blocks} />
        </article>

        <p style={{ marginTop: 36, fontSize: 15, color: "var(--text-secondary)" }}>
          See also the{" "}
          <Link to={other.to} data-click-sound style={{ color: "var(--accent)" }}>
            {other.label}
          </Link>
          .
        </p>
      </main>

      <PublicFooter />
    </div>
  );
}

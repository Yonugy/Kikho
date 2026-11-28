import { Link, useParams } from "react-router-dom";
import PublicNav from "../PublicNav";
import PublicFooter from "../PublicFooter";
import ContactBlock from "./ContactBlock";
import HelpBlocks from "./HelpBlocks";
import { categoryTitle, getArticle } from "../../content/help";

// /help/:slug (2026-11). One article, a way back to the Help Center,
// related articles, and the contact box.
export default function HelpArticlePage() {
  const { slug = "" } = useParams<{ slug: string }>();
  const article = getArticle(slug);
  const related = (article?.related ?? []).map(getArticle).filter((a) => a !== undefined);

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
        <div style={{ fontSize: 13, color: "var(--text-muted)", marginBottom: 14 }}>
          <Link to="/help" data-click-sound style={{ color: "var(--text-muted)", textDecoration: "none" }}>
            &larr; Help Center
          </Link>
          {article && (
            <>
              {" / "}
              {/* The category is a link too: it opens the Help Center at
                  that category's section (cat-<id> on HelpCenterPage). */}
              <Link
                to={`/help#cat-${article.category}`}
                data-click-sound
                style={{ color: "var(--text-muted)", textDecoration: "none" }}
              >
                {categoryTitle(article.category)}
              </Link>
            </>
          )}
        </div>

        {!article ? (
          <>
            <h1 style={{ fontSize: 26, margin: "0 0 10px", color: "var(--text-primary)" }}>Article not found</h1>
            <p style={{ fontSize: 15, color: "var(--text-secondary)", lineHeight: 1.6, margin: "0 0 32px" }}>
              This help article does not exist or has moved.{" "}
              <Link to="/help" data-click-sound style={{ color: "var(--accent)" }}>
                Search the Help Center
              </Link>{" "}
              instead.
            </p>
          </>
        ) : (
          <article>
            <h1 style={{ fontSize: 28, margin: "0 0 8px", color: "var(--text-primary)", lineHeight: 1.25 }}>
              {article.title}
            </h1>
            <p style={{ fontSize: 15, margin: "0 0 22px", color: "var(--text-muted)", lineHeight: 1.55 }}>
              {article.summary}
            </p>
            <HelpBlocks blocks={article.blocks} />
          </article>
        )}

        {related.length > 0 && (
          <section aria-labelledby="related-title" style={{ marginTop: 36 }}>
            <h2
              id="related-title"
              style={{
                fontSize: 13,
                textTransform: "uppercase",
                letterSpacing: 0.6,
                color: "var(--text-muted)",
                fontWeight: 600,
                margin: "0 0 10px",
              }}
            >
              Related
            </h2>
            <ul style={{ listStyle: "none", margin: 0, padding: 0, display: "flex", flexDirection: "column", gap: 8 }}>
              {related.map((r) => (
                <li key={r.slug}>
                  <Link to={`/help/${r.slug}`} data-click-sound style={{ color: "var(--accent)", fontSize: 15 }}>
                    {r.title}
                  </Link>
                </li>
              ))}
            </ul>
          </section>
        )}

        <div style={{ marginTop: 36 }}>
          <ContactBlock />
        </div>
      </main>

      <PublicFooter />
    </div>
  );
}

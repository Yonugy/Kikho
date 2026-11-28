import { useState } from "react";
import { Link } from "react-router-dom";
import PublicNav from "../PublicNav";
import PublicFooter from "../PublicFooter";
import ContactBlock from "./ContactBlock";
import { HELP_CATEGORIES } from "../../content/siteConfig";
import { articlesInCategory, categoryTitle, searchArticles } from "../../content/help";
import type { HelpArticle } from "../../content/help/types";

// /help (2026-11). Every article grouped by category, plus a search box
// that filters as you type. Articles live in content/help/articles.
export default function HelpCenterPage() {
  const [query, setQuery] = useState("");
  const searching = query.trim() !== "";
  const results = searching ? searchArticles(query) : [];

  return (
    <div style={{ minHeight: "100vh", display: "flex", flexDirection: "column" }}>
      <PublicNav />

      <main style={mainStyle}>
        <h1 style={{ fontSize: 30, margin: "0 0 8px", color: "var(--text-primary)" }}>Help Center</h1>
        <p style={{ fontSize: 15, margin: "0 0 24px", color: "var(--text-secondary)", lineHeight: 1.55 }}>
          Installing, getting Kikho counting, your data and your account.
        </p>

        <label htmlFor="help-search" style={visuallyHidden}>
          Search help articles
        </label>
        <input
          id="help-search"
          type="search"
          placeholder="Search, for example: tray icon, verify email, uninstall"
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          autoComplete="off"
          style={{
            width: "100%",
            boxSizing: "border-box",
            background: "var(--surface-1)",
            border: "1px solid var(--border)",
            borderRadius: 8,
            padding: "12px 14px",
            color: "var(--text-primary)",
            fontSize: 15,
            outline: "none",
            marginBottom: 28,
          }}
        />

        {searching ? (
          <section aria-live="polite">
            <h2 style={sectionTitleStyle}>
              {results.length === 0
                ? "No articles match"
                : `${results.length} article${results.length === 1 ? "" : "s"} found`}
            </h2>
            {results.length === 0 ? (
              <p style={{ fontSize: 14, color: "var(--text-muted)", margin: "0 0 32px", lineHeight: 1.6 }}>
                Try fewer or different words, or browse the categories by clearing the search.
              </p>
            ) : (
              <ArticleList articles={results} showCategory />
            )}
          </section>
        ) : (
          HELP_CATEGORIES.map((c) => {
            const list = articlesInCategory(c.id);
            if (list.length === 0) return null;
            return (
              <section key={c.id} aria-labelledby={`cat-${c.id}`}>
                <h2 id={`cat-${c.id}`} style={sectionTitleStyle}>
                  {c.title}
                </h2>
                <ArticleList articles={list} />
              </section>
            );
          })
        )}

        <ContactBlock />
      </main>

      <PublicFooter />
    </div>
  );
}

function ArticleList({ articles, showCategory }: { articles: HelpArticle[]; showCategory?: boolean }) {
  return (
    <ul
      style={{
        listStyle: "none",
        margin: "0 0 32px",
        padding: 0,
        background: "var(--surface-1)",
        border: "1px solid var(--border)",
        borderRadius: 10,
        overflow: "hidden",
      }}
    >
      {articles.map((a, i) => (
        <li key={a.slug} style={{ borderTop: i === 0 ? "none" : "1px solid var(--gridline)" }}>
          <Link
            to={`/help/${a.slug}`}
            data-click-sound
            style={{ display: "block", padding: "14px 18px", textDecoration: "none" }}
          >
            <div style={{ fontSize: 15, color: "var(--text-primary)", fontWeight: 600 }}>{a.title}</div>
            <div style={{ fontSize: 13, color: "var(--text-muted)", marginTop: 3, lineHeight: 1.5 }}>
              {showCategory ? `${categoryTitle(a.category)}: ` : ""}
              {a.summary}
            </div>
          </Link>
        </li>
      ))}
    </ul>
  );
}

const mainStyle: React.CSSProperties = {
  maxWidth: 824,
  width: "100%",
  boxSizing: "border-box",
  alignSelf: "center",
  padding: "24px 32px 64px",
};

const sectionTitleStyle: React.CSSProperties = {
  fontSize: 13,
  textTransform: "uppercase",
  letterSpacing: 0.6,
  color: "var(--text-muted)",
  fontWeight: 600,
  margin: "0 0 10px",
  // Room above the heading when a link jumps straight to it (/help#cat-...).
  scrollMarginTop: 24,
};

const visuallyHidden: React.CSSProperties = {
  position: "absolute",
  width: 1,
  height: 1,
  overflow: "hidden",
  clip: "rect(0 0 0 0)",
  whiteSpace: "nowrap",
};

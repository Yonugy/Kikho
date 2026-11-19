import { HELP_CATEGORIES } from "../siteConfig";
import type { Block, HelpArticle } from "./types";

// Every article lives in its own file in ./articles. To add one, copy an
// existing file, change the slug, title, category and text, and save. It
// shows up in the Help Center and search with no other changes.
//
// Vite collects the files at build time (import.meta.glob).
const modules = import.meta.glob<{ default: HelpArticle }>("./articles/*.ts", { eager: true });

export const ARTICLES: HelpArticle[] = Object.values(modules)
  .map((m) => m.default)
  .sort((a, b) => (a.order ?? 100) - (b.order ?? 100) || a.title.localeCompare(b.title));

const BY_SLUG = new Map(ARTICLES.map((a) => [a.slug, a]));

export function getArticle(slug: string): HelpArticle | undefined {
  return BY_SLUG.get(slug);
}

export function articlesInCategory(categoryId: string): HelpArticle[] {
  return ARTICLES.filter((a) => a.category === categoryId);
}

export function categoryTitle(categoryId: string): string {
  return HELP_CATEGORIES.find((c) => c.id === categoryId)?.title ?? categoryId;
}

// Plain text of an article's blocks, with the inline formatting marks
// removed, used for search.
function blockText(b: Block): string {
  return "items" in b ? b.items.join(" ") : b.text;
}

function plain(s: string): string {
  return s.replace(/\[([^\]]+)\]\([^)]+\)/g, "$1").replace(/[*`]/g, "");
}

const SEARCH_TEXT = new Map(
  ARTICLES.map((a) => [
    a.slug,
    plain([a.title, a.summary, ...(a.keywords ?? []), ...a.blocks.map(blockText)].join(" ")).toLowerCase(),
  ]),
);

// Every word typed must appear somewhere in the article. Title matches
// are listed first.
export function searchArticles(query: string): HelpArticle[] {
  const words = query.toLowerCase().split(/\s+/).filter(Boolean);
  if (words.length === 0) return [];
  const hits = ARTICLES.filter((a) => words.every((w) => SEARCH_TEXT.get(a.slug)!.includes(w)));
  const inTitle = (a: HelpArticle) => words.some((w) => a.title.toLowerCase().includes(w));
  return [...hits.filter(inTitle), ...hits.filter((a) => !inTitle(a))];
}

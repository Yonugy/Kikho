import type { HelpCategoryId } from "../siteConfig";

// The building blocks an article is written in. Kept small on purpose so
// adding an article never needs new code. Text in any block may use three
// bits of inline formatting:
//   **bold**
//   `code`          (file paths, commands, button text you type)
//   [label](/path)  a link. Paths starting with "/" stay inside the site,
//                   anything else opens in a new tab.
export type Block =
  | { type: "p"; text: string }
  | { type: "h"; text: string } // a sub-heading inside the article
  | { type: "steps"; items: string[] } // numbered steps
  | { type: "list"; items: string[] } // bullet points
  | { type: "note"; text: string } // highlighted tip
  | { type: "warn"; text: string } // highlighted warning
  | { type: "code"; text: string }; // a command to copy, shown on its own

export interface HelpArticle {
  slug: string; // the URL: /help/<slug>. Lowercase letters, digits and hyphens.
  title: string;
  category: HelpCategoryId;
  summary: string; // one line, shown in lists and search results
  keywords?: string[]; // extra words people might search for
  order?: number; // position inside its category, lowest first
  related?: string[]; // slugs of other articles to suggest at the end
  blocks: Block[];
}

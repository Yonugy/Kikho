import type { HelpArticle } from "../types";

export default {
  slug: "faq-offline",
  title: "Does KeyCount work without internet?",
  category: "faq",
  order: 1,
  summary: "Yes. It keeps counting and uploads everything once you are back online.",
  keywords: ["offline", "internet", "no connection", "wifi", "airplane"],
  related: ["stats-not-on-dashboard"],
  blocks: [
    { type: "p", text: "Yes. Counting happens on your computer and does not need a connection. If an upload fails, KeyCount keeps the counts and tries again every minute, so nothing is lost. The dashboard catches up once you are back online." },
  ],
} satisfies HelpArticle;

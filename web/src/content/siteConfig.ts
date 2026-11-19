// Settings for the Help Center and download page (2026-11).

// PLACEHOLDER. chamoisly.com is not owned yet, so mail sent here may reach
// nobody (or whoever owns the domain) until the domain is bought and a
// mailbox is set up. Change this one line to a real address before
// relying on it. Every "Contact me" link on the site reads it from here.
export const SUPPORT_EMAIL = "support@chamoisly.com";

// Help Center categories, in the order they are shown. An article's
// `category` must be one of these ids.
export const HELP_CATEGORIES = [
  { id: "getting-started", title: "Getting started" },
  { id: "troubleshooting", title: "Troubleshooting" },
  { id: "privacy", title: "Privacy and data" },
  { id: "account", title: "Account" },
  { id: "faq", title: "FAQ" },
] as const;

export type HelpCategoryId = (typeof HELP_CATEGORIES)[number]["id"];

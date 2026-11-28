// Settings for the Help Center and download page (2026-11).

// The support address. Every "Contact me" link on the site (Help Center,
// help articles, download page) reads it from here.
export const SUPPORT_EMAIL = "chamoisly@gmail.com";

// Product name and legal details (2026-11), used by the Privacy Policy and
// Terms of Use pages (content/legal/) so they never spell these out
// themselves. A later rename or a new contact address changes only this
// file.
export const PRODUCT_NAME = "Kikho";

// Shown on the Privacy and Terms pages:
//   LEGAL_CONTACT_EMAIL  the address people write to about their data
//   GOVERNING_COUNTRY    the country whose laws the Terms follow
export const LEGAL_CONTACT_EMAIL = "chamoisly@gmail.com";
export const GOVERNING_COUNTRY = "Malaysia";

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

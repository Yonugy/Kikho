import type { HelpArticle } from "../types";

export default {
  slug: "faq-multiple-computers",
  title: "Can I use KeyCount on more than one computer?",
  category: "faq",
  order: 2,
  summary: "Yes. Sign in on each one and the dashboard adds them together.",
  keywords: ["multiple", "two computers", "laptop", "desktop", "devices", "work", "home"],
  related: ["keys-tab-access-code", "delete-my-data"],
  blocks: [
    { type: "p", text: "Yes. Install KeyCount on each computer and sign in with the same account. The dashboard, leaderboards and your profile add all your computers together. The website lists them under **Settings > Devices**." },
    { type: "p", text: "The Keys tab is the exception. It only shows the computer you are viewing the website on, because per-key counts never leave each computer." },
  ],
} satisfies HelpArticle;

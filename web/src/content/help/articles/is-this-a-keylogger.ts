import type { HelpArticle } from "../types";

export default {
  slug: "is-this-a-keylogger",
  title: "Is this a keylogger?",
  category: "privacy",
  order: 1,
  summary: "No. Kikho counts key presses and never records what you type. Here is exactly what it keeps.",
  keywords: ["keylogger", "privacy", "spy", "safe", "what is collected", "data", "passwords", "typing", "sync", "upload"],
  related: ["delete-my-data", "keys-tab-access-code", "faq-what-typed"],
  blocks: [
    { type: "p", text: "No. A keylogger records what you type. Kikho counts how many keys you press, and which keys, but never the text they make, and never the order you press them in." },
    { type: "h", text: "What Kikho keeps on your computer" },
    {
      type: "list",
      items: [
        "For each minute and each app: how many keys you pressed, how many of those were backspace, how many mouse clicks, and how far the mouse moved in pixels.",
        "For each day and each app: how many times each key was pressed, by key name, such as `a`, `space` or `enter`. Only a total, never when or in what order.",
        "When you started and stopped being active.",
        "The short name of the app in front, such as `Code` or `chrome`. Never window titles, so not page names, file names or chat names.",
      ],
    },
    { type: "h", text: "What is never collected" },
    {
      type: "list",
      items: [
        "The text you type, including passwords and messages.",
        "The order or timing of individual key presses.",
        "Window titles, website addresses, the clipboard, or anything on your screen.",
      ],
    },
    { type: "h", text: "What is uploaded to your account" },
    { type: "p", text: "Only the per-minute numbers from the first bullet above, with the app's short name and the date. That is what the dashboard, leaderboards and your profile are made from." },
    { type: "h", text: "What never leaves your computer" },
    { type: "p", text: "The per-key counts and the activity times. The website's Keys tab reads the per-key counts straight from the app on the same computer. See [The Keys tab and its access code](/help/keys-tab-access-code)." },
    { type: "h", text: "How it listens" },
    { type: "p", text: "On macOS Kikho uses a listen-only connection, which can see that a key went down but cannot change or block it. macOS makes you allow this under Input Monitoring. On Windows it uses the standard keyboard and mouse notifications and passes every press straight on." },
    { type: "p", text: "The [Privacy Policy](/privacy) lists everything that is stored about your account and who can see it." },
  ],
} satisfies HelpArticle;

import type { HelpArticle } from "../types";

export default {
  slug: "faq-what-typed",
  title: "Can anyone see what I type?",
  category: "faq",
  order: 4,
  summary: "No. What you type is never recorded, on your computer or anywhere else.",
  keywords: ["typed", "text", "password", "private", "see", "spy"],
  related: ["is-this-a-keylogger"],
  blocks: [
    { type: "p", text: "No. KeyCount only counts key presses. The text you type is never recorded, so it cannot be uploaded or seen by anyone, including the people who run KeyCount. See [Is this a keylogger?](/help/is-this-a-keylogger) for exactly what is kept." },
  ],
} satisfies HelpArticle;

import type { HelpArticle } from "../types";

export default {
  slug: "faq-requirements",
  title: "Which computers does KeyCount run on?",
  category: "faq",
  order: 3,
  summary: "Windows 10 and 11, and macOS on Apple silicon and Intel.",
  keywords: ["requirements", "system", "supported", "linux", "windows 10", "windows 11", "macos", "apple silicon", "intel", "m1"],
  related: ["install-windows", "install-mac"],
  blocks: [
    {
      type: "list",
      items: [
        "**Windows:** Windows 10 or 11.",
        "**macOS:** one download for Apple silicon and Intel Macs, macOS 10.13 or later.",
      ],
    },
    { type: "p", text: "There is no Linux download. Signing in and syncing need an internet connection, counting does not." },
  ],
} satisfies HelpArticle;

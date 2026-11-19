import type { HelpArticle } from "../types";

export default {
  slug: "two-agents",
  title: "Do not run the Python agent and the desktop app together",
  category: "troubleshooting",
  order: 5,
  summary: "Both use the same data file and the same local port, so running both doubles your counts.",
  keywords: ["python", "agent.py", "double", "twice", "port", "8787", "two", "duplicate", "dashboard link is off"],
  related: ["counts-not-increasing", "keys-tab-access-code"],
  blocks: [
    { type: "p", text: "Before the desktop app existed, KeyCount was a Python script, `agent.py`, run from a terminal. Both use the same data file on your computer and the same local port, 8787." },
    { type: "h", text: "What goes wrong if both run" },
    {
      type: "list",
      items: [
        "Every key press and click is counted twice.",
        "Only one of them can use port 8787. If the desktop app starts second it shows **The dashboard link is off**, and the website's Keys tab talks to whichever one got the port.",
      ],
    },
    { type: "h", text: "Fix" },
    {
      type: "steps",
      items: [
        "Find the terminal window where `agent.py` is running and press **Ctrl+C** to stop it.",
        "Quit the desktop app from its tray or menu bar icon and open it again.",
        "Keep using only the desktop app.",
      ],
    },
    { type: "p", text: "Nothing is lost. The desktop app reads the same data file, so your history, sign-in and dashboard access code carry over." },
  ],
} satisfies HelpArticle;

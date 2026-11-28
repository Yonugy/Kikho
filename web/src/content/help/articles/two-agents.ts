import type { HelpArticle } from "../types";

export default {
  slug: "two-agents",
  title: "Do not run the Python agent and the desktop app together",
  category: "troubleshooting",
  order: 5,
  summary: "Both count the same keys and use the same local port, so running both doubles your counts.",
  keywords: ["python", "agent.py", "double", "twice", "port", "8787", "two", "duplicate", "dashboard link is off"],
  related: ["counts-not-increasing", "keys-tab-access-code"],
  blocks: [
    { type: "p", text: "Before the desktop app existed, Kikho (then called KeyCount) was a Python script, `agent.py`, run from a terminal. Both use the same local port, 8787." },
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
    { type: "p", text: "Nothing is lost. The Python script keeps its data in the old KeyCount folder, and the first time the desktop app opens it copies that file, so your history, sign-in and dashboard access code carry over." },
  ],
} satisfies HelpArticle;

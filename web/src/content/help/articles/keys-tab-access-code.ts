import type { HelpArticle } from "../types";

export default {
  slug: "keys-tab-access-code",
  title: "The Keys tab and its access code",
  category: "troubleshooting",
  order: 6,
  summary: "Per-key counts stay on your computer. Connect the Keys tab with the code from the app.",
  keywords: ["keys", "keyboard", "heatmap", "access code", "per-key", "connect", "couldn't reach", "code doesn't match", "8787"],
  related: ["is-this-a-keylogger", "two-agents", "stats-not-on-dashboard"],
  blocks: [
    { type: "p", text: "Which keys you press, and how often, never leaves your computer. So the website's **Keys** tab does not ask the server. It asks the Kikho app running on the same computer, through a local address only that computer can reach." },
    { type: "h", text: "Connect it" },
    {
      type: "steps",
      items: [
        "Open the Kikho app and find the **Dashboard access code** box.",
        "Click **Copy**.",
        "On the website, open the **Keys** tab, paste the code, and click **Connect**.",
      ],
    },
    { type: "p", text: "Your browser remembers the code, so you only do this once per browser. Each computer has its own code." },
    { type: "h", text: "If it does not work" },
    {
      type: "list",
      items: [
        "**Couldn't reach the Kikho app on this device**: the app is not running on this computer, or you are viewing the website on a different computer. The Keys tab only shows the computer you are using right now.",
        "**That code doesn't match this device's Kikho app**: copy the code again from the app and paste it in, using **enter a new one**.",
        "The app shows **The dashboard link is off**: the old KeyCount app or the Python agent is using the local port. See [Do not run the Python agent and the desktop app together](/help/two-agents).",
      ],
    },
  ],
} satisfies HelpArticle;

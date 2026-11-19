import type { HelpArticle } from "../types";

export default {
  slug: "counts-not-increasing",
  title: "My counts are not going up",
  category: "troubleshooting",
  order: 2,
  summary: "Read the status line in the KeyCount window, then fix permissions or a second agent.",
  keywords: ["not counting", "zero", "keystrokes", "permission", "input monitoring", "status", "not working", "stuck"],
  related: ["install-mac", "two-agents", "stats-not-on-dashboard", "installer-flagged"],
  blocks: [
    { type: "p", text: "Open the KeyCount window and look at the line under the numbers in the **Today** box. It says what is wrong." },
    { type: "h", text: "What the status line means" },
    {
      type: "list",
      items: [
        "**Counting, you are active** or **Counting, idle**: KeyCount is counting. If the dashboard is behind, see [My stats are not showing on the dashboard](/help/stats-not-on-dashboard).",
        "**Starting input tracking**: wait a few seconds.",
        "**Not counting keys yet** (macOS): Input Monitoring is not allowed yet. Clicks still count. Follow the steps below.",
        "**Restart needed to count keys** (macOS): Input Monitoring was just allowed. Click **Restart KeyCount** in the yellow box.",
        "**Not counting**: KeyCount could not start listening. The box above the numbers explains why.",
      ],
    },
    { type: "h", text: "macOS: allow Input Monitoring" },
    {
      type: "steps",
      items: [
        "In the KeyCount window, click **Open Input Monitoring settings**.",
        "Switch **KeyCount** on.",
        "Click **Restart KeyCount** in the KeyCount window.",
      ],
    },
    { type: "p", text: "If KeyCount was already switched on, it may belong to an older version. Select KeyCount in that list, remove it with the minus (−) button, open KeyCount again and allow it again. This is needed once after each update." },
    { type: "h", text: "Windows: security software" },
    { type: "p", text: "If the box says **Windows blocked the input listener**, security software stopped KeyCount from listening. Allow KeyCount in that software, then quit KeyCount from its tray icon and open it again. See [Antivirus or SmartScreen flagged the installer](/help/installer-flagged)." },
    { type: "h", text: "Two agents running" },
    { type: "p", text: "If you used the older Python agent (`agent.py`) before, make sure it is not running at the same time. See [Do not run the Python agent and the desktop app together](/help/two-agents)." },
  ],
} satisfies HelpArticle;

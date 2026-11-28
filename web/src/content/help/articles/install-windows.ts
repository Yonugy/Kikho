import type { HelpArticle } from "../types";

export default {
  slug: "install-windows",
  title: "Install Kikho on Windows",
  category: "getting-started",
  order: 1,
  summary: "Download the installer, get past the SmartScreen warning, and open the app.",
  keywords: ["windows", "install", "setup", "exe", "smartscreen", "windows 10", "windows 11"],
  related: ["first-launch", "installer-flagged", "window-closed-still-running"],
  blocks: [
    { type: "p", text: "Kikho runs on Windows 10 and 11. The installer is a single `.exe` file and does not need administrator rights." },
    { type: "h", text: "Install" },
    {
      type: "steps",
      items: [
        "On the [Download page](/download), click **Download** under Windows. The file is named like `Kikho_v0.3.0.exe`.",
        "Open the file from your Downloads folder or your browser's download list.",
        "If a blue **Windows protected your PC** box appears, click **More info**, then **Run anyway**. The section below explains why it appears.",
        "Click through the installer. It installs Kikho for your user account only, into `%LOCALAPPDATA%\\Kikho`.",
        "On the last page you can tick **Create desktop shortcut**. Leave **Run Kikho** ticked and click **Finish**.",
      ],
    },
    { type: "p", text: "The Kikho window opens. Next, [sign in and check it is counting](/help/first-launch)." },
    { type: "h", text: "Why Windows shows a warning" },
    { type: "p", text: "The installer is not code-signed yet. Windows SmartScreen warns about any new download that is unsigned and not yet widely downloaded. It does not mean a problem was found in the file." },
    { type: "p", text: "Only click **Run anyway** for a file you downloaded from the Kikho Download page. To be sure the file is the real one, compare its checksum with the one shown under **Verify your download** on the [Download page](/download)." },
    { type: "h", text: "Good to know" },
    {
      type: "list",
      items: [
        "If Microsoft Edge WebView2 is missing, the installer downloads and installs it by itself, so the first install needs internet.",
        "If Kikho is already running when you install an update, the installer offers to close it for you.",
        "Kikho needs no special permission on Windows to count keys and clicks.",
      ],
    },
  ],
} satisfies HelpArticle;

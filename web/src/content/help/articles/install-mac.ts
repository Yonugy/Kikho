import type { HelpArticle } from "../types";

export default {
  slug: "install-mac",
  title: "Install Kikho on macOS",
  category: "getting-started",
  order: 2,
  summary: "Install from the disk image, open it past Gatekeeper, and allow Input Monitoring.",
  keywords: ["mac", "macos", "install", "dmg", "gatekeeper", "input monitoring", "open anyway", "permission", "sequoia"],
  related: ["first-launch", "counts-not-increasing", "window-closed-still-running"],
  blocks: [
    { type: "p", text: "One download works on both Apple silicon and Intel Macs." },
    { type: "h", text: "Install" },
    {
      type: "steps",
      items: [
        "On the [Download page](/download), click **Download** under macOS. The file is named like `Kikho_v0.3.0.dmg`.",
        "Open the `.dmg` file from your Downloads folder.",
        "In the window that opens, drag **Kikho** into the **Applications** folder.",
        "Eject the disk image (right-click it on the desktop or in the Finder sidebar and choose **Eject**).",
        "Open Kikho from your **Applications** folder, not from the disk image.",
      ],
    },
    { type: "h", text: "If macOS will not open it" },
    { type: "p", text: "Kikho is not signed with an Apple Developer ID yet, so the first time you open it macOS refuses and says it cannot check the app. This is Gatekeeper, and it does this for every unsigned app. It does not mean a problem was found." },
    { type: "p", text: "**macOS 15 Sequoia and later:**" },
    {
      type: "steps",
      items: [
        "Close the message macOS shows (do not move Kikho to the Trash).",
        "Open **System Settings**, then **Privacy & Security**.",
        "Scroll down to the **Security** section. Next to the message about Kikho, click **Open Anyway**.",
        "Confirm with your password or Touch ID, then choose **Open Anyway** once more.",
      ],
    },
    { type: "p", text: "**macOS 14 and earlier:** in Applications, Control-click (or right-click) Kikho, choose **Open**, then click **Open** in the box that appears." },
    { type: "p", text: "You only need to do this once per version." },
    { type: "h", text: "Allow Input Monitoring" },
    { type: "p", text: "macOS only lets an app see key presses if you switch it on under Input Monitoring. Without it Kikho still counts clicks, but not keys." },
    {
      type: "steps",
      items: [
        "When Kikho starts, macOS may ask about Input Monitoring. You can also click **Open Input Monitoring settings** in the Kikho window.",
        "In **System Settings > Privacy & Security > Input Monitoring**, switch **Kikho** on.",
        "Back in the Kikho window the status says **Restart needed to count keys**. Click **Restart Kikho**.",
        "The status changes to **Counting** once a key press comes through.",
      ],
    },
    { type: "warn", text: "After installing a new version, macOS may treat it as a different app and the old switch can look on without working. Select Kikho in the Input Monitoring list, remove it with the minus (−) button, then open Kikho and allow it again." },
    { type: "p", text: "Next, [sign in and check it is counting](/help/first-launch)." },
  ],
} satisfies HelpArticle;

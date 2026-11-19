import type { HelpArticle } from "../types";

export default {
  slug: "install-mac",
  title: "Install KeyCount on macOS",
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
        "On the [Download page](/download), click **Download** under macOS. The file is named like `KeyCount_v0.2.1.dmg`.",
        "Open the `.dmg` file from your Downloads folder.",
        "In the window that opens, drag **KeyCount** into the **Applications** folder.",
        "Eject the disk image (right-click it on the desktop or in the Finder sidebar and choose **Eject**).",
        "Open KeyCount from your **Applications** folder, not from the disk image.",
      ],
    },
    { type: "h", text: "If macOS will not open it" },
    { type: "p", text: "KeyCount is not signed with an Apple Developer ID yet, so the first time you open it macOS refuses and says it cannot check the app. This is Gatekeeper, and it does this for every unsigned app. It does not mean a problem was found." },
    { type: "p", text: "**macOS 15 Sequoia and later:**" },
    {
      type: "steps",
      items: [
        "Close the message macOS shows (do not move KeyCount to the Trash).",
        "Open **System Settings**, then **Privacy & Security**.",
        "Scroll down to the **Security** section. Next to the message about KeyCount, click **Open Anyway**.",
        "Confirm with your password or Touch ID, then choose **Open Anyway** once more.",
      ],
    },
    { type: "p", text: "**macOS 14 and earlier:** in Applications, Control-click (or right-click) KeyCount, choose **Open**, then click **Open** in the box that appears." },
    { type: "p", text: "You only need to do this once per version." },
    { type: "h", text: "Allow Input Monitoring" },
    { type: "p", text: "macOS only lets an app see key presses if you switch it on under Input Monitoring. Without it KeyCount still counts clicks, but not keys." },
    {
      type: "steps",
      items: [
        "When KeyCount starts, macOS may ask about Input Monitoring. You can also click **Open Input Monitoring settings** in the KeyCount window.",
        "In **System Settings > Privacy & Security > Input Monitoring**, switch **KeyCount** on.",
        "Back in the KeyCount window the status says **Restart needed to count keys**. Click **Restart KeyCount**.",
        "The status changes to **Counting** once a key press comes through.",
      ],
    },
    { type: "warn", text: "After installing a new version, macOS may treat it as a different app and the old switch can look on without working. Select KeyCount in the Input Monitoring list, remove it with the minus (−) button, then open KeyCount and allow it again." },
    { type: "p", text: "Next, [sign in and check it is counting](/help/first-launch)." },
  ],
} satisfies HelpArticle;

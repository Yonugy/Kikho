import type { HelpArticle } from "../types";

export default {
  slug: "installer-flagged",
  title: "Antivirus or SmartScreen flagged the installer",
  category: "troubleshooting",
  order: 3,
  summary: "Why unsigned installers get warnings, how to check the file is genuine, and how to proceed.",
  keywords: ["antivirus", "smartscreen", "defender", "virus", "blocked", "quarantine", "warning", "unsafe", "gatekeeper", "malware"],
  related: ["install-windows", "install-mac", "is-this-a-keylogger"],
  blocks: [
    { type: "h", text: "Why it happens" },
    {
      type: "list",
      items: [
        "The installers are not code-signed yet. Windows SmartScreen and macOS Gatekeeper warn about unsigned downloads from developers they do not recognise.",
        "KeyCount listens to key presses to count them. Some security software treats any app that does this with suspicion, because keyloggers do it too. KeyCount only counts presses and never records what you type. See [Is this a keylogger?](/help/is-this-a-keylogger)",
      ],
    },
    { type: "h", text: "Check the file first" },
    {
      type: "steps",
      items: [
        "Only use an installer you downloaded from the KeyCount [Download page](/download). Its buttons link to the project's releases on GitHub.",
        "Under **Verify your download** on that page, compare the file name and checksum with the file you have. If the checksum does not match, delete the file and download it again.",
      ],
    },
    { type: "h", text: "Windows SmartScreen" },
    { type: "p", text: "On the blue **Windows protected your PC** box, click **More info**, then **Run anyway**." },
    { type: "h", text: "Microsoft Defender or other antivirus" },
    {
      type: "steps",
      items: [
        "Microsoft Defender: open **Windows Security**, go to **Virus & threat protection**, then **Protection history**. Select the KeyCount entry and choose **Allow** or **Restore**.",
        "Other antivirus: look for its quarantine or blocked items list and restore or allow KeyCount. The steps differ for each product.",
        "Run the installer again, or quit and reopen KeyCount if it was the app that was stopped.",
      ],
    },
    { type: "h", text: "macOS Gatekeeper" },
    { type: "p", text: "See **If macOS will not open it** in [Install KeyCount on macOS](/help/install-mac)." },
  ],
} satisfies HelpArticle;

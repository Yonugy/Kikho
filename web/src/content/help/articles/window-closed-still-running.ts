import type { HelpArticle } from "../types";

export default {
  slug: "window-closed-still-running",
  title: "I closed the window. Is KeyCount still running?",
  category: "troubleshooting",
  order: 1,
  summary: "Yes. Closing the window hides it. Here is where the tray or menu bar icon is.",
  keywords: ["tray", "menu bar", "icon", "hidden icons", "closed", "window", "reopen", "quit", "notification area"],
  related: ["start-quit-uninstall", "first-launch"],
  blocks: [
    { type: "p", text: "Yes. Closing the KeyCount window only hides it. KeyCount keeps counting in the background and keeps syncing." },
    { type: "h", text: "Find the icon on Windows" },
    {
      type: "steps",
      items: [
        "Look at the right end of the taskbar, near the clock.",
        "If the KeyCount icon is not there, click the small up arrow (**Show hidden icons**). Windows often hides new icons there.",
        "To keep it visible, drag the icon from that box onto the taskbar.",
      ],
    },
    { type: "h", text: "Find the icon on macOS" },
    { type: "p", text: "Look at the right side of the menu bar at the top of the screen. If the menu bar is full, some icons can end up hidden behind the camera notch on MacBooks with one. Quitting other menu bar apps makes room." },
    { type: "h", text: "Using the icon" },
    {
      type: "list",
      items: [
        "Click the icon to open the KeyCount window again.",
        "Right-click it for a menu with **Open KeyCount** and **Quit**.",
        "Opening KeyCount again from the Start menu, the desktop shortcut or Applications also brings back the same window. It never starts a second copy.",
      ],
    },
    { type: "p", text: "To stop counting completely, choose **Quit** from the icon's menu." },
  ],
} satisfies HelpArticle;

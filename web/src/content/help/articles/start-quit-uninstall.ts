import type { HelpArticle } from "../types";

export default {
  slug: "start-quit-uninstall",
  title: "Start at login, quit and uninstall",
  category: "troubleshooting",
  order: 7,
  summary: "Control start at login, stop Kikho, remove it, and find the data file it leaves.",
  keywords: ["startup", "start at login", "autostart", "quit", "stop", "uninstall", "remove", "data file", "kikho.db", "keycount.db", "delete"],
  related: ["delete-my-data", "window-closed-still-running"],
  blocks: [
    { type: "h", text: "Start at login" },
    { type: "p", text: "In the Kikho window, the **Settings** box has **Start Kikho when I sign in to this computer**. The first time an installed copy opens, it switches this on. Untick it to stop that, and your choice is kept." },
    { type: "p", text: "When it starts at login, Kikho starts hidden in the tray or menu bar and counts straight away." },
    { type: "h", text: "Quit" },
    { type: "p", text: "Closing the window does not stop Kikho. To stop it, right-click the tray or menu bar icon and choose **Quit**. Today's counts so far are saved first." },
    { type: "h", text: "Uninstall on Windows" },
    {
      type: "steps",
      items: [
        "In Kikho, untick **Start Kikho when I sign in to this computer**, so Windows does not keep a startup entry for an app that is gone.",
        "Quit Kikho from its tray icon.",
        "Open Windows **Settings > Apps**, find **Kikho** in the list of installed apps, and choose **Uninstall**.",
        "The uninstaller offers **Delete the application data**. That removes the app's own settings folders, but not your counts.",
      ],
    },
    { type: "h", text: "Uninstall on macOS" },
    {
      type: "steps",
      items: [
        "In Kikho, untick **Start Kikho when I sign in to this computer**.",
        "Quit Kikho from its menu bar icon.",
        "Drag **Kikho** from **Applications** to the Trash.",
        "Optional: in **System Settings > Privacy & Security > Input Monitoring**, select Kikho and remove it with the minus (−) button.",
      ],
    },
    { type: "h", text: "The data file left behind" },
    { type: "p", text: "Uninstalling does not delete your local counts. They are in one file, `kikho.db`. The exact path is shown at the bottom of the Kikho window, next to **Data file**." },
    {
      type: "list",
      items: [
        "Windows: `%LOCALAPPDATA%\\Kikho\\kikho.db`. Paste `%LOCALAPPDATA%\\Kikho` into the File Explorer address bar to open the folder.",
        "macOS: `~/Library/Application Support/Kikho/kikho.db`. In Finder choose **Go > Go to Folder** and paste `~/Library/Application Support/Kikho`.",
      ],
    },
    { type: "p", text: "Before the rename, the app was called KeyCount and kept the same file as `keycount.db` in a folder named KeyCount in the same place. The first time Kikho opens it copies that file into its own folder and leaves the old one as it was, so a KeyCount folder may still be there. Delete it too to remove everything." },
    { type: "p", text: "Delete that folder to remove everything Kikho stored on this computer. Counts already uploaded stay on the server until you delete your account. See [How do I delete my data?](/help/delete-my-data)" },
  ],
} satisfies HelpArticle;

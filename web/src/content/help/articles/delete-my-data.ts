import type { HelpArticle } from "../types";

// Depends on part 1 (accounts, 2026-11): Settings > Delete account and
// Settings > Devices on the website. Deploy together with that work.
export default {
  slug: "delete-my-data",
  title: "How do I delete my data?",
  category: "privacy",
  order: 2,
  summary: "Delete your account to remove everything on the server, and the data file to remove local counts.",
  keywords: ["delete", "remove", "privacy", "erase", "account", "data", "gdpr", "close account", "forget"],
  related: ["start-quit-uninstall", "is-this-a-keylogger"],
  blocks: [
    { type: "p", text: "Your data is in two places: the server, which holds what your computers uploaded, and each computer, which keeps its own counts. Deleting one does not delete the other." },
    { type: "h", text: "Delete everything on the server" },
    {
      type: "steps",
      items: [
        "Sign in on the website and open the **Settings** tab.",
        "Under **Delete account**, click **Delete my account**.",
        "Enter your password, type your username to confirm, and click **Delete everything**.",
      ],
    },
    { type: "p", text: "This removes your account, every count and daily total, your streaks, your devices, your friends and friend requests, and every signed-in session. It cannot be undone. Your email and username become free to use again." },
    { type: "h", text: "Delete what is on a computer" },
    { type: "p", text: "Each computer keeps its counts in a file named `kikho.db` (`keycount.db` for the older KeyCount app). Deleting your account does not touch it. To remove it, quit Kikho, uninstall it, and delete the data folder. The steps and folder paths are in [Start at login, quit and uninstall](/help/start-quit-uninstall)." },
    { type: "h", text: "Smaller steps" },
    {
      type: "list",
      items: [
        "**Stop one computer uploading:** on the website, open **Settings > Devices** and remove that computer. What it already uploaded stays.",
        "**Stop uploading but keep counting:** in the Kikho app, sign out from the **Account** box. Counts stay on the computer and upload again if you sign back in.",
        "**Hide your profile stats:** in the website's Settings, choose **Only me** under **Who can see my profile**.",
      ],
    },
  ],
} satisfies HelpArticle;

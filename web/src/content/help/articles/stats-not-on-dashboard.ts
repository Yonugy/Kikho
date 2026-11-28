import type { HelpArticle } from "../types";

export default {
  slug: "stats-not-on-dashboard",
  title: "My stats are not showing on the dashboard",
  category: "troubleshooting",
  order: 4,
  summary: "Counts upload every 60 seconds. Check the Sync box, the account, and give the server a minute.",
  keywords: ["dashboard", "sync", "missing", "zero", "website", "not showing", "upload", "behind", "sync failed"],
  related: ["counts-not-increasing", "first-launch", "faq-offline"],
  blocks: [
    { type: "p", text: "The Kikho window shows counts the moment they happen. The website only sees them after the app uploads them, which happens every 60 seconds. The dashboard then refreshes about every 30 seconds." },
    { type: "h", text: "Check in this order" },
    {
      type: "steps",
      items: [
        "**Is the app signed in?** If the Kikho window shows a **Sign in** box, it is not uploading. Sign in. Counts made while signed out stay on the computer and upload once you sign in.",
        "**Same account?** The app's **Account** box says **Signed in as** a name. The website shows **Signed in as** a name at the top left. They must match.",
        "**Upload now.** Click **Sync now** in the app's **Sync** box and wait until it says **Synced just now**.",
        "**Read the Sync box.** If it says **Last sync failed**, the reason follows. See below.",
        "**Refresh the website.** Use the refresh button on the Today tab, or reload the page.",
      ],
    },
    { type: "h", text: "If the sync failed" },
    {
      type: "list",
      items: [
        "**could not reach the backend**: no internet, or the server is waking up. The server sleeps when nobody has used it for a while and can take up to about a minute to wake. The app tries again every minute and keeps the counts until it works.",
        "**This device was removed from your account. Sign in again.** (every Kikho version and KeyCount 0.2.2; older versions say `sync failed (401)`): this computer was removed in the website's Settings, or the account was deleted. Sign in again in the app.",
      ],
    },
    { type: "note", text: "Per-key counts are never uploaded. The website's Keys tab reads them straight from the app on the same computer. See [The Keys tab and its access code](/help/keys-tab-access-code)." },
  ],
} satisfies HelpArticle;

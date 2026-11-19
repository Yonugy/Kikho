import type { HelpArticle } from "../types";

export default {
  slug: "first-launch",
  title: "Sign in and check it is counting",
  category: "getting-started",
  order: 3,
  summary: "What the KeyCount window shows, how to sign in, and how to tell it is working.",
  keywords: ["sign in", "first launch", "status", "counting", "today", "sync", "window", "create account"],
  related: ["counts-not-increasing", "stats-not-on-dashboard", "window-closed-still-running"],
  blocks: [
    { type: "h", text: "Sign in" },
    {
      type: "steps",
      items: [
        "In the KeyCount window, find the **Sign in** box.",
        "Enter the email and password of your KeyCount account and click **Sign in**. No account yet? Click **Create an account**, choose a username, and click **Create account**.",
        "A green message says **Signed in as** your name and that syncing is on.",
      ],
    },
    { type: "p", text: "Signing in links this computer to your account. KeyCount keeps a separate key for this computer and forgets your password, so changing your password later does not stop it syncing." },
    { type: "note", text: "A new account starts with an unverified email. KeyCount still counts and syncs. See [My email is not verified](/help/email-not-verified)." },
    { type: "h", text: "Check it is counting" },
    {
      type: "steps",
      items: [
        "Look at the **Today** box at the top of the window. It shows today's keystrokes and clicks on this computer.",
        "Type a few words anywhere. The keystroke number goes up.",
        "Under the numbers, the status line shows a green dot and **Counting, you are active** while you type, or **Counting, idle** when you stop.",
      ],
    },
    { type: "p", text: "Any other status means it is not counting yet. **Not counting keys yet** and **Restart needed to count keys** appear on macOS until Input Monitoring is allowed. See [My counts are not going up](/help/counts-not-increasing)." },
    { type: "h", text: "See it on the dashboard" },
    {
      type: "steps",
      items: [
        "KeyCount uploads your counts every 60 seconds. To upload straight away, click **Sync now** in the **Sync** box.",
        "When the Sync box says **Synced just now**, click **Open dashboard** (or **Copy link** to open it in another browser).",
        "Sign in on the website with the same account. Today's numbers appear on the Today tab.",
      ],
    },
    { type: "p", text: "Closing the window does not stop KeyCount. It keeps counting from the tray or menu bar. See [I closed the window](/help/window-closed-still-running)." },
  ],
} satisfies HelpArticle;

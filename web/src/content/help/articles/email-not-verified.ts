import type { HelpArticle } from "../types";

// Matches part 1 (accounts, 2026-11): what is locked for unverified
// accounts, 24 hour links, 3 resends per hour. Deploy together.
export default {
  slug: "email-not-verified",
  title: "My email is not verified",
  category: "account",
  order: 3,
  summary: "What stays locked until you verify, and how to get a new link.",
  keywords: ["verify", "verification", "email", "not verified", "resend", "locked", "leaderboard", "friends", "banner"],
  related: ["cannot-sign-in", "forgot-password"],
  blocks: [
    { type: "p", text: "When you create an account, Kikho emails you a link to confirm the address is yours." },
    { type: "h", text: "What works before you verify" },
    { type: "p", text: "Signing in on the website and in the app, counting, syncing, and your own dashboard all work normally." },
    { type: "h", text: "What stays locked" },
    {
      type: "list",
      items: [
        "Appearing on the global leaderboard.",
        "Sending or accepting friend requests.",
        "Letting anyone else see your profile stats.",
      ],
    },
    { type: "h", text: "Verify" },
    {
      type: "steps",
      items: [
        "Open the email from Kikho and click **Verify my email**. You can open it on any device, for example your phone.",
        "The page says **Email verified**. The banner on your dashboard disappears.",
      ],
    },
    { type: "h", text: "Get a new link" },
    {
      type: "list",
      items: [
        "Click **Resend link** in the banner at the top of your dashboard, or **Resend verification link** in **Settings > Email**.",
        "Links expire after 24 hours, and a new link replaces the old one. Use the newest email.",
        "You can resend 3 times per hour.",
        "Check your spam or junk folder.",
        "If the address shown in **Settings > Email** has a typo, use **Change email** there. The new address gets its own confirmation link.",
      ],
    },
  ],
} satisfies HelpArticle;

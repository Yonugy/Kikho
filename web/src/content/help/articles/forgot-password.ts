import type { HelpArticle } from "../types";

// Matches part 1 (accounts, 2026-11): /forgot-password and
// /reset-password, 1 hour links, 3 requests per hour. Deploy together.
export default {
  slug: "forgot-password",
  title: "I forgot my password",
  category: "account",
  order: 2,
  summary: "Get a reset link by email and choose a new password.",
  keywords: ["forgot", "reset", "password", "link", "email", "expired", "change password"],
  related: ["cannot-sign-in", "email-not-verified"],
  blocks: [
    {
      type: "steps",
      items: [
        "On the [sign-in page](/login), click **Forgot password?**",
        "Enter the email of your account and click **Send reset link**.",
        "Open the email from KeyCount and click **Choose a new password**.",
        "Enter the new password twice (8 to 72 characters) and click **Set new password**.",
        "Sign in with the new password.",
      ],
    },
    { type: "p", text: "The page says a link is on its way whether or not the email has an account. That is on purpose, so nobody can use it to find out who has an account." },
    { type: "h", text: "If the email does not arrive" },
    {
      type: "list",
      items: [
        "Check your spam or junk folder.",
        "Make sure it is the email you signed up with.",
        "You can ask 3 times per hour for the same email. After that the page says how long to wait.",
      ],
    },
    { type: "h", text: "If the link does not work" },
    {
      type: "list",
      items: [
        "Each link works once and expires after 1 hour.",
        "Asking again sends a new link, and older links stop working. Use the newest email.",
        "Open the page from the email. The address must include everything after `#token=`.",
      ],
    },
    { type: "h", text: "After the reset" },
    { type: "p", text: "Every browser is signed out, and KeyCount sends an email saying the password was changed. The KeyCount app on your computers keeps syncing without signing in again. Opening the link also confirms your email if it was not verified yet." },
  ],
} satisfies HelpArticle;

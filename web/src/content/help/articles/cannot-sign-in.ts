import type { HelpArticle } from "../types";

// Messages and limits match part 1 (accounts, 2026-11). Deploy together.
export default {
  slug: "cannot-sign-in",
  title: "I cannot sign in",
  category: "account",
  order: 1,
  summary: "What each sign-in message means and what to do about it.",
  keywords: ["sign in", "login", "log in", "wrong password", "too many attempts", "locked", "can't log in", "error"],
  related: ["forgot-password", "email-not-verified"],
  blocks: [
    { type: "p", text: "The website and the KeyCount app use the same account and the same email and password." },
    { type: "h", text: "Wrong email or password" },
    {
      type: "list",
      items: [
        "Check the email for typos. Capital letters do not matter in the email, but they do in the password.",
        "If you changed your email recently, sign in with the new one.",
        "Still not working? [Reset your password](/help/forgot-password).",
      ],
    },
    { type: "h", text: "Too many attempts. Try again in N minutes." },
    { type: "p", text: "After 5 wrong passwords for one email within 15 minutes, sign-in for that email pauses until the 15 minutes are up. Even the right password waits. The message says how long is left." },
    { type: "p", text: "Resetting your password clears the pause straight away." },
    { type: "h", text: "Could not reach the server" },
    { type: "p", text: "The server sleeps when nobody has used it for a while and can take up to about a minute to wake up. Wait a moment and try again. Also check your internet connection." },
    { type: "h", text: "Signed out by itself" },
    { type: "p", text: "Changing or resetting your password signs out every browser. Sign in again with the new password. The KeyCount app on your computers keeps syncing." },
  ],
} satisfies HelpArticle;

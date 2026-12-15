import { PRODUCT_NAME as N } from "../siteConfig";
import { contactText as C } from "./meta";
import type { LegalDoc } from "./types";

// Privacy Policy (2026-11). Every statement here was checked against the
// code: the desktop apps' upload (tauri/src-tauri/src/sync.rs, agent.py),
// the database tables (backend/migrations), the logs and attempt limits
// (backend/main.go, clientip.go, authlimit.go, email.go), who can see what
// (leaderboards.go, friends.go, settings.go) and account deletion
// (accounts.go). If the code changes what is collected or shown, change
// this page in the same commit.
export const privacyPolicy: LegalDoc = {
  title: "Privacy Policy",
  blocks: [
    { type: "p", text: `${N} is a small project that counts how much you type and click, and shows the totals on a dashboard. This page explains what it collects, where that goes, and what it never collects.` },

    { type: "h", text: "What we never collect" },
    {
      type: "list",
      items: [
        "What you type. The app counts key presses. It never records the text, so never your words, passwords or messages, and never the order you pressed keys in.",
        "Screenshots, anything on your screen, window titles, website addresses, the clipboard or your files.",
        "The per-key breakdown, meaning how many times each key was pressed. It stays in a file on your own computer and is never sent to our server. The website's Keys tab reads it straight from the app on the same computer.",
      ],
    },

    { type: "h", text: "What stays on your computer" },
    { type: "p", text: `The app keeps one file on your computer. It holds the per-minute numbers described below, the per-key counts, the times you were active, and the key that links the computer to your account. [Start at login, quit and uninstall](/help/start-quit-uninstall) shows where the file is.` },

    { type: "h", text: "What the app sends to our server" },
    { type: "p", text: "When you sign in, the app registers your computer with its name as set in your system, such as \"Alex's MacBook\", and its platform, Windows or macOS." },
    { type: "p", text: "After that, every 60 seconds, it uploads only numbers, grouped by minute and by app: how many keys you pressed, how many of those were backspace, how many clicks, and how far the mouse moved. Each group comes with the app's short name, such as `chrome` or `Code`, the minute it happened and your local date. From these the server works out your daily totals, active minutes and streaks." },
    { type: "p", text: "Each request also says which version of the app sent it, so the website can tell you when a computer needs an update." },

    { type: "h", text: "What we store about your account" },
    {
      type: "list",
      items: [
        "Your email address, your username and a hashed password. We never store the password itself.",
        "When you joined, when your email was verified, and your profile setting, which is private by default.",
        "When you accepted the Terms of Use and this policy, and which version you accepted.",
        "Your devices: each computer's name, its platform, the app version it last reported, when it last uploaded, and when you removed it, if you did.",
        "The numbers your computers uploaded, and the daily totals and streaks made from them.",
        "Your friends and friend requests.",
        "Your website sign-in sessions and the links we email you, stored only as hashes. A link to change your email also keeps the new address until the link is used or expires after one hour.",
        "The key each computer uses to upload. It is stored as it is so the server can check it. Removing the computer in Settings switches it off.",
      ],
    },

    { type: "h", text: "Network addresses and server logs" },
    {
      type: "list",
      items: [
        "We do not save your IP address in our database.",
        "To slow down password guessing and mass signups, the server keeps your network address, and any email address that was tried, in memory for up to one hour. It is not written to disk and is gone when the server restarts.",
        "The server log records the type and path of each request and how long it took, not who made it. If an email cannot be sent, the log notes which address it was for. While we check a server setting, we may briefly turn on a log line that includes network addresses.",
        "The services below see your network address when your browser or the app connects to them, as with any website, and may keep their own logs.",
      ],
    },

    { type: "h", text: "Who can see your data" },
    {
      type: "list",
      items: [
        "**Your dashboard.** Per-app and per-day details, your devices and your settings are visible only to you.",
        "**Leaderboards.** Once your email is verified, your username, your keystroke totals for today, this week and all time, and your longest streak can appear on the global leaderboard, which shows the top 50. There is no setting to leave the leaderboard yet.",
        "**Friends.** Anyone who knows your username can send you a friend request. Friends you accept see you on their friends leaderboard with the same numbers.",
        "**Your profile page.** Anyone with your link can see your username and the date you joined. In Settings you choose who can see the rest: everyone, friends only (the default for new accounts) or only you. Showing it to anyone else needs a verified email. The rest is your all-time totals for keys, clicks and active minutes, your current and longest streak, and a calendar of daily totals for the last 90 days. It never shows per-app or per-key data.",
      ],
    },

    { type: "h", text: "Services we use" },
    {
      type: "list",
      items: [
        "Render runs our server.",
        "Neon hosts our database.",
        "Vercel hosts this website.",
        "Brevo sends our emails: verification, password reset and account notices. It receives your email address, your username and the content of the email.",
        "GitHub hosts the app downloads. The download page and your dashboard ask GitHub for the latest version straight from your browser, and the app on your computer asks it when it starts and about twice a day after that, to check for updates. GitHub sees your network address when that happens, but no account details.",
      ],
    },
    { type: "p", text: "We do not sell your data and we do not show ads." },

    { type: "h", text: "Cookies and browser storage" },
    { type: "p", text: "The website uses no cookies and no advertising or tracking scripts. It keeps your sign-in, your username, the Keys tab access code and your sound setting in your browser's local storage, so you stay signed in. Signing out removes the sign-in." },

    { type: "h", text: "How long we keep data" },
    { type: "p", text: "We keep your account data until you delete your account. Deleting it removes your account and everything stored for it from our database straight away: the uploaded numbers, daily totals, streaks, devices, friends and friend requests, sessions and emailed links. We then send one last email to confirm. Our database provider keeps a short history for recovery, so a copy can remain there for a limited time." },
    { type: "p", text: "The file on your own computer stays until you delete it. [How do I delete my data?](/help/delete-my-data) has the steps for both." },

    { type: "h", text: "Your choices" },
    {
      type: "list",
      items: [
        "Quit or uninstall the app at any time. Counting stops straight away.",
        "Sign out in the app to stop uploading while it keeps counting on your computer.",
        "Remove a computer from your account in Settings.",
        "Change your email or password, or delete your account, in Settings. See [How do I delete my data?](/help/delete-my-data)",
        `Ask for a copy of your data, or ask us anything, at ${C}.`,
      ],
    },

    { type: "h", text: "Security" },
    { type: "p", text: "Passwords are hashed. Website sessions and emailed links are stored as hashes. Traffic to our server uses HTTPS. Nothing is perfectly secure, so please use a password you do not use anywhere else." },

    { type: "h", text: "Children" },
    { type: "p", text: `${N} is not meant for children under 13.` },

    { type: "h", text: "Changes" },
    { type: "p", text: "If we change this policy in a meaningful way, we will update the date at the top and, for big changes, tell you by email or on the site." },

    { type: "h", text: "Contact" },
    { type: "p", text: C },
  ],
};

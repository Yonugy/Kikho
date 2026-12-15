import { ApiError } from "../api";

// Friend actions (2026-12): the backend answers with short lowercase
// phrases ("no user with that username"). The website shows full
// sentences instead, like the rest of the site. Matched on the status and
// the backend's text, so the backend stays unchanged (backend/friends.go).
const SENTENCES: Record<string, string> = {
  "no user with that username": "No user with that username.",
  "can't send a friend request to yourself": "You can't add yourself as a friend.",
  "already friends with that user": "You are already friends.",
  "friend request already sent": "You already sent this person a request.",
  "that user already sent you a request -- accept it instead of sending a new one":
    "They already sent you a request. Accept it instead.",
  "username is required": "Type a username first.",
};

export function friendErrorText(err: unknown): string {
  if (!(err instanceof ApiError)) {
    return "Could not reach the server. Check your connection and try again.";
  }
  if (err.code === "email_not_verified") {
    return "Friend requests need a verified email. Use the banner at the top of your dashboard to resend the verification email.";
  }
  const known = SENTENCES[err.message.trim()];
  if (known) return known;
  // Anything else: make it read as a sentence.
  const text = err.message.trim();
  if (!text) return "Something went wrong. Try again.";
  const sentence = text.charAt(0).toUpperCase() + text.slice(1);
  return /[.!?]$/.test(sentence) ? sentence : `${sentence}.`;
}

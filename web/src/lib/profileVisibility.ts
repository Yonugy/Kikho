import type { ProfileVisibility } from "../api";

// The three "who can see my profile" choices (2026-12), with the words
// Settings, the Profile tab and the Friends tab all use.
export const VISIBILITY_OPTIONS: { value: ProfileVisibility; label: string; description: string }[] = [
  {
    value: "everyone",
    label: "Everyone",
    description: "Anyone with your link can see your stats, even without signing in.",
  },
  {
    value: "friends",
    label: "Friends only",
    description: "Only your friends can see your stats. Others see your username and join date.",
  },
  {
    value: "only_me",
    label: "Only me",
    description: "Nobody else can see your stats. Others see your username and join date.",
  },
];

// One sentence for the Profile and Friends tabs. Until the email is
// verified the backend shows the profile as private to everyone else,
// whatever the setting says.
export function visibilitySummary(v: ProfileVisibility, emailVerified: boolean): string {
  if (!emailVerified && v !== "only_me") {
    return "Only you can see your stats until you verify your email.";
  }
  switch (v) {
    case "everyone":
      return "Your profile is public. Anyone with this link can see it and send you a friend request.";
    case "friends":
      return "Only your friends can see your stats. Anyone with this link can see your username and send you a friend request.";
    case "only_me":
      return "Only you can see your stats. Anyone with this link can see your username and send you a friend request.";
  }
}

// The short label for a choice, e.g. "Friends only".
export function visibilityLabel(v: ProfileVisibility): string {
  return VISIBILITY_OPTIONS.find((o) => o.value === v)?.label ?? v;
}

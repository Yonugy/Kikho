import { GOVERNING_COUNTRY, PRODUCT_NAME as N } from "../siteConfig";
import { contactText as C } from "./meta";
import type { LegalDoc } from "./types";

// Terms of Use (2026-11). When these change in a way people should agree
// to again, update LEGAL_LAST_UPDATED (meta.ts) and TermsVersion in
// backend/terms.go together.
export const termsOfUse: LegalDoc = {
  title: "Terms of Use",
  blocks: [
    { type: "p", text: `By creating an account or using ${N}, you agree to these terms.` },
    {
      type: "steps",
      items: [
        `**What it is.** ${N} is a free, hobby-scale tool that counts typing and clicking activity and shows stats. It is provided "as is", with no promise that it will always be available or free of mistakes.`,
        "**Your account.** Give a real email address and keep your password private. You are responsible for what happens under your account. You must be at least 13.",
        "**Your computer.** You install the app on your own computer and choose to run it. Only run it on computers you own or have permission to use.",
        "**Fair use.** Do not fake your stats, for example with macros or scripts that send fake keystrokes. Do not attack or overload the service, try to access other people's data, or use offensive usernames. We may remove cheated stats, change usernames or close accounts that break these rules.",
        "**Your data.** Your stats belong to you. You allow us to store and show them as described in the [Privacy Policy](/privacy).",
        "**Changes and ending.** We may change, pause or shut down the service, or change these terms. We will try to give notice for big changes. You can stop using it and delete your account at any time.",
        "**No guarantees.** As far as the law allows, we are not responsible for lost data, downtime, or any damage from using the app. Keep your own backups of anything important.",
        `**Governing law.** These terms follow the laws of ${GOVERNING_COUNTRY}.`,
        `**Contact.** ${C}`,
      ],
    },
  ],
};

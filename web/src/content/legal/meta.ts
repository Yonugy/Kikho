import { LEGAL_CONTACT_EMAIL } from "../siteConfig";

// The "Last updated" date shown at the top of both the Privacy Policy and
// the Terms of Use.
//
// When this changes for a new version of the terms, also change
// TermsVersion in backend/terms.go, so new signups record the version
// they actually agreed to.
export const LEGAL_LAST_UPDATED = "26 November 2026";

// The contact address as page text: a mail link once it is a real
// address, the placeholder as plain text until then.
export const contactText = LEGAL_CONTACT_EMAIL.includes("@")
  ? `[${LEGAL_CONTACT_EMAIL}](mailto:${LEGAL_CONTACT_EMAIL})`
  : LEGAL_CONTACT_EMAIL;

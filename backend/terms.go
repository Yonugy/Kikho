package main

// Terms of Use and Privacy Policy (2026-11).
//
// Signup must say the terms were accepted ("accept_terms": true). The
// time and TermsVersion are stored on the user (migration 00003). Users
// from before this are NULL and are never blocked.
//
// TermsVersion is the version new signups agree to. Change it together
// with LEGAL_LAST_UPDATED in web/src/content/legal/meta.ts whenever the
// pages change. Existing users are not asked to accept again: the
// 2026-12-06 change (profile visibility in the Privacy Policy) only
// moved the date, and nothing reads terms_version to block anyone.
const TermsVersion = "2026-12-06"

// codeTermsNotAccepted: a signup without "accept_terms": true. The
// website always sends it once its box is ticked. Kikho 0.3.0 and later
// send it too. KeyCount 0.2.x and the Python agent do not, so for them
// the message says where to sign up instead (signing in still works).
const codeTermsNotAccepted = "terms_not_accepted"

func (s *Server) termsNotAcceptedMessage() string {
	return "To create an account, accept the Terms of Use and Privacy Policy. Sign up on the website at " +
		s.AppURL + "/login, or update the desktop app. Signing in to an existing account works as before."
}

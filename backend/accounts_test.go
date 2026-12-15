package main

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"
)

// Database-backed tests for the account features. They run the real
// routes against a real Postgres (see testhelpers_test.go for how to
// point them at one). Nothing here is mocked except the email sender.

// Access tokens carry a whole-second "issued at", and ending sessions
// cuts off tokens issued before the current second. Tests that need an
// old token to be clearly older wait across a second boundary first.
func waitForNextSecond() { time.Sleep(1100 * time.Millisecond) }

// --- forgot / reset password ----------------------------------------------

func TestForgotPasswordSameResponseForKnownAndUnknownEmail(t *testing.T) {
	e := newTestEnv(t)
	u := e.signup("known@example.com", "known", "password-one")
	before := e.mail.count()

	known := e.call("POST", "/v1/auth/forgot-password", "", map[string]string{"email": u.Email})
	unknown := e.call("POST", "/v1/auth/forgot-password", "", map[string]string{"email": "nobody@example.com"})

	e.want(known, http.StatusOK, "forgot for a known email")
	e.want(unknown, http.StatusOK, "forgot for an unknown email")
	if known.Raw != unknown.Raw {
		t.Fatalf("bodies differ:\n known:   %s\n unknown: %s", known.Raw, unknown.Raw)
	}
	if got := e.mail.count() - before; got != 1 {
		t.Fatalf("exactly one email should be sent (to the known address), got %d", got)
	}
	e.mail.last(t, u.Email, "Reset your Kikho password")
}

func TestForgotPasswordRateLimitIsIdenticalForUnknownEmail(t *testing.T) {
	e := newTestEnv(t)
	e.signup("known@example.com", "known", "password-one")

	var lastKnown, lastUnknown apiResult
	for i := 0; i < ruleForgotEmail.limit+1; i++ {
		lastKnown = e.call("POST", "/v1/auth/forgot-password", "", map[string]string{"email": "known@example.com"})
		lastUnknown = e.call("POST", "/v1/auth/forgot-password", "", map[string]string{"email": "nobody@example.com"})
	}
	e.want(lastKnown, http.StatusTooManyRequests, "4th forgot for a known email")
	e.want(lastUnknown, http.StatusTooManyRequests, "4th forgot for an unknown email")
	if lastKnown.Raw != lastUnknown.Raw {
		t.Fatalf("429 bodies differ:\n known:   %s\n unknown: %s", lastKnown.Raw, lastUnknown.Raw)
	}
	if lastKnown.Header.Get("Retry-After") == "" || lastKnown.code() != codeRateLimited {
		t.Fatalf("429 should carry Retry-After and code rate_limited, got header %q body %s", lastKnown.Header.Get("Retry-After"), lastKnown.Raw)
	}
}

func TestResetPasswordTokenWorksOnceAndChangesPassword(t *testing.T) {
	e := newTestEnv(t)
	u := e.signup("reset@example.com", "resetter", "old-password")
	e.call("POST", "/v1/auth/forgot-password", "", map[string]string{"email": u.Email})
	token := linkToken(t, e.mail.last(t, u.Email, "Reset your Kikho password"))

	first := e.call("POST", "/v1/auth/reset-password", "", map[string]string{"token": token, "new_password": "new-password"})
	e.want(first, http.StatusOK, "first use of the reset link")

	second := e.call("POST", "/v1/auth/reset-password", "", map[string]string{"token": token, "new_password": "another-password"})
	e.want(second, http.StatusBadRequest, "second use of the same reset link")
	if second.code() != codeInvalidToken {
		t.Fatalf("reuse should answer %s, got %s", codeInvalidToken, second.Raw)
	}

	e.want(e.login(u.Email, "old-password"), http.StatusUnauthorized, "login with the old password")
	e.want(e.login(u.Email, "new-password"), http.StatusOK, "login with the new password")
	e.want(e.login(u.Email, "another-password"), http.StatusUnauthorized, "the reused link must not have set a password")
	e.mail.last(t, u.Email, "password was changed")
}

func TestResetPasswordTokenExpires(t *testing.T) {
	e := newTestEnv(t)
	u := e.signup("expired@example.com", "expired", "old-password")
	// A link whose lifetime ended a minute ago.
	token, err := createEmailToken(context.Background(), e.srv.DB, u.ID, purposeResetPassword, "", -time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	res := e.call("POST", "/v1/auth/reset-password", "", map[string]string{"token": token, "new_password": "new-password"})
	e.want(res, http.StatusBadRequest, "expired reset link")
	if res.code() != codeInvalidToken {
		t.Fatalf("want code %s, got %s", codeInvalidToken, res.Raw)
	}
	e.want(e.login(u.Email, "old-password"), http.StatusOK, "password must be unchanged after an expired link")
}

func TestResetPasswordRejectsUnknownAndWrongPurposeTokens(t *testing.T) {
	e := newTestEnv(t)
	u := e.signup("purpose@example.com", "purpose", "old-password")
	verifyToken := linkToken(t, e.mail.last(t, u.Email, "Verify your email"))

	for name, token := range map[string]string{"made up": "deadbeef", "empty": "", "a verify-email token": verifyToken} {
		res := e.call("POST", "/v1/auth/reset-password", "", map[string]string{"token": token, "new_password": "new-password"})
		if res.Status != http.StatusBadRequest || res.code() != codeInvalidToken {
			t.Fatalf("%s token: want 400 %s, got %d %s", name, codeInvalidToken, res.Status, res.Raw)
		}
	}
	// The verify token was not used up by being tried on the wrong endpoint.
	e.want(e.call("POST", "/v1/auth/verify-email", "", map[string]string{"token": verifyToken}), http.StatusOK, "verify token still works")
}

func TestNewResetLinkCancelsTheOlderOne(t *testing.T) {
	e := newTestEnv(t)
	u := e.signup("twice@example.com", "twice", "old-password")
	e.call("POST", "/v1/auth/forgot-password", "", map[string]string{"email": u.Email})
	first := linkToken(t, e.mail.last(t, u.Email, "Reset your Kikho password"))
	e.call("POST", "/v1/auth/forgot-password", "", map[string]string{"email": u.Email})
	second := linkToken(t, e.mail.last(t, u.Email, "Reset your Kikho password"))
	if first == second {
		t.Fatal("two requests should produce two different links")
	}

	e.want(e.call("POST", "/v1/auth/reset-password", "", map[string]string{"token": first, "new_password": "new-password"}),
		http.StatusBadRequest, "the older link after a newer one was requested")
	e.want(e.call("POST", "/v1/auth/reset-password", "", map[string]string{"token": second, "new_password": "new-password"}),
		http.StatusOK, "the newest link")
}

func TestResetPasswordWeakPasswordDoesNotUseUpTheLink(t *testing.T) {
	e := newTestEnv(t)
	u := e.signup("weak@example.com", "weak", "old-password")
	e.call("POST", "/v1/auth/forgot-password", "", map[string]string{"email": u.Email})
	token := linkToken(t, e.mail.last(t, u.Email, "Reset your Kikho password"))

	e.want(e.call("POST", "/v1/auth/reset-password", "", map[string]string{"token": token, "new_password": "short"}),
		http.StatusBadRequest, "too-short new password")
	e.want(e.call("POST", "/v1/auth/reset-password", "", map[string]string{"token": token, "new_password": "long-enough-password"}),
		http.StatusOK, "same link with an acceptable password")
}

func TestResetPasswordSignsOutEverywhereButKeepsDevices(t *testing.T) {
	e := newTestEnv(t)
	u := e.signup("sessions@example.com", "sessions", "old-password")
	dev := e.call("POST", "/v1/agent/register-device", u.Access, map[string]string{"name": "laptop", "platform": "darwin"})
	e.want(dev, http.StatusCreated, "register device")
	deviceToken := dev.str("device_token")

	e.want(e.call("GET", "/v1/me/settings", u.Access, nil), http.StatusOK, "access token before the reset")

	waitForNextSecond()
	e.call("POST", "/v1/auth/forgot-password", "", map[string]string{"email": u.Email})
	token := linkToken(t, e.mail.last(t, u.Email, "Reset your Kikho password"))
	e.want(e.call("POST", "/v1/auth/reset-password", "", map[string]string{"token": token, "new_password": "new-password"}), http.StatusOK, "reset")

	old := e.call("GET", "/v1/me/settings", u.Access, nil)
	e.want(old, http.StatusUnauthorized, "access token issued before the reset")
	if old.code() != codeSessionEnded {
		t.Fatalf("want code %s, got %s", codeSessionEnded, old.Raw)
	}
	e.want(e.call("POST", "/v1/auth/refresh", "", map[string]string{"refresh_token": u.Refresh}), http.StatusUnauthorized, "refresh token issued before the reset")

	ingest := e.call("POST", "/v1/ingest/batch", deviceToken, []any{})
	e.want(ingest, http.StatusOK, "device token after the reset")

	fresh := e.login(u.Email, "new-password")
	e.want(fresh, http.StatusOK, "login after the reset")
	e.want(e.call("GET", "/v1/me/settings", fresh.str("token"), nil), http.StatusOK, "a token issued after the reset")
}

func TestResetPasswordVerifiesTheEmail(t *testing.T) {
	e := newTestEnv(t)
	u := e.signup("proves@example.com", "proves", "old-password")
	e.call("POST", "/v1/auth/forgot-password", "", map[string]string{"email": u.Email})
	token := linkToken(t, e.mail.last(t, u.Email, "Reset your Kikho password"))
	e.want(e.call("POST", "/v1/auth/reset-password", "", map[string]string{"token": token, "new_password": "new-password"}), http.StatusOK, "reset")

	res := e.login(u.Email, "new-password")
	if verified, _ := res.Body["email_verified"].(bool); !verified {
		t.Fatalf("opening a reset link proves the address, so the account should be verified: %s", res.Raw)
	}
}

// --- email verification -----------------------------------------------------

func TestSignupStartsUnverifiedAndVerifyLinkWorksOnce(t *testing.T) {
	e := newTestEnv(t)
	res := e.call("POST", "/v1/auth/signup", "", map[string]any{"email": "New@Example.com", "username": "newbie", "password": "password-one", "accept_terms": true})
	e.want(res, http.StatusCreated, "signup")
	if verified, ok := res.Body["email_verified"].(bool); !ok || verified {
		t.Fatalf("a new account should report email_verified false, got %s", res.Raw)
	}
	access := res.str("token")

	// Stored and emailed in lowercase.
	msg := e.mail.last(t, "new@example.com", "Verify your email")
	if !strings.Contains(msg.Text, "https://app.example/verify-email#token=") {
		t.Fatalf("verify email should link to the web app, got:\n%s", msg.Text)
	}
	token := linkToken(t, msg)

	settings := e.call("GET", "/v1/me/settings", access, nil)
	if settings.str("email") != "new@example.com" || settings.Body["email_verified"] != false {
		t.Fatalf("settings before verifying: %s", settings.Raw)
	}

	e.want(e.call("POST", "/v1/auth/verify-email", "", map[string]string{"token": token}), http.StatusOK, "first use of the verify link")
	again := e.call("POST", "/v1/auth/verify-email", "", map[string]string{"token": token})
	if again.Status != http.StatusBadRequest || again.code() != codeInvalidToken {
		t.Fatalf("second use of the verify link: want 400 %s, got %d %s", codeInvalidToken, again.Status, again.Raw)
	}

	settings = e.call("GET", "/v1/me/settings", access, nil)
	if settings.Body["email_verified"] != true {
		t.Fatalf("settings after verifying: %s", settings.Raw)
	}
	if v, _ := e.login("NEW@example.com", "password-one").Body["email_verified"].(bool); !v {
		t.Fatal("login should report email_verified true after verifying (and accept any letter case)")
	}
}

func TestVerifyEmailTokenExpires(t *testing.T) {
	e := newTestEnv(t)
	u := e.signup("slow@example.com", "slow", "password-one")
	token, err := createEmailToken(context.Background(), e.srv.DB, u.ID, purposeVerifyEmail, "", -time.Second)
	if err != nil {
		t.Fatal(err)
	}
	res := e.call("POST", "/v1/auth/verify-email", "", map[string]string{"token": token})
	if res.Status != http.StatusBadRequest || res.code() != codeInvalidToken {
		t.Fatalf("expired verify link: want 400 %s, got %d %s", codeInvalidToken, res.Status, res.Raw)
	}
	if e.call("GET", "/v1/me/settings", u.Access, nil).Body["email_verified"] != false {
		t.Fatal("an expired link must not verify the account")
	}
}

func TestResendVerificationCancelsOldLinkAndIsRateLimited(t *testing.T) {
	e := newTestEnv(t)
	u := e.signup("resend@example.com", "resend", "password-one")
	first := linkToken(t, e.mail.last(t, u.Email, "Verify your email"))

	e.want(e.call("POST", "/v1/auth/resend-verification", u.Access, nil), http.StatusOK, "resend 1")
	second := linkToken(t, e.mail.last(t, u.Email, "Verify your email"))
	if first == second {
		t.Fatal("resend should produce a new link")
	}
	e.want(e.call("POST", "/v1/auth/verify-email", "", map[string]string{"token": first}), http.StatusBadRequest, "the link from before the resend")

	e.want(e.call("POST", "/v1/auth/resend-verification", u.Access, nil), http.StatusOK, "resend 2")
	e.want(e.call("POST", "/v1/auth/resend-verification", u.Access, nil), http.StatusOK, "resend 3")
	limited := e.call("POST", "/v1/auth/resend-verification", u.Access, nil)
	e.want(limited, http.StatusTooManyRequests, "resend 4 within the hour")

	latest := linkToken(t, e.mail.last(t, u.Email, "Verify your email"))
	e.want(e.call("POST", "/v1/auth/verify-email", "", map[string]string{"token": latest}), http.StatusOK, "the newest link")
	done := e.call("POST", "/v1/auth/resend-verification", u.Access, nil)
	if done.Status != http.StatusOK || done.str("status") != "already_verified" {
		t.Fatalf("resend once verified: want 200 already_verified, got %d %s", done.Status, done.Raw)
	}
}

func TestUnverifiedUsersAreGatedUntilVerified(t *testing.T) {
	e := newTestEnv(t)
	friend := e.signup("friend@example.com", "friend", "password-one")
	e.verify(friend)
	u := e.signup("gated@example.com", "gated", "password-one")
	today := time.Now().UTC().Format("2006-01-02")
	for _, id := range []int64{friend.ID, u.ID} {
		if _, err := e.srv.DB.Exec(`INSERT INTO daily_rollups (user_id, date, total_keystrokes) VALUES ($1, $2, 100)`, id, today); err != nil {
			t.Fatal(err)
		}
	}

	gated := func(res apiResult, what string) {
		t.Helper()
		if res.Status != http.StatusForbidden || res.code() != codeEmailNotVerified {
			t.Fatalf("%s while unverified: want 403 %s, got %d %s", what, codeEmailNotVerified, res.Status, res.Raw)
		}
	}
	gated(e.call("POST", "/v1/friends/request", u.Access, map[string]string{"username": "friend"}), "send friend request")
	e.want(e.call("POST", "/v1/friends/request", friend.Access, map[string]string{"username": "gated"}), http.StatusCreated, "a verified user sends a request to the unverified one")
	gated(e.call("POST", "/v1/friends/friend/accept", u.Access, nil), "accept friend request")
	gated(e.call("PATCH", "/v1/me/settings", u.Access, map[string]bool{"public_profile": true}), "turn public profile on")
	e.want(e.call("PATCH", "/v1/me/settings", u.Access, map[string]bool{"public_profile": false}), http.StatusOK, "turning public profile off is always allowed")

	// Signed in and using their own dashboard is fine.
	e.want(e.call("GET", "/v1/me/stats?range=all", u.Access, nil), http.StatusOK, "own stats while unverified")
	e.want(e.call("POST", "/v1/agent/register-device", u.Access, map[string]string{"name": "pc", "platform": "win32"}), http.StatusCreated, "register a device while unverified")

	board := e.call("GET", "/v1/leaderboards/keystrokes?window=alltime", friend.Access, nil)
	if !strings.Contains(board.Raw, `"friend"`) || strings.Contains(board.Raw, `"gated"`) {
		t.Fatalf("global board should list the verified user only: %s", board.Raw)
	}

	// Even if the setting were somehow "everyone", the stats stay hidden
	// and the page shows as private.
	if _, err := e.srv.DB.Exec(`UPDATE users SET public_profile = true, profile_visibility = 'everyone' WHERE id = $1`, u.ID); err != nil {
		t.Fatal(err)
	}
	res := e.call("GET", "/v1/users/gated/public-profile", "", nil)
	e.want(res, http.StatusOK, "profile of an unverified user")
	if res.Body["restricted"] != true || res.str("visibility") != "only_me" || res.Body["total_keystrokes"] != nil {
		t.Fatalf("an unverified user's profile should show as private: %s", res.Raw)
	}

	e.want(e.call("POST", "/v1/auth/verify-email", "", map[string]string{"token": linkToken(t, e.mail.last(t, u.Email, "Verify your email"))}), http.StatusOK, "verify")

	e.want(e.call("POST", "/v1/friends/friend/accept", u.Access, nil), http.StatusOK, "accept once verified")
	res = e.call("GET", "/v1/users/gated/public-profile", "", nil)
	e.want(res, http.StatusOK, "public profile once verified")
	if res.Body["restricted"] != false {
		t.Fatalf("a verified public profile should show its stats: %s", res.Raw)
	}
	board = e.call("GET", "/v1/leaderboards/keystrokes?window=alltime", friend.Access, nil)
	if !strings.Contains(board.Raw, `"gated"`) {
		t.Fatalf("global board should list the user once verified: %s", board.Raw)
	}
}

// --- login and signup limits -------------------------------------------------

func TestLoginLocksAfterFiveFailuresAndReportsRetryAfter(t *testing.T) {
	e := newTestEnv(t)
	u := e.signup("lock@example.com", "lock", "right-password")

	for i := 1; i <= ruleLoginFailEmail.limit; i++ {
		res := e.login(u.Email, "wrong-password")
		if res.Status != http.StatusUnauthorized || res.code() != codeInvalidCredentials {
			t.Fatalf("failure %d: want 401 %s, got %d %s", i, codeInvalidCredentials, res.Status, res.Raw)
		}
	}

	// Now even the right password is refused until the window ends.
	blocked := e.login(u.Email, "right-password")
	e.want(blocked, http.StatusTooManyRequests, "login after five failures")
	if blocked.code() != codeRateLimited {
		t.Fatalf("want code %s, got %s", codeRateLimited, blocked.Raw)
	}
	if got := blocked.Header.Get("Retry-After"); got != "900" {
		t.Fatalf("Retry-After should be the 15 minute window in seconds (900), got %q", got)
	}
	if secs, _ := blocked.Body["retry_after_seconds"].(float64); secs != 900 {
		t.Fatalf("retry_after_seconds should be 900, got %v", blocked.Body["retry_after_seconds"])
	}
	if !strings.Contains(blocked.str("error"), "15 minutes") {
		t.Fatalf("message should say how long to wait, got %q", blocked.str("error"))
	}

	// Another account is not affected by this one's failures.
	other := e.signup("other@example.com", "other", "right-password")
	e.want(e.login(other.Email, "right-password"), http.StatusOK, "a different account from the same IP")

	e.clock.advance(15*time.Minute + time.Second)
	e.want(e.login(u.Email, "right-password"), http.StatusOK, "login once the window has passed")
}

func TestLoginFailuresAreClearedBySuccess(t *testing.T) {
	e := newTestEnv(t)
	u := e.signup("clear@example.com", "clear", "right-password")
	for i := 0; i < ruleLoginFailEmail.limit-1; i++ {
		e.login(u.Email, "wrong-password")
	}
	e.want(e.login(u.Email, "right-password"), http.StatusOK, "correct password before the limit")
	for i := 0; i < ruleLoginFailEmail.limit-1; i++ {
		e.want(e.login(u.Email, "wrong-password"), http.StatusUnauthorized, "failures after a success start from zero")
	}
}

func TestLoginUnknownEmailLooksLikeWrongPassword(t *testing.T) {
	e := newTestEnv(t)
	u := e.signup("real@example.com", "real", "right-password")
	wrong := e.login(u.Email, "wrong-password")
	unknown := e.login("ghost@example.com", "wrong-password")
	if wrong.Status != unknown.Status || wrong.Raw != unknown.Raw {
		t.Fatalf("responses differ:\n wrong password: %d %s\n unknown email:  %d %s", wrong.Status, wrong.Raw, unknown.Status, unknown.Raw)
	}
}

func TestLoginPerIPLimit(t *testing.T) {
	e := newTestEnv(t)
	// Different emails each time, so only the per-IP rule can trip.
	for i := 0; i < ruleLoginIP.limit; i++ {
		e.want(e.login("nobody"+string(rune('a'+i))+"@example.com", "whatever-pw"), http.StatusUnauthorized, "attempt within the per-IP limit")
	}
	e.want(e.login("nobodyz@example.com", "whatever-pw"), http.StatusTooManyRequests, "attempt past the per-IP limit")

	e.remote = "198.51.100.99:1234"
	e.want(e.login("nobodyz@example.com", "whatever-pw"), http.StatusUnauthorized, "same request from another IP")
}

func TestSignupPerIPLimitAndValidation(t *testing.T) {
	e := newTestEnv(t)

	// Invalid forms are refused and do not use up attempts.
	bad := []map[string]string{
		{"email": "not-an-email", "username": "okname", "password": "password-one"},
		{"email": "ok@example.com", "username": "no", "password": "password-one"},
		{"email": "ok@example.com", "username": "has space", "password": "password-one"},
		{"email": "ok@example.com", "username": "okname", "password": "short"},
		{"email": "ok@example.com", "username": "okname", "password": strings.Repeat("x", 73)},
	}
	for i := 0; i < 3; i++ {
		for _, body := range bad {
			res := e.call("POST", "/v1/auth/signup", "", body)
			if res.Status != http.StatusBadRequest || res.code() != codeValidation {
				t.Fatalf("signup %v: want 400 %s, got %d %s", body, codeValidation, res.Status, res.Raw)
			}
		}
	}

	names := []string{"one", "two", "three", "four", "five"}
	for _, n := range names {
		e.signup(n+"@example.com", "user_"+n, "password-one")
	}
	limited := e.call("POST", "/v1/auth/signup", "", map[string]any{"email": "six@example.com", "username": "user_six", "password": "password-one", "accept_terms": true})
	e.want(limited, http.StatusTooManyRequests, "6th signup from one IP within the hour")
	if limited.Header.Get("Retry-After") != "3600" {
		t.Fatalf("Retry-After should be 3600, got %q", limited.Header.Get("Retry-After"))
	}

	e.remote = "198.51.100.77:1234"
	dup := e.call("POST", "/v1/auth/signup", "", map[string]any{"email": "ONE@example.com", "username": "someone_else", "password": "password-one", "accept_terms": true})
	if dup.Status != http.StatusConflict || dup.code() != codeConflict {
		t.Fatalf("signup with an email that differs only by letter case: want 409 %s, got %d %s", codeConflict, dup.Status, dup.Raw)
	}
}

// --- change password ---------------------------------------------------------

func TestChangePassword(t *testing.T) {
	e := newTestEnv(t)
	u := e.signup("change@example.com", "changer", "old-password")
	elsewhere := e.login(u.Email, "old-password") // a second browser
	e.want(elsewhere, http.StatusOK, "second session")

	wrong := e.call("POST", "/v1/me/change-password", u.Access, map[string]string{"current_password": "not-it", "new_password": "new-password"})
	if wrong.Status != http.StatusForbidden || wrong.code() != codeWrongPassword {
		t.Fatalf("wrong current password: want 403 %s (never 401), got %d %s", codeWrongPassword, wrong.Status, wrong.Raw)
	}
	e.want(e.call("POST", "/v1/me/change-password", u.Access, map[string]string{"current_password": "old-password", "new_password": "short"}),
		http.StatusBadRequest, "too-short new password")

	waitForNextSecond()
	ok := e.call("POST", "/v1/me/change-password", u.Access, map[string]string{"current_password": "old-password", "new_password": "new-password"})
	e.want(ok, http.StatusOK, "change password")
	newAccess, newRefresh := ok.str("token"), ok.str("refresh_token")
	if newAccess == "" || newRefresh == "" {
		t.Fatalf("change password should return a fresh token pair: %s", ok.Raw)
	}

	e.want(e.call("GET", "/v1/me/settings", newAccess, nil), http.StatusOK, "this browser's fresh access token")
	e.want(e.call("POST", "/v1/auth/refresh", "", map[string]string{"refresh_token": newRefresh}), http.StatusOK, "this browser's fresh refresh token")
	e.want(e.call("GET", "/v1/me/settings", u.Access, nil), http.StatusUnauthorized, "the access token from before the change")
	e.want(e.call("GET", "/v1/me/settings", elsewhere.str("token"), nil), http.StatusUnauthorized, "the other browser's access token")
	e.want(e.call("POST", "/v1/auth/refresh", "", map[string]string{"refresh_token": elsewhere.str("refresh_token")}), http.StatusUnauthorized, "the other browser's refresh token")

	e.want(e.login(u.Email, "old-password"), http.StatusUnauthorized, "old password")
	e.want(e.login(u.Email, "new-password"), http.StatusOK, "new password")
	e.mail.last(t, u.Email, "password was changed")
}

func TestWrongCurrentPasswordIsRateLimitedPerUser(t *testing.T) {
	e := newTestEnv(t)
	u := e.signup("guess@example.com", "guesser", "right-password")
	for i := 0; i < rulePasswordUser.limit; i++ {
		e.want(e.call("POST", "/v1/me/delete-account", u.Access, map[string]string{"password": "nope"}), http.StatusForbidden, "wrong password within the limit")
	}
	limited := e.call("POST", "/v1/me/delete-account", u.Access, map[string]string{"password": "right-password"})
	e.want(limited, http.StatusTooManyRequests, "after five wrong passwords even the right one waits")
	if e.countRows(`SELECT count(*) FROM users WHERE id = $1`, u.ID) != 1 {
		t.Fatal("the account must still exist")
	}
}

// --- change email ------------------------------------------------------------

func TestChangeEmailSwitchesOnlyAfterTheNewAddressConfirms(t *testing.T) {
	e := newTestEnv(t)
	u := e.signup("before@example.com", "mover", "password-one")
	e.verify(u)
	e.signup("taken@example.com", "taken", "password-one")

	wrong := e.call("POST", "/v1/me/change-email", u.Access, map[string]string{"password": "nope", "new_email": "after@example.com"})
	if wrong.Status != http.StatusForbidden || wrong.code() != codeWrongPassword {
		t.Fatalf("wrong password: want 403 %s, got %d %s", codeWrongPassword, wrong.Status, wrong.Raw)
	}
	taken := e.call("POST", "/v1/me/change-email", u.Access, map[string]string{"password": "password-one", "new_email": "Taken@Example.com"})
	if taken.Status != http.StatusConflict || taken.code() != codeConflict {
		t.Fatalf("email in use: want 409 %s, got %d %s", codeConflict, taken.Status, taken.Raw)
	}
	e.want(e.call("POST", "/v1/me/change-email", u.Access, map[string]string{"password": "password-one", "new_email": "nonsense"}),
		http.StatusBadRequest, "invalid new email")
	same := e.call("POST", "/v1/me/change-email", u.Access, map[string]string{"password": "password-one", "new_email": " Before@Example.com "})
	if same.Status != http.StatusBadRequest || same.str("error") != "That is already your email." {
		t.Fatalf("new email equal to the current one (any letter case): want 400 with its own message, got %d %s", same.Status, same.Raw)
	}

	e.want(e.call("POST", "/v1/me/change-email", u.Access, map[string]string{"password": "password-one", "new_email": " After@Example.com "}),
		http.StatusOK, "request the change")
	confirm := e.mail.last(t, "after@example.com", "Confirm your new email")
	e.mail.last(t, "before@example.com", "change of email was requested")
	token := linkToken(t, confirm)
	if !strings.Contains(confirm.Text, "https://app.example/confirm-email-change#token=") {
		t.Fatalf("confirmation should link to the web app:\n%s", confirm.Text)
	}

	// Nothing has changed yet.
	settings := e.call("GET", "/v1/me/settings", u.Access, nil)
	if settings.str("email") != "before@example.com" || settings.str("pending_email") != "after@example.com" {
		t.Fatalf("before confirming, settings should show the old email and the pending one: %s", settings.Raw)
	}
	e.want(e.login("after@example.com", "password-one"), http.StatusUnauthorized, "login with the new email before confirming")

	e.want(e.call("POST", "/v1/auth/confirm-email-change", "", map[string]string{"token": token}), http.StatusOK, "confirm")
	reuse := e.call("POST", "/v1/auth/confirm-email-change", "", map[string]string{"token": token})
	if reuse.Status != http.StatusBadRequest || reuse.code() != codeInvalidToken {
		t.Fatalf("second use of the confirm link: want 400 %s, got %d %s", codeInvalidToken, reuse.Status, reuse.Raw)
	}

	settings = e.call("GET", "/v1/me/settings", u.Access, nil)
	if settings.str("email") != "after@example.com" || settings.Body["pending_email"] != nil || settings.Body["email_verified"] != true {
		t.Fatalf("after confirming: %s", settings.Raw)
	}
	e.want(e.login("after@example.com", "password-one"), http.StatusOK, "login with the new email")
	e.want(e.login("before@example.com", "password-one"), http.StatusUnauthorized, "login with the old email")
	e.mail.last(t, "before@example.com", "email was changed")
}

func TestConfirmEmailChangeFailsIfAddressWasTakenMeanwhile(t *testing.T) {
	e := newTestEnv(t)
	u := e.signup("first@example.com", "first", "password-one")
	e.want(e.call("POST", "/v1/me/change-email", u.Access, map[string]string{"password": "password-one", "new_email": "wanted@example.com"}), http.StatusOK, "request")
	token := linkToken(t, e.mail.last(t, "wanted@example.com", "Confirm your new email"))

	e.signup("wanted@example.com", "quicker", "password-one") // someone registers the address first

	res := e.call("POST", "/v1/auth/confirm-email-change", "", map[string]string{"token": token})
	if res.Status != http.StatusConflict || res.code() != codeConflict {
		t.Fatalf("want 409 %s, got %d %s", codeConflict, res.Status, res.Raw)
	}
	if got := e.call("GET", "/v1/me/settings", u.Access, nil).str("email"); got != "first@example.com" {
		t.Fatalf("email must be unchanged, got %q", got)
	}
}

func TestChangeEmailTokenExpires(t *testing.T) {
	e := newTestEnv(t)
	u := e.signup("stay@example.com", "stay", "password-one")
	token, err := createEmailToken(context.Background(), e.srv.DB, u.ID, purposeChangeEmail, "late@example.com", -time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	res := e.call("POST", "/v1/auth/confirm-email-change", "", map[string]string{"token": token})
	if res.Status != http.StatusBadRequest || res.code() != codeInvalidToken {
		t.Fatalf("expired confirm link: want 400 %s, got %d %s", codeInvalidToken, res.Status, res.Raw)
	}
	settings := e.call("GET", "/v1/me/settings", u.Access, nil)
	if settings.str("email") != "stay@example.com" || settings.Body["pending_email"] != nil {
		t.Fatalf("an expired link changes nothing and is not shown as pending: %s", settings.Raw)
	}
}

// --- delete account ----------------------------------------------------------

func TestDeleteAccountRemovesEverything(t *testing.T) {
	e := newTestEnv(t)
	u := e.signup("gone@example.com", "gone", "password-one")
	e.verify(u)
	keeper := e.signup("keeper@example.com", "keeper", "password-one")
	e.verify(keeper)

	// One row in every table that belongs to the user.
	dev := e.call("POST", "/v1/agent/register-device", u.Access, map[string]string{"name": "laptop", "platform": "darwin"})
	e.want(dev, http.StatusCreated, "register device")
	now := time.Now().Unix()
	ingest := e.call("POST", "/v1/ingest/batch", dev.str("device_token"), []map[string]any{
		{"bucket_start_ts": now - now%60, "app_name": "Editor", "keystrokes": 42, "backspaces": 1, "mouse_clicks": 3, "mouse_distance_px": 10},
	})
	e.want(ingest, http.StatusOK, "ingest")
	e.want(e.call("POST", "/v1/friends/request", u.Access, map[string]string{"username": "keeper"}), http.StatusCreated, "outgoing friend request")
	e.want(e.call("POST", "/v1/friends/keeper/decline", u.Access, nil), http.StatusOK, "cancel it")
	e.want(e.call("POST", "/v1/friends/request", keeper.Access, map[string]string{"username": "gone"}), http.StatusCreated, "incoming friend request")
	e.want(e.call("POST", "/v1/friends/keeper/accept", u.Access, nil), http.StatusOK, "accept it")
	e.want(e.call("POST", "/v1/auth/forgot-password", "", map[string]string{"email": u.Email}), http.StatusOK, "an unused emailed link")

	tables := map[string]string{
		"devices":          `SELECT count(*) FROM devices WHERE user_id = $1`,
		"activity_buckets": `SELECT count(*) FROM activity_buckets WHERE user_id = $1`,
		"daily_rollups":    `SELECT count(*) FROM daily_rollups WHERE user_id = $1`,
		"streaks":          `SELECT count(*) FROM streaks WHERE user_id = $1`,
		"refresh_tokens":   `SELECT count(*) FROM refresh_tokens WHERE user_id = $1`,
		"friendships":      `SELECT count(*) FROM friendships WHERE requester_id = $1 OR addressee_id = $1`,
		"email_tokens":     `SELECT count(*) FROM email_tokens WHERE user_id = $1`,
		"users":            `SELECT count(*) FROM users WHERE id = $1`,
	}
	for name, q := range tables {
		if e.countRows(q, u.ID) == 0 {
			t.Fatalf("test setup: expected at least one row in %s before deleting", name)
		}
	}

	wrong := e.call("POST", "/v1/me/delete-account", u.Access, map[string]string{"password": "nope"})
	if wrong.Status != http.StatusForbidden || wrong.code() != codeWrongPassword {
		t.Fatalf("wrong password: want 403 %s, got %d %s", codeWrongPassword, wrong.Status, wrong.Raw)
	}
	e.want(e.call("POST", "/v1/me/delete-account", u.Access, map[string]string{"password": "password-one"}), http.StatusOK, "delete account")

	for name, q := range tables {
		if n := e.countRows(q, u.ID); n != 0 {
			t.Errorf("%s still has %d row(s) for the deleted user", name, n)
		}
	}
	if e.countRows(`SELECT count(*) FROM users WHERE id = $1`, keeper.ID) != 1 {
		t.Fatal("another user's account must be untouched")
	}

	after := e.call("GET", "/v1/me/settings", u.Access, nil)
	e.want(after, http.StatusUnauthorized, "the deleted account's access token")
	e.want(e.call("POST", "/v1/ingest/batch", dev.str("device_token"), []any{}), http.StatusUnauthorized, "the deleted account's device token")
	e.want(e.login(u.Email, "password-one"), http.StatusUnauthorized, "login to the deleted account")
	e.mail.last(t, u.Email, "account was deleted")

	// The address and username are free again.
	e.remote = "198.51.100.50:1"
	e.signup("gone@example.com", "gone", "password-two")
}

// --- devices -----------------------------------------------------------------

func TestDevicesListAndRemove(t *testing.T) {
	e := newTestEnv(t)
	u := e.signup("devices@example.com", "devices", "password-one")
	other := e.signup("stranger@example.com", "stranger", "password-one")

	a := e.call("POST", "/v1/agent/register-device", u.Access, map[string]string{"name": "laptop", "platform": "darwin"})
	b := e.call("POST", "/v1/agent/register-device", u.Access, map[string]string{"name": "desktop", "platform": "win32"})
	e.want(a, http.StatusCreated, "register laptop")
	e.want(b, http.StatusCreated, "register desktop")
	now := time.Now().Unix()
	bucket := []map[string]any{{"bucket_start_ts": now - now%60, "app_name": "Editor", "keystrokes": 5, "backspaces": 0, "mouse_clicks": 0, "mouse_distance_px": 0}}
	e.want(e.call("POST", "/v1/ingest/batch", a.str("device_token"), bucket), http.StatusOK, "laptop uploads")

	list := e.call("GET", "/v1/me/devices", u.Access, nil)
	e.want(list, http.StatusOK, "list devices")
	if !strings.Contains(list.Raw, `"laptop"`) || !strings.Contains(list.Raw, `"desktop"`) {
		t.Fatalf("both devices should be listed: %s", list.Raw)
	}
	if strings.Contains(list.Raw, "device_token") {
		t.Fatalf("the list must never include device tokens: %s", list.Raw)
	}

	laptopID := int64(a.Body["device_id"].(float64))
	path := "/v1/me/devices/" + itoa(laptopID)
	e.want(e.call("DELETE", path, other.Access, nil), http.StatusNotFound, "another user removing this device")
	e.want(e.call("DELETE", path, u.Access, nil), http.StatusOK, "remove laptop")
	e.want(e.call("DELETE", path, u.Access, nil), http.StatusNotFound, "remove it again")

	list = e.call("GET", "/v1/me/devices", u.Access, nil)
	if strings.Contains(list.Raw, `"laptop"`) || !strings.Contains(list.Raw, `"desktop"`) {
		t.Fatalf("only the desktop should remain listed: %s", list.Raw)
	}
	e.want(e.call("POST", "/v1/ingest/batch", a.str("device_token"), []any{}), http.StatusUnauthorized, "removed device's token")
	e.want(e.call("POST", "/v1/ingest/batch", b.str("device_token"), []any{}), http.StatusOK, "the other device's token")

	// History uploaded by the removed device is kept.
	if e.countRows(`SELECT count(*) FROM activity_buckets WHERE device_id = $1`, laptopID) != 1 {
		t.Fatal("removing a device must keep what it already uploaded")
	}
}

func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	var digits []byte
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}

// --- stored secrets ----------------------------------------------------------

func TestEmailTokensAreStoredHashed(t *testing.T) {
	e := newTestEnv(t)
	u := e.signup("hashed@example.com", "hashed", "password-one")
	raw := linkToken(t, e.mail.last(t, u.Email, "Verify your email"))
	if e.countRows(`SELECT count(*) FROM email_tokens WHERE token_hash = $1`, raw) != 0 {
		t.Fatal("the raw token from the link must not be what is stored")
	}
	if e.countRows(`SELECT count(*) FROM email_tokens WHERE token_hash = $1`, hashToken(raw)) != 1 {
		t.Fatal("the stored value should be the SHA-256 hash of the token")
	}
}

// --- waiting links are cancelled by account changes --------------------------

func TestChangePasswordCancelsWaitingResetAndEmailChangeLinks(t *testing.T) {
	e := newTestEnv(t)
	u := e.signup("waiting@example.com", "waiting", "old-password")
	e.call("POST", "/v1/auth/forgot-password", "", map[string]string{"email": u.Email})
	resetToken := linkToken(t, e.mail.last(t, u.Email, "Reset your Kikho password"))
	e.want(e.call("POST", "/v1/me/change-email", u.Access, map[string]string{"password": "old-password", "new_email": "elsewhere@example.com"}), http.StatusOK, "start email change")
	changeToken := linkToken(t, e.mail.last(t, "elsewhere@example.com", "Confirm your new email"))

	res := e.call("POST", "/v1/me/change-password", u.Access, map[string]string{"current_password": "old-password", "new_password": "new-password"})
	e.want(res, http.StatusOK, "change password")

	reset := e.call("POST", "/v1/auth/reset-password", "", map[string]string{"token": resetToken, "new_password": "sneaky-password"})
	if reset.Status != http.StatusBadRequest || reset.code() != codeInvalidToken {
		t.Fatalf("reset link from before the password change: want 400 %s, got %d %s", codeInvalidToken, reset.Status, reset.Raw)
	}
	confirm := e.call("POST", "/v1/auth/confirm-email-change", "", map[string]string{"token": changeToken})
	if confirm.Status != http.StatusBadRequest || confirm.code() != codeInvalidToken {
		t.Fatalf("email-change link from before the password change: want 400 %s, got %d %s", codeInvalidToken, confirm.Status, confirm.Raw)
	}
	e.want(e.login(u.Email, "new-password"), http.StatusOK, "the changed password still works")
	if got := e.call("GET", "/v1/me/settings", res.str("token"), nil); got.str("email") != u.Email || got.Body["pending_email"] != nil {
		t.Fatalf("email must be unchanged and nothing pending: %s", got.Raw)
	}
}

func TestResetPasswordCancelsPendingEmailChange(t *testing.T) {
	e := newTestEnv(t)
	u := e.signup("victim@example.com", "victim", "old-password")
	// Someone who knows the password starts moving the account to their address.
	e.want(e.call("POST", "/v1/me/change-email", u.Access, map[string]string{"password": "old-password", "new_email": "attacker@example.com"}), http.StatusOK, "start email change")
	changeToken := linkToken(t, e.mail.last(t, "attacker@example.com", "Confirm your new email"))

	// The owner resets the password.
	e.call("POST", "/v1/auth/forgot-password", "", map[string]string{"email": u.Email})
	resetToken := linkToken(t, e.mail.last(t, u.Email, "Reset your Kikho password"))
	e.want(e.call("POST", "/v1/auth/reset-password", "", map[string]string{"token": resetToken, "new_password": "new-password"}), http.StatusOK, "reset")

	confirm := e.call("POST", "/v1/auth/confirm-email-change", "", map[string]string{"token": changeToken})
	if confirm.Status != http.StatusBadRequest || confirm.code() != codeInvalidToken {
		t.Fatalf("email-change link from before the reset: want 400 %s, got %d %s", codeInvalidToken, confirm.Status, confirm.Raw)
	}
	e.want(e.login(u.Email, "new-password"), http.StatusOK, "the owner keeps the account under the original email")
}

func TestConfirmEmailChangeCancelsLinksSentToTheOldAddress(t *testing.T) {
	e := newTestEnv(t)
	u := e.signup("old@example.com", "mover2", "password-one")
	verifyToken := linkToken(t, e.mail.last(t, u.Email, "Verify your email"))
	e.call("POST", "/v1/auth/forgot-password", "", map[string]string{"email": u.Email})
	resetToken := linkToken(t, e.mail.last(t, u.Email, "Reset your Kikho password"))

	e.want(e.call("POST", "/v1/me/change-email", u.Access, map[string]string{"password": "password-one", "new_email": "new@example.com"}), http.StatusOK, "start email change")
	changeToken := linkToken(t, e.mail.last(t, "new@example.com", "Confirm your new email"))
	e.want(e.call("POST", "/v1/auth/confirm-email-change", "", map[string]string{"token": changeToken}), http.StatusOK, "confirm")

	for name, try := range map[string]func() apiResult{
		"reset link sent to the old address": func() apiResult {
			return e.call("POST", "/v1/auth/reset-password", "", map[string]string{"token": resetToken, "new_password": "sneaky-password"})
		},
		"verify link sent to the old address": func() apiResult {
			return e.call("POST", "/v1/auth/verify-email", "", map[string]string{"token": verifyToken})
		},
	} {
		res := try()
		if res.Status != http.StatusBadRequest || res.code() != codeInvalidToken {
			t.Fatalf("%s: want 400 %s, got %d %s", name, codeInvalidToken, res.Status, res.Raw)
		}
	}
	e.want(e.login("new@example.com", "password-one"), http.StatusOK, "password unchanged by the cancelled reset link")
}

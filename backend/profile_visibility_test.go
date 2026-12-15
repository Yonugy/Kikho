package main

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Profile visibility (2026-12, migration 00005): everyone / friends /
// only_me, and what each kind of visitor sees on /u/username.

func TestNewAccountsStartAsFriendsOnly(t *testing.T) {
	e := newTestEnv(t)
	u := e.signup("new@example.com", "newbie", "password-one")
	res := e.call("GET", "/v1/me/settings", u.Access, nil)
	e.want(res, http.StatusOK, "settings")
	if res.str("profile_visibility") != "friends" || res.Body["public_profile"] != false {
		t.Fatalf("a new account should start as friends only: %s", res.Raw)
	}
}

func TestProfileVisibilityForEachViewer(t *testing.T) {
	e := newTestEnv(t)
	owner := e.signup("owner@example.com", "owner", "password-one")
	stranger := e.signup("stranger@example.com", "stranger", "password-one")
	sentTo := e.signup("sentto@example.com", "sentto", "password-one")    // owner sent them a request, not accepted
	askedBy := e.signup("askedby@example.com", "askedby", "password-one") // they sent owner a request, not accepted
	friend := e.signup("friend@example.com", "friend", "password-one")    // accepted friend
	for _, u := range []testUser{owner, stranger, sentTo, askedBy, friend} {
		e.verify(u)
	}
	today := time.Now().UTC().Format("2006-01-02")
	if _, err := e.srv.DB.Exec(`INSERT INTO daily_rollups (user_id, date, total_keystrokes) VALUES ($1, $2, 1234)`, owner.ID, today); err != nil {
		t.Fatal(err)
	}
	e.want(e.call("POST", "/v1/friends/request", owner.Access, map[string]string{"username": "sentto"}), http.StatusCreated, "owner asks sentto")
	e.want(e.call("POST", "/v1/friends/request", askedBy.Access, map[string]string{"username": "owner"}), http.StatusCreated, "askedby asks owner")
	e.want(e.call("POST", "/v1/friends/request", owner.Access, map[string]string{"username": "friend"}), http.StatusCreated, "owner asks friend")
	e.want(e.call("POST", "/v1/friends/owner/accept", friend.Access, nil), http.StatusOK, "friend accepts")

	viewers := []struct {
		name  string
		token string
	}{
		{"signed out", ""},
		{"stranger", stranger.Access},
		{"request sent to them", sentTo.Access},
		{"request sent by them", askedBy.Access},
		{"friend", friend.Access},
		{"owner", owner.Access},
	}
	// Which viewers see the stats, per setting.
	sees := map[string]map[string]bool{
		"everyone": {"signed out": true, "stranger": true, "request sent to them": true, "request sent by them": true, "friend": true, "owner": true},
		"friends":  {"friend": true, "owner": true},
		"only_me":  {"owner": true},
	}

	for _, setting := range []string{"everyone", "friends", "only_me"} {
		res := e.call("PATCH", "/v1/me/settings", owner.Access, map[string]string{"profile_visibility": setting})
		e.want(res, http.StatusOK, "set "+setting)
		if res.str("profile_visibility") != setting || res.Body["public_profile"] != (setting == "everyone") {
			t.Fatalf("settings after choosing %s: %s", setting, res.Raw)
		}
		for _, v := range viewers {
			res := e.call("GET", "/v1/users/owner/public-profile", v.token, nil)
			e.want(res, http.StatusOK, setting+" viewed by "+v.name)
			if res.str("username") != "owner" || res.str("member_since") != today || res.str("visibility") != setting {
				t.Errorf("%s viewed by %s: missing username, join date or visibility: %s", setting, v.name, res.Raw)
			}
			if sees[setting][v.name] {
				if res.Body["restricted"] != false || res.Body["total_keystrokes"] != float64(1234) {
					t.Errorf("%s viewed by %s: want the full profile, got %s", setting, v.name, res.Raw)
				}
			} else {
				if res.Body["restricted"] != true || res.Body["total_keystrokes"] != nil || res.Body["activity"] != nil {
					t.Errorf("%s viewed by %s: want only username and join date, got %s", setting, v.name, res.Raw)
				}
			}
		}
	}
}

func TestProfileUnknownUsernameIs404(t *testing.T) {
	e := newTestEnv(t)
	e.want(e.call("GET", "/v1/users/nobody/public-profile", "", nil), http.StatusNotFound, "unknown username")
}

func TestUnverifiedOwnerShowsAsPrivateButSeesOwnProfile(t *testing.T) {
	e := newTestEnv(t)
	owner := e.signup("unv@example.com", "unv", "password-one")
	viewer := e.signup("viewer@example.com", "viewer", "password-one")
	e.verify(viewer)
	if _, err := e.srv.DB.Exec(`UPDATE users SET profile_visibility = 'everyone', public_profile = true WHERE id = $1`, owner.ID); err != nil {
		t.Fatal(err)
	}
	res := e.call("GET", "/v1/users/unv/public-profile", viewer.Access, nil)
	e.want(res, http.StatusOK, "unverified owner seen by someone else")
	if res.Body["restricted"] != true || res.str("visibility") != "only_me" {
		t.Fatalf("an unverified owner should show as private: %s", res.Raw)
	}
	res = e.call("GET", "/v1/users/unv/public-profile", owner.Access, nil)
	e.want(res, http.StatusOK, "unverified owner seeing their own page")
	if res.Body["restricted"] != false {
		t.Fatalf("the owner should always see their own profile: %s", res.Raw)
	}
}

// A bad, expired or ended token on the profile page means "signed out",
// never 401 (the website signs you out on any 401).
func TestProfileBadTokenIsTreatedAsSignedOut(t *testing.T) {
	e := newTestEnv(t)
	owner := e.signup("o@example.com", "o_user", "password-one")
	friend := e.signup("f@example.com", "f_user", "password-one")
	e.verify(owner)
	e.verify(friend)
	e.want(e.call("POST", "/v1/friends/request", owner.Access, map[string]string{"username": "f_user"}), http.StatusCreated, "request")
	e.want(e.call("POST", "/v1/friends/o_user/accept", friend.Access, nil), http.StatusOK, "accept")
	// New accounts are friends only, so the friend sees it and others don't.
	res := e.call("GET", "/v1/users/o_user/public-profile", friend.Access, nil)
	if res.Status != http.StatusOK || res.Body["restricted"] != false {
		t.Fatalf("friend with a good token: %d %s", res.Status, res.Raw)
	}

	sign := func(secret []byte, claims jwt.MapClaims) string {
		s, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(secret)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	now := time.Now()
	bad := map[string]string{
		"garbage":      "not-a-token",
		"wrong secret": sign([]byte("other-secret"), jwt.MapClaims{"sub": friend.ID, "iat": now.Unix(), "exp": now.Add(time.Hour).Unix()}),
		"expired":      sign(e.srv.JWTSecret, jwt.MapClaims{"sub": friend.ID, "iat": now.Add(-2 * time.Hour).Unix(), "exp": now.Add(-time.Hour).Unix()}),
		"deleted user": sign(e.srv.JWTSecret, jwt.MapClaims{"sub": 999999, "iat": now.Unix(), "exp": now.Add(time.Hour).Unix()}),
	}
	for name, tok := range bad {
		res := e.call("GET", "/v1/users/o_user/public-profile", tok, nil)
		if res.Status != http.StatusOK || res.Body["restricted"] != true {
			t.Errorf("%s token: want 200 restricted, got %d %s", name, res.Status, res.Raw)
		}
	}

	// Signed out everywhere (password change etc.): the old token no
	// longer counts as the friend either.
	if _, err := e.srv.DB.Exec(`UPDATE users SET sessions_valid_after = now() + interval '1 hour' WHERE id = $1`, friend.ID); err != nil {
		t.Fatal(err)
	}
	res = e.call("GET", "/v1/users/o_user/public-profile", friend.Access, nil)
	if res.Status != http.StatusOK || res.Body["restricted"] != true {
		t.Errorf("ended session: want 200 restricted, got %d %s", res.Status, res.Raw)
	}
}

func TestPatchProfileVisibilityRules(t *testing.T) {
	e := newTestEnv(t)
	u := e.signup("p@example.com", "p_user", "password-one")

	bad := func(body any, what string) {
		t.Helper()
		res := e.call("PATCH", "/v1/me/settings", u.Access, body)
		if res.Status != http.StatusBadRequest || res.code() != codeValidation {
			t.Errorf("%s: want 400 %s, got %d %s", what, codeValidation, res.Status, res.Raw)
		}
	}
	bad(map[string]any{}, "empty body")
	bad(map[string]any{"profile_visibility": "public"}, "unknown choice")
	bad(map[string]any{"profile_visibility": ""}, "empty choice")
	bad(map[string]any{"profile_visibility": "friends", "public_profile": true}, "both fields")

	// Unverified: only "only me" is allowed.
	for _, v := range []string{"everyone", "friends"} {
		res := e.call("PATCH", "/v1/me/settings", u.Access, map[string]string{"profile_visibility": v})
		if res.Status != http.StatusForbidden || res.code() != codeEmailNotVerified {
			t.Errorf("unverified choosing %s: want 403 %s, got %d %s", v, codeEmailNotVerified, res.Status, res.Raw)
		}
	}
	res := e.call("PATCH", "/v1/me/settings", u.Access, map[string]string{"profile_visibility": "only_me"})
	e.want(res, http.StatusOK, "unverified choosing only me")
	if res.str("profile_visibility") != "only_me" {
		t.Fatalf("want only_me: %s", res.Raw)
	}

	// The old on/off switch still works for older clients.
	e.verify(u)
	res = e.call("PATCH", "/v1/me/settings", u.Access, map[string]bool{"public_profile": true})
	e.want(res, http.StatusOK, "public_profile true")
	if res.str("profile_visibility") != "everyone" || res.Body["public_profile"] != true {
		t.Fatalf("public_profile true should mean everyone: %s", res.Raw)
	}
	res = e.call("PATCH", "/v1/me/settings", u.Access, map[string]bool{"public_profile": false})
	e.want(res, http.StatusOK, "public_profile false")
	if res.str("profile_visibility") != "only_me" || res.Body["public_profile"] != false {
		t.Fatalf("public_profile false should mean only me: %s", res.Raw)
	}
}

// public_profile in the friends list and on the leaderboards stays true
// only for "everyone".
func TestPublicProfileFlagFollowsVisibility(t *testing.T) {
	e := newTestEnv(t)
	a := e.signup("a@example.com", "a_user", "password-one")
	b := e.signup("b@example.com", "b_user", "password-one")
	e.verify(a)
	e.verify(b)
	e.want(e.call("POST", "/v1/friends/request", a.Access, map[string]string{"username": "b_user"}), http.StatusCreated, "request")
	e.want(e.call("POST", "/v1/friends/a_user/accept", b.Access, nil), http.StatusOK, "accept")

	for _, c := range []struct {
		setting string
		want    string
	}{{"friends", `"public_profile":false`}, {"everyone", `"public_profile":true`}, {"only_me", `"public_profile":false`}} {
		e.want(e.call("PATCH", "/v1/me/settings", b.Access, map[string]string{"profile_visibility": c.setting}), http.StatusOK, "set "+c.setting)
		res := e.call("GET", "/v1/friends", a.Access, nil)
		e.want(res, http.StatusOK, "friends list")
		if !strings.Contains(res.Raw, `{"username":"b_user",`+c.want+`}`) {
			t.Errorf("%s: friends list should show %s for b_user: %s", c.setting, c.want, res.Raw)
		}
	}
}

// The live database is at version 4 when migration 5 ships. Public
// profiles become "everyone", private ones "only_me", and accounts made
// after it start as "friends".
func TestMigrationFiveOnADatabaseAtVersionFour(t *testing.T) {
	db := openTestDB(t)
	wipeDB(t, db)
	ctx := context.Background()

	p, err := newMigrator(db)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.UpTo(ctx, 4); err != nil {
		t.Fatalf("migrating to version 4: %v", err)
	}
	if hasColumn(t, db, "users", "profile_visibility") {
		t.Fatal("version 4 should not have profile_visibility yet")
	}
	if _, err := db.Exec(`INSERT INTO users (email, username, password_hash, email_verified_at, public_profile) VALUES
		('pub@example.com', 'pub_user', 'x', now(), true),
		('priv@example.com', 'priv_user', 'x', now(), false)`); err != nil {
		t.Fatal(err)
	}

	if err := Migrate(ctx, db); err != nil {
		t.Fatalf("applying migration 5: %v", err)
	}
	if got := appliedVersions(t, db); !sameVersions(got, allVersions) {
		t.Fatalf("want %v, got %v", allVersions, got)
	}
	check := func(username, want string, wantPublic bool) {
		t.Helper()
		var vis string
		var public bool
		if err := db.QueryRow(`SELECT profile_visibility, public_profile FROM users WHERE username = $1`, username).Scan(&vis, &public); err != nil {
			t.Fatal(err)
		}
		if vis != want || public != wantPublic {
			t.Errorf("%s: want %s/%v, got %s/%v", username, want, wantPublic, vis, public)
		}
	}
	check("pub_user", "everyone", true)
	check("priv_user", "only_me", false)
	if _, err := db.Exec(`INSERT INTO users (email, username, password_hash) VALUES ('later@example.com', 'later_user', 'x')`); err != nil {
		t.Fatal(err)
	}
	check("later_user", "friends", false)
	if _, err := db.Exec(`UPDATE users SET profile_visibility = 'public' WHERE username = 'later_user'`); err == nil {
		t.Error("the database should refuse an unknown visibility")
	}

	if _, err := p.DownTo(ctx, 4); err != nil {
		t.Fatalf("rolling back to version 4: %v", err)
	}
	if hasColumn(t, db, "users", "profile_visibility") {
		t.Fatal("rolling back should remove profile_visibility")
	}
	check2 := func(username string, wantPublic bool) {
		var public bool
		if err := db.QueryRow(`SELECT public_profile FROM users WHERE username = $1`, username).Scan(&public); err != nil {
			t.Fatal(err)
		}
		if public != wantPublic {
			t.Errorf("after rollback %s public_profile: want %v, got %v", username, wantPublic, public)
		}
	}
	check2("pub_user", true)
	check2("priv_user", false)
}

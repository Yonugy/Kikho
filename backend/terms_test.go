package main

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

// Signup must record that the Terms of Use and Privacy Policy were
// accepted (terms.go, migration 00003).

func TestSignupWithoutAcceptingTermsIsRefused(t *testing.T) {
	e := newTestEnv(t)
	bodies := []map[string]any{
		// What KeyCount 0.2.x and the Python agent send: no flag at all.
		{"email": "old.agent@example.com", "username": "old_agent", "password": "password-one"},
		{"email": "old.agent@example.com", "username": "old_agent", "password": "password-one", "accept_terms": false},
	}
	// More refusals than the signup limit (5 an hour): a refused form must
	// not use up attempts.
	for i := 0; i < 4; i++ {
		for _, body := range bodies {
			res := e.call("POST", "/v1/auth/signup", "", body)
			if res.Status != http.StatusBadRequest || res.code() != codeTermsNotAccepted {
				t.Fatalf("signup %v: want 400 %s, got %d %s", body, codeTermsNotAccepted, res.Status, res.Raw)
			}
			msg := res.str("error")
			if !strings.Contains(msg, "Terms of Use") || !strings.Contains(msg, "https://app.example/login") {
				t.Fatalf("the message should say what to accept and where to sign up instead, got %q", msg)
			}
		}
	}

	var n int
	if err := e.srv.DB.QueryRow(`SELECT count(*) FROM users WHERE email = 'old.agent@example.com'`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("no account may be created without accepting, count=%d err=%v", n, err)
	}

	// Same details with the box ticked: created, and the limit was not used up.
	u := e.signup("old.agent@example.com", "old_agent", "password-one")
	if u.ID == 0 {
		t.Fatal("signup with accept_terms should succeed")
	}
}

func TestSignupRecordsWhenAndWhichTermsWereAccepted(t *testing.T) {
	e := newTestEnv(t)
	before := time.Now().Add(-time.Minute)
	u := e.signup("terms@example.com", "terms_user", "password-one")

	var acceptedAt time.Time
	var version string
	if err := e.srv.DB.QueryRow(`SELECT terms_accepted_at, terms_version FROM users WHERE id = $1`, u.ID).Scan(&acceptedAt, &version); err != nil {
		t.Fatal(err)
	}
	if acceptedAt.Before(before) || acceptedAt.After(time.Now().Add(time.Minute)) {
		t.Errorf("terms_accepted_at should be the signup time, got %v", acceptedAt)
	}
	if version != TermsVersion {
		t.Errorf("terms_version: want %q, got %q", TermsVersion, version)
	}

	// Signing in never asks about the terms.
	res := e.call("POST", "/v1/auth/login", "", map[string]string{"email": u.Email, "password": u.Password})
	e.want(res, http.StatusOK, "login")
}

func TestUsersFromBeforeTheTermsAreNotBlocked(t *testing.T) {
	e := newTestEnv(t)
	u := e.signup("before@example.com", "before_terms", "password-one")
	// As if the account existed before migration 00003.
	if _, err := e.srv.DB.Exec(`UPDATE users SET terms_accepted_at = NULL, terms_version = NULL WHERE id = $1`, u.ID); err != nil {
		t.Fatal(err)
	}
	res := e.call("POST", "/v1/auth/login", "", map[string]string{"email": u.Email, "password": u.Password})
	e.want(res, http.StatusOK, "login of a user who never accepted the terms")
	res = e.call("GET", "/v1/me/settings", res.str("token"), nil)
	e.want(res, http.StatusOK, "settings of a user who never accepted the terms")
}

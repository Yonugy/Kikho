package main

import (
	"net/http/httptest"
	"testing"
	"time"
)

// These tests need no database.

type fakeClock struct{ t time.Time }

func (c *fakeClock) now() time.Time          { return c.t }
func (c *fakeClock) advance(d time.Duration) { c.t = c.t.Add(d) }

func newTestLimiter() (*attemptLimiter, *fakeClock) {
	clock := &fakeClock{t: time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC)}
	l := newAttemptLimiter()
	l.now = clock.now
	return l, clock
}

func TestLimiterAllowsUpToLimitThenBlocks(t *testing.T) {
	l, _ := newTestLimiter()
	rule := limitRule{3, time.Hour}
	for i := 1; i <= 3; i++ {
		if ok, _ := l.allow("k", rule); !ok {
			t.Fatalf("attempt %d should be allowed", i)
		}
	}
	ok, wait := l.allow("k", rule)
	if ok {
		t.Fatal("attempt 4 should be blocked")
	}
	if wait != time.Hour {
		t.Fatalf("retry-after should be the full window when no time has passed, got %v", wait)
	}
}

func TestLimiterRetryAfterShrinksAndWindowResets(t *testing.T) {
	l, clock := newTestLimiter()
	rule := limitRule{1, 10 * time.Minute}
	l.allow("k", rule)

	clock.advance(4 * time.Minute)
	ok, wait := l.allow("k", rule)
	if ok || wait != 6*time.Minute {
		t.Fatalf("after 4 of 10 minutes: want blocked with 6m left, got ok=%v wait=%v", ok, wait)
	}

	clock.advance(6 * time.Minute) // exactly the end of the window
	if ok, _ := l.allow("k", rule); !ok {
		t.Fatal("a new window should start once the old one ends")
	}
}

func TestLimiterKeysAreIndependent(t *testing.T) {
	l, _ := newTestLimiter()
	rule := limitRule{1, time.Hour}
	l.allow("login-ip:1.1.1.1", rule)
	if ok, _ := l.allow("login-ip:1.1.1.1", rule); ok {
		t.Fatal("same IP should be blocked")
	}
	if ok, _ := l.allow("login-ip:2.2.2.2", rule); !ok {
		t.Fatal("another IP must not be affected")
	}
	if ok, _ := l.allow("login-fail:a@example.com", rule); !ok {
		t.Fatal("a per-email key must not be affected by a per-IP key")
	}
}

func TestLimiterBlockedDoesNotCountAndClearResets(t *testing.T) {
	l, _ := newTestLimiter()
	rule := limitRule{2, time.Hour}
	for i := 0; i < 10; i++ {
		if blocked, _ := l.blocked("k", rule); blocked {
			t.Fatal("checking must not count as an attempt")
		}
	}
	l.record("k", rule)
	l.record("k", rule)
	if blocked, _ := l.blocked("k", rule); !blocked {
		t.Fatal("two recorded failures should block at a limit of 2")
	}
	l.clear("k")
	if blocked, _ := l.blocked("k", rule); blocked {
		t.Fatal("clear should forget the failures")
	}
}

func TestLimiterSweepRemovesExpired(t *testing.T) {
	l, clock := newTestLimiter()
	l.record("old", limitRule{1, time.Minute})
	l.record("new", limitRule{1, time.Hour})
	clock.advance(2 * time.Minute)
	l.mu.Lock()
	l.sweepLocked(clock.now())
	_, hasOld := l.windows["old"]
	_, hasNew := l.windows["new"]
	l.mu.Unlock()
	if hasOld || !hasNew {
		t.Fatalf("sweep should drop only expired entries, old=%v new=%v", hasOld, hasNew)
	}
}

func TestHumanWait(t *testing.T) {
	cases := map[int]string{1: "1 second", 45: "45 seconds", 60: "1 minute", 61: "2 minutes", 900: "15 minutes"}
	for seconds, want := range cases {
		if got := humanWait(seconds); got != want {
			t.Errorf("humanWait(%d) = %q, want %q", seconds, got, want)
		}
	}
}

func TestClientIP(t *testing.T) {
	cases := []struct {
		name   string
		remote string
		xff    []string
		hops   int
		want   string
	}{
		{"hops 0 ignores the header", "10.0.0.5:4000", []string{"6.6.6.6"}, 0, "10.0.0.5"},
		// The shape seen on Render on 2026-11-19: visitor, Cloudflare edge,
		// Render internal address, with the connection from [::1].
		{"render shape, three hops", "[::1]:4000", []string{"203.0.113.7, 172.70.189.47, 10.27.20.230"}, 3, "203.0.113.7"},
		{"render, faked entries in front are ignored", "[::1]:4000", []string{"1.2.3.4, 6.6.6.6, 203.0.113.7, 172.70.189.47, 10.27.20.230"}, 3, "203.0.113.7"},
		{"render, faked header sent as a separate line", "[::1]:4000", []string{"1.2.3.4", "203.0.113.7, 172.70.189.47, 10.27.20.230"}, 3, "203.0.113.7"},
		{"one hop takes the last entry", "[::1]:4000", []string{"6.6.6.6, 203.0.113.7"}, 1, "203.0.113.7"},
		{"two trusted proxies", "10.0.0.5:4000", []string{"6.6.6.6, 203.0.113.7, 104.22.17.40"}, 2, "203.0.113.7"},
		{"chain too short falls back to the connection", "10.0.0.5:4000", []string{"104.22.17.40"}, 2, "10.0.0.5"},
		{"no header falls back to the connection", "10.0.0.5:4000", nil, 1, "10.0.0.5"},
		{"garbage in the chosen slot falls back", "10.0.0.5:4000", []string{"6.6.6.6, not-an-ip"}, 1, "10.0.0.5"},
		{"ipv6 is grouped by /64", "[::1]:4000", []string{"2001:db8:1:2:aaaa:bbbb:cccc:dddd"}, 1, "2001:db8:1:2::/64"},
		{"ipv6 connection address", "[2001:db8::1]:4000", nil, 0, "2001:db8::/64"},
	}
	for _, c := range cases {
		r := httptest.NewRequest("POST", "/v1/auth/login", nil)
		r.RemoteAddr = c.remote
		for _, v := range c.xff {
			r.Header.Add("X-Forwarded-For", v)
		}
		if got := clientIPFromRequest(r, c.hops); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestCredentialRules(t *testing.T) {
	if got := normalizeEmail("  Me@Example.COM "); got != "me@example.com" {
		t.Errorf("normalizeEmail: got %q", got)
	}
	for _, good := range []string{"a@b.co", "first.last+tag@example.com"} {
		if !validEmail(good) {
			t.Errorf("validEmail(%q) should be true", good)
		}
	}
	for _, bad := range []string{"", "no-at-sign", "two@@example.com", "a@b@c", "@example.com", "me@", "has space@example.com"} {
		if validEmail(bad) {
			t.Errorf("validEmail(%q) should be false", bad)
		}
	}
	for _, good := range []string{"abc", "citty", "A.b_c-9", "a23456789012345678901234567890"} {
		if !usernamePattern.MatchString(good) {
			t.Errorf("username %q should be accepted", good)
		}
	}
	for _, bad := range []string{"ab", "has space", "emoji😀x", "a234567890123456789012345678901", "slash/name"} {
		if usernamePattern.MatchString(bad) {
			t.Errorf("username %q should be refused", bad)
		}
	}
	if passwordProblem("1234567") == "" || passwordProblem("12345678") != "" {
		t.Error("password minimum should be 8")
	}
	seventyTwo := make([]byte, 72)
	for i := range seventyTwo {
		seventyTwo[i] = 'x'
	}
	if passwordProblem(string(seventyTwo)) != "" || passwordProblem(string(seventyTwo)+"x") == "" {
		t.Error("password maximum should be 72")
	}
}

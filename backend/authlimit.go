package main

import (
	"sync"
	"time"
)

// Attempt limits for the account endpoints (2026-11): login, signup,
// forgot password, resend verification, and the password checks on
// change password / change email / delete account. Separate from
// ratelimit.go's per-device ingest limiter, which is a token bucket keyed
// by device id and has nothing to key on for a request that is not signed
// in yet.
//
// Each rule is a fixed window: the first attempt for a key starts the
// window, and once `limit` attempts are counted, further ones are refused
// until the window ends. Keys are strings like "login-ip:203.0.113.7" or
// "forgot-email:someone@example.com".
//
// In memory on purpose, same as the ingest limiter: one backend instance,
// no shared store. The counts are lost when the server restarts.

type limitRule struct {
	limit  int
	window time.Duration
}

// The limits themselves. Kept together so the README table and the code
// can be compared at a glance.
var (
	ruleLoginIP        = limitRule{20, 15 * time.Minute} // every login attempt from one IP
	ruleLoginFailEmail = limitRule{5, 15 * time.Minute}  // failed logins for one email, cleared by a success
	ruleSignupIP       = limitRule{5, time.Hour}
	ruleForgotIP       = limitRule{10, time.Hour}
	ruleForgotEmail    = limitRule{3, time.Hour} // counted the same whether or not the email has an account
	ruleResendIP       = limitRule{10, time.Hour}
	ruleResendUser     = limitRule{3, time.Hour}
	ruleTokenIP        = limitRule{20, 15 * time.Minute} // reset password, verify email, confirm email change
	rulePasswordUser   = limitRule{5, 15 * time.Minute}  // wrong current password on a signed-in endpoint
)

type attemptWindow struct {
	count   int
	expires time.Time
}

type attemptLimiter struct {
	mu      sync.Mutex
	windows map[string]*attemptWindow
	now     func() time.Time // replaced in tests
}

// attemptLimiterMaxKeys bounds memory if someone sprays unique keys:
// past this many live entries, expired ones are swept before adding more.
const attemptLimiterMaxKeys = 50000

func newAttemptLimiter() *attemptLimiter {
	return &attemptLimiter{windows: make(map[string]*attemptWindow), now: time.Now}
}

// blocked reports whether key has already used up its rule, without
// counting anything. retryAfter is how long until the window ends.
func (l *attemptLimiter) blocked(key string, rule limitRule) (isBlocked bool, retryAfter time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	w, ok := l.windows[key]
	if !ok || !now.Before(w.expires) {
		return false, 0
	}
	if w.count >= rule.limit {
		return true, w.expires.Sub(now)
	}
	return false, 0
}

// record counts one attempt against key.
func (l *attemptLimiter) record(key string, rule limitRule) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	w, ok := l.windows[key]
	if !ok || !now.Before(w.expires) {
		if len(l.windows) >= attemptLimiterMaxKeys {
			l.sweepLocked(now)
		}
		l.windows[key] = &attemptWindow{count: 1, expires: now.Add(rule.window)}
		return
	}
	w.count++
}

// allow is blocked + record in one step, for rules that count every
// attempt: it refuses when the rule is used up, otherwise counts this
// attempt and lets it through.
func (l *attemptLimiter) allow(key string, rule limitRule) (ok bool, retryAfter time.Duration) {
	if isBlocked, wait := l.blocked(key, rule); isBlocked {
		return false, wait
	}
	l.record(key, rule)
	return true, 0
}

// clear forgets key, e.g. the failed-login count after a correct password.
func (l *attemptLimiter) clear(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.windows, key)
}

func (l *attemptLimiter) sweepLocked(now time.Time) {
	for k, w := range l.windows {
		if !now.Before(w.expires) {
			delete(l.windows, k)
		}
	}
}

// sweepEvery removes expired entries on a timer so keys that are never
// seen again do not pile up. Runs for the life of the process.
func (l *attemptLimiter) sweepEvery(interval time.Duration) {
	go func() {
		t := time.NewTicker(interval)
		defer t.Stop()
		for range t.C {
			l.mu.Lock()
			l.sweepLocked(l.now())
			l.mu.Unlock()
		}
	}()
}

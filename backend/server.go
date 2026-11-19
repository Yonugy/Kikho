package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"time"
)

// Server holds shared dependencies for all HTTP handlers.
type Server struct {
	DB            *sql.DB
	JWTSecret     []byte
	ingestLimiter *rateLimiter // per-device ingest limit, see ratelimit.go

	// Account features (2026-11).
	Mailer       EmailSender     // console in development, Brevo in production, see email.go
	AppURL       string          // public address of the web app, used in emailed links, no trailing slash
	authLimiter  *attemptLimiter // per IP / per email / per user limits, see authlimit.go
	ProxyHops    int             // TRUSTED_PROXY_HOPS, see clientip.go
	LogClientIP  bool            // LOG_CLIENT_IP, one-time check of ProxyHops after a deploy
	SyncEmail    bool            // tests only: send emails inline instead of in the background
	emailTimeout time.Duration   // how long one background send may take, 0 means the default
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// Machine-readable error codes sent next to the human sentence, so the
// web app and the desktop agent can react without matching on wording.
const (
	codeInvalidCredentials = "invalid_credentials"
	codeRateLimited        = "rate_limited"
	codeEmailNotVerified   = "email_not_verified"
	codeWrongPassword      = "wrong_password"
	codeInvalidToken       = "invalid_or_expired_token"
	codeValidation         = "validation"
	codeConflict           = "conflict"
	codeSessionEnded       = "session_ended"
)

// writeErrorCode is writeError plus a code: {"error": "...", "code": "..."}.
func writeErrorCode(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, map[string]string{"error": msg, "code": code})
}

// writeRateLimited answers 429 with a Retry-After header (whole seconds)
// and the same wait in the body, since a browser only lets JavaScript
// read Retry-After when CORS exposes it (main.go does, but the body
// works everywhere, including the desktop agent).
func writeRateLimited(w http.ResponseWriter, retryAfter time.Duration) {
	seconds := int(math.Ceil(retryAfter.Seconds()))
	if seconds < 1 {
		seconds = 1
	}
	w.Header().Set("Retry-After", strconv.Itoa(seconds))
	writeJSON(w, http.StatusTooManyRequests, map[string]any{
		"error":               "Too many attempts. Try again in " + humanWait(seconds) + ".",
		"code":                codeRateLimited,
		"retry_after_seconds": seconds,
	})
}

// humanWait turns a wait in seconds into "45 seconds" or "12 minutes".
func humanWait(seconds int) string {
	if seconds < 60 {
		if seconds == 1 {
			return "1 second"
		}
		return fmt.Sprintf("%d seconds", seconds)
	}
	minutes := int(math.Ceil(float64(seconds) / 60))
	if minutes == 1 {
		return "1 minute"
	}
	return fmt.Sprintf("%d minutes", minutes)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	_ "github.com/lib/pq"
)

func main() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://localhost:5432/keycount?sslmode=disable"
	}

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("connecting to postgres: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("postgres ping failed: %v (is Postgres running, and does the database in DATABASE_URL exist?)", err)
	}

	// `keycount-backend migrate status|up|baseline` runs one migration
	// command and exits without starting the server. See the README's
	// "Migrations" section.
	if len(os.Args) > 1 && os.Args[1] == "migrate" {
		if err := runMigrateCommand(db, os.Args[2:]); err != nil {
			log.Fatalf("migrate: %v", err)
		}
		return
	}

	// Migrations run on every start (there is one instance, so nothing
	// else can be migrating at the same time). If one fails the server
	// does not start.
	if err := Migrate(context.Background(), db); err != nil {
		log.Fatalf("running migrations: %v", err)
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatal("JWT_SECRET env var is required (set it to any long random string)")
	}

	mailer, err := newEmailSenderFromEnv()
	if err != nil {
		log.Fatalf("email: %v", err)
	}
	if _, isConsole := mailer.(consoleSender); isConsole {
		log.Print("email: EMAIL_PROVIDER is console, so emails are printed to this log and NOT sent. Set EMAIL_PROVIDER=brevo for real sending.")
	}

	appURL := strings.TrimRight(strings.TrimSpace(os.Getenv("APP_URL")), "/")
	if appURL == "" {
		appURL = "http://localhost:5173"
	}

	proxyHops := 0
	if raw := strings.TrimSpace(os.Getenv("TRUSTED_PROXY_HOPS")); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 {
			log.Fatalf("TRUSTED_PROXY_HOPS must be a whole number, 0 or more, got %q", raw)
		}
		proxyHops = n
	}

	srv := &Server{
		DB:            db,
		JWTSecret:     []byte(jwtSecret),
		ingestLimiter: newRateLimiter(),
		Mailer:        mailer,
		AppURL:        appURL,
		authLimiter:   newAttemptLimiter(),
		ProxyHops:     proxyHops,
		LogClientIP:   os.Getenv("LOG_CLIENT_IP") == "1",
	}
	srv.authLimiter.sweepEvery(5 * time.Minute)

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}

	allowedOrigins := parseAllowedOrigins(os.Getenv("ALLOWED_ORIGINS"))

	httpServer := &http.Server{
		Addr:         addr,
		Handler:      corsMiddleware(allowedOrigins, logRequests(srv.routes())),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	log.Printf("KeyCount backend listening on %s (allowed origins: %v, links point at %s, trusted proxy hops: %d)", addr, allowedOrigins, appURL, proxyHops)
	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

// routes builds the whole API. Separate from main so tests can serve the
// same routes without starting a real listener.
func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/healthz", s.handleHealth)
	mux.HandleFunc("POST /v1/auth/signup", s.handleSignup)
	mux.HandleFunc("POST /v1/auth/login", s.handleLogin)
	mux.HandleFunc("POST /v1/auth/refresh", s.handleRefresh)
	mux.HandleFunc("POST /v1/auth/forgot-password", s.handleForgotPassword)
	mux.HandleFunc("POST /v1/auth/reset-password", s.handleResetPassword)
	mux.HandleFunc("POST /v1/auth/verify-email", s.handleVerifyEmail)
	mux.HandleFunc("POST /v1/auth/resend-verification", s.requireUser(s.handleResendVerification))
	mux.HandleFunc("POST /v1/auth/confirm-email-change", s.handleConfirmEmailChange)
	mux.HandleFunc("POST /v1/agent/register-device", s.requireUser(s.handleRegisterDevice))
	mux.HandleFunc("POST /v1/ingest/batch", s.requireDevice(s.rateLimitIngest(s.handleIngestBatch)))
	mux.HandleFunc("GET /v1/me/stats", s.requireUser(s.handleMeStats))
	mux.HandleFunc("GET /v1/me/history", s.requireUser(s.handleMeHistory))
	mux.HandleFunc("GET /v1/me/apps-breakdown", s.requireUser(s.handleAppsBreakdown))
	mux.HandleFunc("GET /v1/me/day-buckets", s.requireUser(s.handleMeDayBuckets))
	mux.HandleFunc("GET /v1/me/day-apps", s.requireUser(s.handleMeDayApps))
	mux.HandleFunc("GET /v1/me/settings", s.requireUser(s.handleGetSettings))
	mux.HandleFunc("PATCH /v1/me/settings", s.requireUser(s.handlePatchSettings))
	mux.HandleFunc("POST /v1/me/change-password", s.requireUser(s.handleChangePassword))
	mux.HandleFunc("POST /v1/me/change-email", s.requireUser(s.handleChangeEmail))
	mux.HandleFunc("POST /v1/me/delete-account", s.requireUser(s.handleDeleteAccount))
	mux.HandleFunc("GET /v1/me/devices", s.requireUser(s.handleListDevices))
	mux.HandleFunc("DELETE /v1/me/devices/{id}", s.requireUser(s.handleRemoveDevice))
	mux.HandleFunc("GET /v1/leaderboards/keystrokes", s.requireUser(s.handleLeaderboardKeystrokes))
	mux.HandleFunc("GET /v1/leaderboards/streak", s.requireUser(s.handleLeaderboardStreak))
	mux.HandleFunc("GET /v1/users/{username}/public-profile", s.handlePublicProfile)
	mux.HandleFunc("GET /v1/friends", s.requireUser(s.handleListFriends))
	// Sending and accepting friend requests need a verified email
	// (2026-11). Declining, removing and listing do not.
	mux.HandleFunc("POST /v1/friends/request", s.requireUser(s.requireVerified(s.handleSendFriendRequest)))
	mux.HandleFunc("POST /v1/friends/{username}/accept", s.requireUser(s.requireVerified(s.handleAcceptFriendRequest)))
	mux.HandleFunc("POST /v1/friends/{username}/decline", s.requireUser(s.handleDeclineFriendRequest))
	mux.HandleFunc("DELETE /v1/friends/{username}", s.requireUser(s.handleRemoveFriend))
	return mux
}

// runMigrateCommand handles `migrate <status|up|baseline>`.
func runMigrateCommand(db *sql.DB, args []string) error {
	ctx := context.Background()
	if len(args) != 1 {
		return fmt.Errorf("usage: migrate status | migrate up | migrate baseline")
	}
	switch args[0] {
	case "status":
		return MigrationStatus(ctx, db)
	case "up":
		return Migrate(ctx, db)
	case "baseline":
		return BaselineOnly(ctx, db)
	default:
		return fmt.Errorf("unknown migrate command %q (use status, up or baseline)", args[0])
	}
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start))
	})
}

// parseAllowedOrigins reads a comma-separated ALLOWED_ORIGINS env var
// (e.g. "http://localhost:5173,https://keycount.example.com"), trimming
// whitespace around each entry. Defaults to the Vite dev server's default
// origin so local development keeps working with zero config, same as
// DATABASE_URL/JWT_SECRET/ADDR's own env-var-with-a-sane-default pattern
// above. Empty entries (from a trailing comma, or an unset/empty env var)
// are dropped rather than accidentally matching an empty Origin header.
func parseAllowedOrigins(raw string) []string {
	if raw == "" {
		return []string{"http://localhost:5173"}
	}
	var origins []string
	for _, o := range strings.Split(raw, ",") {
		o = strings.TrimSpace(o)
		if o != "" {
			origins = append(origins, o)
		}
	}
	if len(origins) == 0 {
		return []string{"http://localhost:5173"}
	}
	return origins
}

// corsMiddleware used to be a flat `Access-Control-Allow-Origin: *` --
// fine while this API only ever talked to one developer's own localhost
// frontend, but this phase (2026-09-02) is the first time other people's
// browsers are expected to hit it too (leaderboards, public profiles).
// "*" also can't be combined with credentialed requests per the CORS spec
// in the first place, though this API doesn't use cookies -- the real
// reason to lock it down is that "any website in the world can read
// responses from this API in a logged-in user's browser" was never an
// intentional choice, just an MVP default nobody had revisited yet. Now
// it echoes back the specific Origin only when it's in the allowlist
// (plus Vary: Origin so caches don't serve one origin's preflight
// response to another), same origin-echo pattern agent.py's local API
// already uses for its own CORS handling.
func corsMiddleware(allowedOrigins []string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if isAllowedOrigin(origin, allowedOrigins) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
		}
		// DELETE was missing here until 2026-11 even though "remove
		// friend" has always used it, so a browser on another origin
		// refused to send that request. Retry-After is exposed so the web
		// app can read how long a 429 asks it to wait.
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Expose-Headers", "Retry-After")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func isAllowedOrigin(origin string, allowed []string) bool {
	if origin == "" {
		return false
	}
	for _, a := range allowed {
		if a == origin {
			return true
		}
	}
	return false
}

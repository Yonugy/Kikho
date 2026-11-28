package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	_ "github.com/lib/pq"
)

// Tests that touch the database need TEST_DATABASE_URL and are skipped
// without it. Every such test WIPES that database (drops and recreates
// the public schema), so as a guard the database name must end in
// "_test". Example:
//
//	createdb keycount_test
//	TEST_DATABASE_URL="postgres://keycount:keycount@localhost:5432/keycount_test?sslmode=disable" go test ./...

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set, skipping database test")
	}
	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatalf("TEST_DATABASE_URL is not a valid URL: %v", err)
	}
	if !strings.HasSuffix(strings.TrimPrefix(u.Path, "/"), "_test") {
		t.Fatalf("refusing to run: the database in TEST_DATABASE_URL must have a name ending in _test, because these tests erase it")
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := db.Ping(); err != nil {
		t.Fatalf("cannot reach the test database: %v", err)
	}
	return db
}

func wipeDB(t *testing.T, db *sql.DB) {
	t.Helper()
	if _, err := db.Exec(`DROP SCHEMA public CASCADE; CREATE SCHEMA public;`); err != nil {
		t.Fatalf("wiping the test database: %v", err)
	}
}

// fakeMailer records emails instead of sending them.
type fakeMailer struct {
	mu   sync.Mutex
	sent []EmailMessage
}

func (f *fakeMailer) Send(_ context.Context, msg EmailMessage) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sent = append(f.sent, msg)
	return nil
}

func (f *fakeMailer) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.sent)
}

// last returns the newest email sent to `to` whose subject contains
// `subject`, failing the test if there is none.
func (f *fakeMailer) last(t *testing.T, to, subject string) EmailMessage {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	for i := len(f.sent) - 1; i >= 0; i-- {
		if f.sent[i].To == to && strings.Contains(f.sent[i].Subject, subject) {
			return f.sent[i]
		}
	}
	t.Fatalf("no email to %s with subject containing %q (sent: %d)", to, subject, len(f.sent))
	return EmailMessage{}
}

// linkToken pulls the token out of the link in an email.
func linkToken(t *testing.T, msg EmailMessage) string {
	t.Helper()
	i := strings.Index(msg.Text, "#token=")
	if i < 0 {
		t.Fatalf("email %q has no link token", msg.Subject)
	}
	rest := msg.Text[i+len("#token="):]
	if j := strings.IndexAny(rest, " \n\r"); j >= 0 {
		rest = rest[:j]
	}
	return rest
}

type testEnv struct {
	t      *testing.T
	srv    *Server
	mail   *fakeMailer
	h      http.Handler
	clock  *fakeClock
	remote string // connection address used for requests, change to act as another IP
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	db := openTestDB(t)
	wipeDB(t, db)
	if err := Migrate(context.Background(), db); err != nil {
		t.Fatalf("migrating the test database: %v", err)
	}
	mail := &fakeMailer{}
	clock := &fakeClock{t: time.Now()}
	limiter := newAttemptLimiter()
	limiter.now = clock.now
	srv := &Server{
		DB:            db,
		JWTSecret:     []byte("test-secret"),
		ingestLimiter: newRateLimiter(),
		Mailer:        mail,
		AppURL:        "https://app.example",
		authLimiter:   limiter,
		SyncEmail:     true,
	}
	return &testEnv{t: t, srv: srv, mail: mail, h: srv.routes(), clock: clock, remote: "198.51.100.10:5555"}
}

type apiResult struct {
	Status int
	Header http.Header
	Raw    string
	Body   map[string]any
}

func (r apiResult) code() string {
	s, _ := r.Body["code"].(string)
	return s
}

func (r apiResult) str(key string) string {
	s, _ := r.Body[key].(string)
	return s
}

// call sends one JSON request through the real routes.
func (e *testEnv) call(method, path, bearer string, body any) apiResult {
	e.t.Helper()
	return e.callWithHeaders(method, path, bearer, nil, body)
}

// callWithHeaders is call with extra request headers.
func (e *testEnv) callWithHeaders(method, path, bearer string, headers map[string]string, body any) apiResult {
	e.t.Helper()
	var reader *bytes.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			e.t.Fatal(err)
		}
		reader = bytes.NewReader(raw)
	} else {
		reader = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, reader)
	req.RemoteAddr = e.remote
	req.Header.Set("Content-Type", "application/json")
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)

	res := apiResult{Status: rec.Code, Header: rec.Header(), Raw: rec.Body.String()}
	_ = json.Unmarshal(rec.Body.Bytes(), &res.Body) // arrays leave Body nil, Raw still has them
	return res
}

func (e *testEnv) want(res apiResult, status int, what string) {
	e.t.Helper()
	if res.Status != status {
		e.t.Fatalf("%s: got status %d, want %d (body: %s)", what, res.Status, status, res.Raw)
	}
}

type testUser struct {
	Email, Username, Password string
	Access, Refresh           string
	ID                        int64
}

// signup creates an account through the API and returns its tokens.
func (e *testEnv) signup(email, username, password string) testUser {
	e.t.Helper()
	res := e.call("POST", "/v1/auth/signup", "", map[string]any{"email": email, "username": username, "password": password, "accept_terms": true})
	e.want(res, http.StatusCreated, "signup "+email)
	id, _ := res.Body["user_id"].(float64)
	return testUser{Email: email, Username: username, Password: password, Access: res.str("token"), Refresh: res.str("refresh_token"), ID: int64(id)}
}

// verify marks a user verified straight in the database, for tests that
// are about something else.
func (e *testEnv) verify(u testUser) {
	e.t.Helper()
	if _, err := e.srv.DB.Exec(`UPDATE users SET email_verified_at = now() WHERE id = $1`, u.ID); err != nil {
		e.t.Fatal(err)
	}
}

func (e *testEnv) login(email, password string) apiResult {
	e.t.Helper()
	return e.call("POST", "/v1/auth/login", "", map[string]string{"email": email, "password": password})
}

func (e *testEnv) countRows(query string, args ...any) int {
	e.t.Helper()
	var n int
	if err := e.srv.DB.QueryRow(query, args...).Scan(&n); err != nil {
		e.t.Fatalf("count query failed: %v", err)
	}
	return n
}

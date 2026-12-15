package main

import (
	"context"
	"database/sql"
	"strings"
	"testing"
)

// Migration tests. Like the account tests they need TEST_DATABASE_URL
// (see testhelpers_test.go) and erase that database.

// createOldStyleSchema builds the tables the way the server did before
// versioned migrations existed: the baseline DDL, with no migration
// history table. This is the state production is in before this release.
func createOldStyleSchema(t *testing.T, db *sql.DB) {
	t.Helper()
	up, err := baselineUpSQL()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(up); err != nil {
		t.Fatalf("creating the old-style schema: %v", err)
	}
}

func appliedVersions(t *testing.T, db *sql.DB) []int64 {
	t.Helper()
	rows, err := db.Query(`SELECT version_id FROM goose_db_version WHERE is_applied AND version_id > 0 ORDER BY version_id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []int64
	for rows.Next() {
		var v int64
		if err := rows.Scan(&v); err != nil {
			t.Fatal(err)
		}
		out = append(out, v)
	}
	return out
}

func hasColumn(t *testing.T, db *sql.DB, table, column string) bool {
	t.Helper()
	var n int
	err := db.QueryRow(
		`SELECT count(*) FROM information_schema.columns WHERE table_schema = 'public' AND table_name = $1 AND column_name = $2`,
		table, column).Scan(&n)
	if err != nil {
		t.Fatal(err)
	}
	return n == 1
}

func TestMigrateFreshDatabase(t *testing.T) {
	db := openTestDB(t)
	wipeDB(t, db)
	ctx := context.Background()

	if err := Migrate(ctx, db); err != nil {
		t.Fatalf("migrating an empty database: %v", err)
	}
	if got := appliedVersions(t, db); !sameVersions(got, allVersions) {
		t.Fatalf("want versions %v applied, got %v", allVersions, got)
	}
	for _, col := range [][2]string{{"users", "email_verified_at"}, {"users", "sessions_valid_after"}, {"devices", "revoked_at"}, {"email_tokens", "token_hash"}, {"users", "terms_accepted_at"}, {"users", "terms_version"}, {"devices", "app_version"}} {
		if !hasColumn(t, db, col[0], col[1]) {
			t.Errorf("missing %s.%s after migrating", col[0], col[1])
		}
	}

	// Running again changes nothing and does not fail.
	if err := Migrate(ctx, db); err != nil {
		t.Fatalf("second run should be a no-op: %v", err)
	}
	if got := appliedVersions(t, db); !sameVersions(got, allVersions) {
		t.Fatalf("second run changed the history: %v", got)
	}
}

func TestMigrateAdoptsExistingDatabaseWithoutLosingData(t *testing.T) {
	db := openTestDB(t)
	wipeDB(t, db)
	createOldStyleSchema(t, db)
	ctx := context.Background()

	// Data as production has it: mixed-case email, public profile on,
	// a device, a streak.
	var userID int64
	if err := db.QueryRow(
		`INSERT INTO users (email, username, password_hash, public_profile) VALUES ('Old.User@Example.com', 'olduser', 'x', true) RETURNING id`,
	).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO devices (user_id, name, platform, device_token) VALUES ($1, 'mac', 'darwin', 'tok')`, userID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO streaks (user_id, current_streak, longest_streak) VALUES ($1, 3, 9)`, userID); err != nil {
		t.Fatal(err)
	}

	if diffs, err := baselineDiff(ctx, db); err != nil || len(diffs) != 0 {
		t.Fatalf("an old-style database should match the baseline exactly, got err=%v diffs=%v", err, diffs)
	}
	if err := Migrate(ctx, db); err != nil {
		t.Fatalf("migrating an existing database: %v", err)
	}
	if got := appliedVersions(t, db); !sameVersions(got, allVersions) {
		t.Fatalf("baseline should be recorded and migrations 2 and 3 applied, got %v", got)
	}

	var email, username string
	var verified, public bool
	var longest int
	err := db.QueryRow(
		`SELECT u.email, u.username, u.email_verified_at IS NOT NULL, u.public_profile, s.longest_streak
		 FROM users u JOIN streaks s ON s.user_id = u.id WHERE u.id = $1`, userID,
	).Scan(&email, &username, &verified, &public, &longest)
	if err != nil {
		t.Fatalf("the existing user's data should still be there: %v", err)
	}
	if email != "old.user@example.com" {
		t.Errorf("email should be lowercased, got %q", email)
	}
	if username != "olduser" || !public || longest != 9 {
		t.Errorf("existing data changed: username=%q public=%v longest=%d", username, public, longest)
	}
	if !verified {
		t.Error("accounts that existed before the migration should count as verified")
	}
	var termsAt, termsVersion sql.NullString
	if err := db.QueryRow(`SELECT terms_accepted_at::text, terms_version FROM users WHERE id = $1`, userID).Scan(&termsAt, &termsVersion); err != nil {
		t.Fatal(err)
	}
	if termsAt.Valid || termsVersion.Valid {
		t.Errorf("an existing user never accepted the terms, both columns should stay NULL, got %v %v", termsAt, termsVersion)
	}
	var devices int
	if err := db.QueryRow(`SELECT count(*) FROM devices WHERE user_id = $1 AND revoked_at IS NULL`, userID).Scan(&devices); err != nil || devices != 1 {
		t.Errorf("existing device should remain active, count=%d err=%v", devices, err)
	}

	// The scratch schema used by the check must not be left behind.
	var leftovers int
	if err := db.QueryRow(`SELECT count(*) FROM information_schema.schemata WHERE schema_name = $1`, baselineCheckSchema).Scan(&leftovers); err != nil || leftovers != 0 {
		t.Errorf("scratch schema left behind: count=%d err=%v", leftovers, err)
	}
}

func TestMigrateRefusesDatabaseThatDiffersFromBaseline(t *testing.T) {
	cases := map[string]struct {
		change string // applied to an old-style database
		expect string // must appear in the error
	}{
		"missing column":    {`ALTER TABLE users DROP COLUMN public_profile`, "users.public_profile"},
		"extra column":      {`ALTER TABLE devices ADD COLUMN nickname TEXT`, "devices.nickname"},
		"different type":    {`ALTER TABLE daily_rollups ALTER COLUMN total_keystrokes TYPE BIGINT`, "daily_rollups.total_keystrokes"},
		"missing index":     {`DROP INDEX friendships_unordered_pair`, "friendships_unordered_pair"},
		"missing table":     {`DROP TABLE streaks`, "streaks"},
		"weaker foreignkey": {`ALTER TABLE devices DROP CONSTRAINT devices_user_id_fkey, ADD CONSTRAINT devices_user_id_fkey FOREIGN KEY (user_id) REFERENCES users(id)`, "devices_user_id_fkey"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			db := openTestDB(t)
			wipeDB(t, db)
			createOldStyleSchema(t, db)
			if _, err := db.Exec(c.change); err != nil {
				t.Fatalf("test setup: %v", err)
			}

			err := Migrate(context.Background(), db)
			if err == nil {
				t.Fatal("a database that differs from the baseline must be refused")
			}
			if !strings.Contains(err.Error(), c.expect) {
				t.Fatalf("the error should name what differs (%q), got: %v", c.expect, err)
			}
			if exists, _ := tableExists(context.Background(), db, gooseTable); exists {
				t.Fatal("nothing should be recorded when the check fails")
			}
			if hasColumn(t, db, "users", "email_verified_at") {
				t.Fatal("no later migration may run when the check fails")
			}
		})
	}
}

func TestMigrationTwoStopsOnEmailsThatClash(t *testing.T) {
	db := openTestDB(t)
	wipeDB(t, db)
	createOldStyleSchema(t, db)
	if _, err := db.Exec(
		`INSERT INTO users (email, username, password_hash) VALUES ('Same@Example.com', 'a', 'x'), ('same@example.com', 'b', 'x')`,
	); err != nil {
		t.Fatal(err)
	}

	err := Migrate(context.Background(), db)
	if err == nil {
		t.Fatal("two accounts with the same email apart from letter case must stop the migration")
	}
	if !strings.Contains(err.Error(), "share an email address") {
		t.Fatalf("the error should explain the clash, got: %v", err)
	}
	// Migration 2 runs in one transaction, so nothing from it is left.
	if hasColumn(t, db, "users", "email_verified_at") {
		t.Fatal("migration 2 must roll back completely")
	}
	var mixedCase int
	if err := db.QueryRow(`SELECT count(*) FROM users WHERE email = 'Same@Example.com'`).Scan(&mixedCase); err != nil || mixedCase != 1 {
		t.Fatalf("emails must be untouched after the failed migration, count=%d err=%v", mixedCase, err)
	}
	if got := appliedVersions(t, db); len(got) != 1 || got[0] != 1 {
		t.Fatalf("only the baseline should be recorded, got %v", got)
	}
}

func TestBaselineOnlyRecordsWithoutApplyingLaterMigrations(t *testing.T) {
	db := openTestDB(t)
	wipeDB(t, db)
	createOldStyleSchema(t, db)

	if err := BaselineOnly(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	if got := appliedVersions(t, db); len(got) != 1 || got[0] != 1 {
		t.Fatalf("want only version 1 recorded, got %v", got)
	}
	if hasColumn(t, db, "users", "email_verified_at") {
		t.Fatal("`migrate baseline` must not apply migration 2")
	}
}

// Every migration in migrations/, in order. Update when adding one.
var allVersions = []int64{1, 2, 3, 4, 5}

func sameVersions(got, want []int64) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}

// The live database is at version 2 (accounts) when migration 3 ships.
// Its users must keep everything and get NULL terms columns.
func TestMigrationThreeOnADatabaseAtVersionTwo(t *testing.T) {
	db := openTestDB(t)
	wipeDB(t, db)
	ctx := context.Background()

	p, err := newMigrator(db)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.UpTo(ctx, 2); err != nil {
		t.Fatalf("migrating to version 2: %v", err)
	}
	if hasColumn(t, db, "users", "terms_accepted_at") {
		t.Fatal("version 2 should not have the terms columns yet")
	}
	var userID int64
	if err := db.QueryRow(
		`INSERT INTO users (email, username, password_hash, email_verified_at) VALUES ('live@example.com', 'live_user', 'x', now()) RETURNING id`,
	).Scan(&userID); err != nil {
		t.Fatal(err)
	}

	if err := Migrate(ctx, db); err != nil {
		t.Fatalf("applying migration 3: %v", err)
	}
	if got := appliedVersions(t, db); !sameVersions(got, allVersions) {
		t.Fatalf("want %v, got %v", allVersions, got)
	}
	var username string
	var verified, termsSet bool
	if err := db.QueryRow(
		`SELECT username, email_verified_at IS NOT NULL, terms_accepted_at IS NOT NULL OR terms_version IS NOT NULL FROM users WHERE id = $1`, userID,
	).Scan(&username, &verified, &termsSet); err != nil {
		t.Fatal(err)
	}
	if username != "live_user" || !verified || termsSet {
		t.Errorf("existing user changed: username=%q verified=%v terms set=%v", username, verified, termsSet)
	}

	// And it can be rolled back cleanly.
	if _, err := p.DownTo(ctx, 2); err != nil {
		t.Fatalf("rolling back to version 2: %v", err)
	}
	if hasColumn(t, db, "users", "terms_accepted_at") || hasColumn(t, db, "users", "terms_version") {
		t.Fatal("rolling back should remove the terms columns")
	}
}

// The live database is at version 3 (terms) when migration 4 ships. Its
// devices must keep working, with no version until they report one.
func TestMigrationFourOnADatabaseAtVersionThree(t *testing.T) {
	db := openTestDB(t)
	wipeDB(t, db)
	ctx := context.Background()

	p, err := newMigrator(db)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.UpTo(ctx, 3); err != nil {
		t.Fatalf("migrating to version 3: %v", err)
	}
	var userID int64
	if err := db.QueryRow(
		`INSERT INTO users (email, username, password_hash, email_verified_at) VALUES ('dev@example.com', 'dev_user', 'x', now()) RETURNING id`,
	).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO devices (user_id, name, platform, device_token) VALUES ($1, 'mac', 'darwin', 'tok-v3')`, userID); err != nil {
		t.Fatal(err)
	}

	if err := Migrate(ctx, db); err != nil {
		t.Fatalf("applying migration 4: %v", err)
	}
	if got := appliedVersions(t, db); !sameVersions(got, allVersions) {
		t.Fatalf("want %v, got %v", allVersions, got)
	}
	var name string
	var version sql.NullString
	if err := db.QueryRow(`SELECT name, app_version FROM devices WHERE device_token = 'tok-v3'`).Scan(&name, &version); err != nil {
		t.Fatal(err)
	}
	if name != "mac" || version.Valid {
		t.Errorf("existing device changed: name=%q version=%v", name, version)
	}

	if _, err := p.DownTo(ctx, 3); err != nil {
		t.Fatalf("rolling back migration 4: %v", err)
	}
	if hasColumn(t, db, "devices", "app_version") {
		t.Fatal("rolling back should remove devices.app_version")
	}
}

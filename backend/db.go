package main

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"log"
	"sort"
	"strings"

	"github.com/pressly/goose/v3"
)

// Versioned schema migrations (2026-11), replacing the old single block
// of CREATE TABLE IF NOT EXISTS that could create tables but never change
// them. Each file in migrations/ is applied once, in order, and recorded
// in the goose_db_version table. See the README's "Migrations" section
// for how to add one.
//
//go:embed migrations/*.sql
var migrationFiles embed.FS

const (
	baselineFile    = "migrations/00001_baseline.sql"
	baselineVersion = 1
	gooseTable      = "goose_db_version"
	// Scratch schema the baseline check builds inside a transaction that
	// is always rolled back, so it never exists outside that check.
	baselineCheckSchema = "keycount_baseline_check"
)

func newMigrator(db *sql.DB) (*goose.Provider, error) {
	sub, err := fs.Sub(migrationFiles, "migrations")
	if err != nil {
		return nil, err
	}
	return goose.NewProvider(goose.DialectPostgres, db, sub)
}

// Migrate brings the database up to date. Called on every startup.
//
// A database that already has the tables but no migration history (one
// created by the old CREATE TABLE IF NOT EXISTS code) is first checked
// against the baseline migration. If it matches, the baseline is recorded
// as applied without being run. If it differs, nothing is changed and the
// differences are returned as an error.
func Migrate(ctx context.Context, db *sql.DB) error {
	if err := adoptBaselineIfNeeded(ctx, db); err != nil {
		return err
	}
	p, err := newMigrator(db)
	if err != nil {
		return err
	}
	results, err := p.Up(ctx)
	for _, r := range results {
		if r != nil && r.Source != nil {
			log.Printf("migrations: applied %s", r.Source.Path)
		}
	}
	if err != nil {
		return fmt.Errorf("applying migrations: %w", err)
	}
	version, err := p.GetDBVersion(ctx)
	if err != nil {
		return err
	}
	log.Printf("migrations: database is at version %d", version)
	return nil
}

func tableExists(ctx context.Context, db *sql.DB, name string) (bool, error) {
	var exists bool
	err := db.QueryRowContext(ctx, `SELECT to_regclass('public.' || $1) IS NOT NULL`, name).Scan(&exists)
	return exists, err
}

// adoptBaselineIfNeeded handles the one-time move from the old schema
// code to versioned migrations. It does nothing on an empty database
// (the baseline simply runs) and nothing once migration history exists.
func adoptBaselineIfNeeded(ctx context.Context, db *sql.DB) error {
	hasHistory, err := tableExists(ctx, db, gooseTable)
	if err != nil {
		return err
	}
	if hasHistory {
		return nil
	}
	hasUsers, err := tableExists(ctx, db, "users")
	if err != nil {
		return err
	}
	if !hasUsers {
		return nil
	}

	diffs, err := baselineDiff(ctx, db)
	if err != nil {
		return fmt.Errorf("checking the existing database against the baseline: %w", err)
	}
	if len(diffs) > 0 {
		return fmt.Errorf("the existing database does not match the baseline migration, so nothing was changed. Differences:\n  %s", strings.Join(diffs, "\n  "))
	}

	// Creating the provider's version table and reading the version (0)
	// is what GetDBVersion does on a database with no history yet.
	p, err := newMigrator(db)
	if err != nil {
		return err
	}
	if _, err := p.GetDBVersion(ctx); err != nil {
		return fmt.Errorf("creating the migration history table: %w", err)
	}
	if _, err := db.ExecContext(ctx,
		`INSERT INTO `+gooseTable+` (version_id, is_applied) VALUES ($1, true)`, baselineVersion,
	); err != nil {
		return fmt.Errorf("recording the baseline as applied: %w", err)
	}
	log.Printf("migrations: existing database matches the baseline, recorded migration %d as already applied (it was not run)", baselineVersion)
	return nil
}

// baselineUpSQL returns the "Up" half of the baseline migration file.
func baselineUpSQL() (string, error) {
	raw, err := migrationFiles.ReadFile(baselineFile)
	if err != nil {
		return "", err
	}
	text := string(raw)
	up := strings.Index(text, "-- +goose Up")
	down := strings.Index(text, "-- +goose Down")
	if up < 0 || down < 0 || down < up {
		return "", fmt.Errorf("%s is missing its goose Up/Down markers", baselineFile)
	}
	return text[up+len("-- +goose Up") : down], nil
}

// baselineDiff compares the live "public" schema with what the baseline
// migration creates, and returns one line per difference (empty when
// they match). It builds the baseline in a scratch schema inside a
// transaction and always rolls back, so it changes nothing.
//
// Compared for each baseline table: columns (type, nullability, default),
// indexes, and constraints (primary key, unique, foreign key with its
// ON DELETE rule, check). Tables that exist in the database but not in
// the baseline are ignored.
func baselineDiff(ctx context.Context, db *sql.DB) ([]string, error) {
	upSQL, err := baselineUpSQL()
	if err != nil {
		return nil, err
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback() //nolint:errcheck -- always rolled back on purpose

	if _, err := tx.ExecContext(ctx, `CREATE SCHEMA `+baselineCheckSchema); err != nil {
		return nil, fmt.Errorf("creating the scratch schema for the check: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `SET LOCAL search_path TO `+baselineCheckSchema); err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, upSQL); err != nil {
		return nil, fmt.Errorf("building the baseline in the scratch schema: %w", err)
	}

	tables, err := schemaTables(ctx, tx, baselineCheckSchema)
	if err != nil {
		return nil, err
	}
	want, err := schemaSnapshot(ctx, tx, baselineCheckSchema, tables)
	if err != nil {
		return nil, err
	}
	got, err := schemaSnapshot(ctx, tx, "public", tables)
	if err != nil {
		return nil, err
	}

	wantSet := make(map[string]bool, len(want))
	for _, l := range want {
		wantSet[l] = true
	}
	gotSet := make(map[string]bool, len(got))
	for _, l := range got {
		gotSet[l] = true
	}
	var diffs []string
	for _, l := range want {
		if !gotSet[l] {
			diffs = append(diffs, "baseline has, database does not: "+l)
		}
	}
	for _, l := range got {
		if !wantSet[l] {
			diffs = append(diffs, "database has, baseline does not: "+l)
		}
	}
	sort.Strings(diffs)
	return diffs, nil
}

func schemaTables(ctx context.Context, tx *sql.Tx, schema string) ([]string, error) {
	rows, err := tx.QueryContext(ctx,
		`SELECT table_name FROM information_schema.tables
		 WHERE table_schema = $1 AND table_type = 'BASE TABLE' ORDER BY table_name`, schema)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// schemaSnapshot describes the given tables of one schema as sorted text
// lines. Schema names are stripped so two schemas can be compared.
func schemaSnapshot(ctx context.Context, tx *sql.Tx, schema string, tables []string) ([]string, error) {
	strip := func(s string) string {
		s = strings.ReplaceAll(s, baselineCheckSchema+".", "")
		return strings.ReplaceAll(s, "public.", "")
	}
	inList := "'" + strings.Join(tables, "','") + "'"

	var lines []string
	collect := func(query string, format func(cols []sql.NullString) string) error {
		rows, err := tx.QueryContext(ctx, query, schema)
		if err != nil {
			return err
		}
		defer rows.Close()
		names, err := rows.Columns()
		if err != nil {
			return err
		}
		for rows.Next() {
			cols := make([]sql.NullString, len(names))
			ptrs := make([]any, len(names))
			for i := range cols {
				ptrs[i] = &cols[i]
			}
			if err := rows.Scan(ptrs...); err != nil {
				return err
			}
			lines = append(lines, strip(format(cols)))
		}
		return rows.Err()
	}

	// Table names come from the baseline file itself, never from input.
	if err := collect(
		`SELECT table_name, column_name, data_type, is_nullable, COALESCE(column_default, '')
		 FROM information_schema.columns
		 WHERE table_schema = $1 AND table_name IN (`+inList+`)`,
		func(c []sql.NullString) string {
			return fmt.Sprintf("column %s.%s type=%s nullable=%s default=%s",
				c[0].String, c[1].String, c[2].String, c[3].String, c[4].String)
		},
	); err != nil {
		return nil, err
	}
	if err := collect(
		`SELECT tablename, indexdef FROM pg_indexes
		 WHERE schemaname = $1 AND tablename IN (`+inList+`)`,
		func(c []sql.NullString) string {
			return fmt.Sprintf("index on %s: %s", c[0].String, c[1].String)
		},
	); err != nil {
		return nil, err
	}
	if err := collect(
		`SELECT rel.relname, con.conname, pg_get_constraintdef(con.oid)
		 FROM pg_constraint con
		 JOIN pg_class rel ON rel.oid = con.conrelid
		 JOIN pg_namespace ns ON ns.oid = rel.relnamespace
		 WHERE ns.nspname = $1 AND rel.relname IN (`+inList+`)`,
		func(c []sql.NullString) string {
			return fmt.Sprintf("constraint on %s: %s %s", c[0].String, c[1].String, c[2].String)
		},
	); err != nil {
		return nil, err
	}

	sort.Strings(lines)
	return lines, nil
}

// MigrationStatus prints each migration and whether it has been applied.
func MigrationStatus(ctx context.Context, db *sql.DB) error {
	hasHistory, err := tableExists(ctx, db, gooseTable)
	if err != nil {
		return err
	}
	if !hasHistory {
		hasUsers, err := tableExists(ctx, db, "users")
		if err != nil {
			return err
		}
		if hasUsers {
			fmt.Println("No migration history yet, but the tables exist. Run `migrate baseline` to check the schema and record the baseline.")
		} else {
			fmt.Println("Empty database: no migrations applied yet.")
		}
		return nil
	}
	p, err := newMigrator(db)
	if err != nil {
		return err
	}
	statuses, err := p.Status(ctx)
	if err != nil {
		return err
	}
	for _, s := range statuses {
		state := "pending"
		if s.State == goose.StateApplied {
			state = "applied"
		}
		fmt.Printf("%-8s %s\n", state, s.Source.Path)
	}
	return nil
}

// BaselineOnly runs just the baseline check-and-record step, for
// `migrate baseline`. It never applies later migrations.
func BaselineOnly(ctx context.Context, db *sql.DB) error {
	hasHistory, err := tableExists(ctx, db, gooseTable)
	if err != nil {
		return err
	}
	if hasHistory {
		fmt.Println("Migration history already exists, nothing to do.")
		return nil
	}
	hasUsers, err := tableExists(ctx, db, "users")
	if err != nil {
		return err
	}
	if !hasUsers {
		fmt.Println("Empty database: there is nothing to record. Run `migrate up` to create the tables.")
		return nil
	}
	if err := adoptBaselineIfNeeded(ctx, db); err != nil {
		return err
	}
	fmt.Println("The database matches the baseline. Migration 1 is recorded as applied.")
	return nil
}

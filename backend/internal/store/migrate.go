package store

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"strconv"
	"time"
)

// ErrSchemaTooNew means the database was migrated by a newer release of the
// service. An older binary could misread or damage data it does not know, so
// Open refuses to continue: deploy the newer binary or restore a backup.
var ErrSchemaTooNew = errors.New("database schema is newer than this binary")

//go:embed migrations/*.sql
var embedded embed.FS

func embeddedMigrations() fs.FS {
	sub, err := fs.Sub(embedded, "migrations")
	if err != nil {
		panic(err) // the directory name is a constant
	}
	return sub
}

// The runner records applied migrations here. It creates the table itself,
// so migration 0001 does not need to.
const createSchemaMigrations = `
CREATE TABLE IF NOT EXISTS schema_migrations (
	version    INTEGER PRIMARY KEY,
	name       TEXT    NOT NULL,
	applied_at INTEGER NOT NULL -- Unix time in seconds
) STRICT`

// migrationFile matches NNNN_name.sql, for example 0001_init.sql.
var migrationFile = regexp.MustCompile(`^([0-9]{4})_([a-z0-9]+(?:_[a-z0-9]+)*)\.sql$`)

type migration struct {
	version int
	name    string // "init" for 0001_init.sql
	file    string
	sql     string
}

type appliedMigration struct {
	version int
	name    string
}

// loadMigrations reads the migration files in the root of fsys. Every entry
// must be named NNNN_name.sql, and the versions must count up from 0001
// without gaps or duplicates.
func loadMigrations(fsys fs.FS) ([]migration, error) {
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, fmt.Errorf("read migrations: %w", err)
	}
	// ReadDir sorts by file name. Versions are zero-padded, so that is also
	// version order and equal versions end up next to each other.
	var ms []migration
	for _, e := range entries {
		match := migrationFile.FindStringSubmatch(e.Name())
		if match == nil || !e.Type().IsRegular() {
			return nil, fmt.Errorf("migrations: unexpected entry %q: want files named NNNN_name.sql", e.Name())
		}
		version, err := strconv.Atoi(match[1])
		if err != nil {
			return nil, fmt.Errorf("migrations: %s: %w", e.Name(), err)
		}
		if n := len(ms); n > 0 && ms[n-1].version == version {
			return nil, fmt.Errorf("migrations: %s and %s have the same version", ms[n-1].file, e.Name())
		}
		if want := len(ms) + 1; version != want {
			return nil, fmt.Errorf("migrations: found %s where version %04d was expected; versions start at 0001 and must not have gaps", e.Name(), want)
		}
		body, err := fs.ReadFile(fsys, e.Name())
		if err != nil {
			return nil, fmt.Errorf("migrations: %w", err)
		}
		ms = append(ms, migration{version: version, name: match[2], file: e.Name(), sql: string(body)})
	}
	return ms, nil
}

// migrate applies the migrations in fsys that the database does not have
// yet, in order, each in its own transaction, and returns the resulting
// schema version. Running it again is a no-op. It fails without changing
// anything if the database history does not match the migrations, and with
// ErrSchemaTooNew if the database is ahead of them.
func migrate(ctx context.Context, db *sql.DB, fsys fs.FS) (int, error) {
	ms, err := loadMigrations(fsys)
	if err != nil {
		return 0, err
	}
	if _, err := db.ExecContext(ctx, createSchemaMigrations); err != nil {
		return 0, fmt.Errorf("create schema_migrations: %w", err)
	}
	applied, err := appliedMigrations(ctx, db)
	if err != nil {
		return 0, err
	}
	if err := checkHistory(applied, ms); err != nil {
		return 0, err
	}
	for _, m := range ms[len(applied):] {
		if err := apply(ctx, db, m); err != nil {
			return 0, err
		}
	}
	// Another process may have migrated the database at the same time. Check
	// the final history so that both agree on it.
	if applied, err = appliedMigrations(ctx, db); err != nil {
		return 0, err
	}
	if err := checkHistory(applied, ms); err != nil {
		return 0, err
	}
	return len(applied), nil
}

// apply runs one migration and records it, in one transaction.
func apply(ctx context.Context, db *sql.DB, m migration) error {
	// BEGIN IMMEDIATE (see dsnParams): concurrent migrators queue here.
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("migration %s: %w", m.file, err)
	}
	defer tx.Rollback() // no-op after Commit

	var current int
	if err := tx.QueryRowContext(ctx, "SELECT COALESCE(MAX(version), 0) FROM schema_migrations").Scan(&current); err != nil {
		return fmt.Errorf("migration %s: %w", m.file, err)
	}
	if current >= m.version {
		return nil // applied by another process in the meantime
	}
	if _, err := tx.ExecContext(ctx, m.sql); err != nil {
		return fmt.Errorf("migration %s: %w", m.file, err)
	}
	if _, err := tx.ExecContext(ctx,
		"INSERT INTO schema_migrations (version, name, applied_at) VALUES (?, ?, ?)",
		m.version, m.name, time.Now().Unix(),
	); err != nil {
		return fmt.Errorf("migration %s: record: %w", m.file, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("migration %s: commit: %w", m.file, err)
	}
	return nil
}

func appliedMigrations(ctx context.Context, db *sql.DB) ([]appliedMigration, error) {
	rows, err := db.QueryContext(ctx, "SELECT version, name FROM schema_migrations ORDER BY version")
	if err != nil {
		return nil, fmt.Errorf("read schema_migrations: %w", err)
	}
	defer rows.Close()
	var applied []appliedMigration
	for rows.Next() {
		var a appliedMigration
		if err := rows.Scan(&a.version, &a.name); err != nil {
			return nil, fmt.Errorf("read schema_migrations: %w", err)
		}
		applied = append(applied, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read schema_migrations: %w", err)
	}
	return applied, nil
}

// checkHistory compares the migrations recorded in the database with the
// ones compiled into the binary.
func checkHistory(applied []appliedMigration, ms []migration) error {
	if n := len(applied); n > 0 && applied[n-1].version > len(ms) {
		return fmt.Errorf("%w: the database is at version %d, this binary knows versions up to %d",
			ErrSchemaTooNew, applied[n-1].version, len(ms))
	}
	for i, a := range applied {
		if a.version != i+1 {
			return fmt.Errorf("schema_migrations is inconsistent: version %d is missing", i+1)
		}
		if a.name != ms[i].name {
			return fmt.Errorf("migration %04d was applied as %q, but this binary has %s", a.version, a.name, ms[i].file)
		}
	}
	return nil
}

func currentVersion(ctx context.Context, db *sql.DB) (int, error) {
	var v int
	if err := db.QueryRowContext(ctx, "SELECT COALESCE(MAX(version), 0) FROM schema_migrations").Scan(&v); err != nil {
		return 0, fmt.Errorf("read schema version: %w", err)
	}
	return v, nil
}

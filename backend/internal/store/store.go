// Package store owns the SQLite database: it opens it with the settings the
// service relies on and keeps the schema up to date with the migrations
// embedded in the binary.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite" // registers the "sqlite" driver (pure Go, no cgo)
)

// dsnParams configures every connection in the pool:
//
//   - busy_timeout(5000): wait up to 5 s for a lock instead of failing at once.
//   - journal_mode(WAL): readers and the single writer do not block each other.
//   - foreign_keys(1): enforce REFERENCES constraints; SQLite leaves them off.
//   - synchronous(NORMAL): the database stays consistent after a crash and
//     only the latest commits can be lost on power failure; much faster than
//     FULL in WAL mode.
//   - _txlock=immediate: BEGIN takes the write lock at once, so a read-write
//     transaction cannot fail with SQLITE_BUSY halfway through. Read-only work
//     should use plain queries or sql.TxOptions{ReadOnly: true}.
const dsnParams = "_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)&_pragma=synchronous(NORMAL)&_txlock=immediate"

// maxOpenConns bounds the pool. In WAL mode readers run in parallel with one
// writer; writers wait for each other up to busy_timeout.
const maxOpenConns = 4

// Store is the service database.
type Store struct {
	db *sql.DB
}

// Open opens the database at path, creating the file if it does not exist,
// checks the connection settings and applies pending migrations. It refuses
// a database whose schema is newer than this binary (see ErrSchemaTooNew).
func Open(ctx context.Context, path string) (*Store, error) {
	if !filepath.IsAbs(path) || strings.ContainsRune(path, '?') {
		return nil, fmt.Errorf("database path %q must be absolute and must not contain '?'", path)
	}
	if err := ensureFile(path); err != nil {
		return nil, err
	}
	// A plain path (not a "file:" URI) keeps SQLite's own URI parameters out of
	// reach: the driver strips the query before opening the file.
	db, err := sql.Open("sqlite", path+"?"+dsnParams)
	if err != nil {
		return nil, fmt.Errorf("open database %s: %w", path, err)
	}
	db.SetMaxOpenConns(maxOpenConns)
	db.SetMaxIdleConns(maxOpenConns)

	if err := checkSettings(ctx, db); err != nil {
		db.Close()
		return nil, fmt.Errorf("open database %s: %w", path, err)
	}
	if _, err := migrate(ctx, db, embeddedMigrations()); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate database %s: %w", path, err)
	}
	return &Store{db: db}, nil
}

// Close closes the database. Call it after the last request has finished.
func (s *Store) Close() error {
	return s.db.Close()
}

// Ping checks that the database answers.
func (s *Store) Ping(ctx context.Context) error {
	return s.db.PingContext(ctx)
}

// SchemaVersion returns the version of the newest applied migration.
func (s *Store) SchemaVersion(ctx context.Context) (int, error) {
	return currentVersion(ctx, s.db)
}

// ensureFile creates the database file with mode 0600 if it is missing.
// SQLite would create it with mode 0644; the -wal and -shm files it adds
// later take the mode of the database file.
func ensureFile(path string) error {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o600)
	if err == nil {
		return f.Close()
	}
	if !errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("create database file: %w", err)
	}
	fi, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("database file: %w", err)
	}
	if !fi.Mode().IsRegular() {
		return fmt.Errorf("database path %s is not a regular file", path)
	}
	return nil
}

// checkSettings verifies that the DSN settings took effect. journal_mode in
// particular falls back silently when the file system cannot do WAL.
func checkSettings(ctx context.Context, db *sql.DB) error {
	var mode string
	if err := db.QueryRowContext(ctx, "PRAGMA journal_mode").Scan(&mode); err != nil {
		return err
	}
	if mode != "wal" {
		return fmt.Errorf("journal_mode is %q, want \"wal\" (does the file system support shared memory?)", mode)
	}
	var foreignKeys int
	if err := db.QueryRowContext(ctx, "PRAGMA foreign_keys").Scan(&foreignKeys); err != nil {
		return err
	}
	if foreignKeys != 1 {
		return errors.New("foreign key enforcement is off")
	}
	return nil
}

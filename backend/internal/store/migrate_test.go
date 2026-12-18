package store

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
)

// rawDB opens a database with the production settings but no migrations.
func rawDB(t *testing.T) (*sql.DB, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.db")
	db, err := sql.Open("sqlite", path+"?"+dsnParams)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db, path
}

func files(names ...string) fstest.MapFS {
	fsys := fstest.MapFS{}
	for i, name := range names {
		table := strings.TrimSuffix(name[5:], ".sql")
		fsys[name] = &fstest.MapFile{Data: []byte("CREATE TABLE t" + string(rune('0'+i)) + "_" + table + " (id INTEGER PRIMARY KEY);")}
	}
	return fsys
}

func countRows(t *testing.T, db *sql.DB) int {
	t.Helper()
	var n int
	if err := db.QueryRow("SELECT count(*) FROM schema_migrations").Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestEmbeddedMigrationsAreValid(t *testing.T) {
	ms, err := loadMigrations(embeddedMigrations())
	if err != nil {
		t.Fatal(err)
	}
	if len(ms) == 0 || ms[0].file != "0001_init.sql" || ms[0].name != "init" {
		t.Fatalf("first embedded migration = %+v, want 0001_init.sql", ms)
	}
}

func TestMigrateFresh(t *testing.T) {
	db, _ := rawDB(t)
	ctx := context.Background()
	v, err := migrate(ctx, db, files("0001_init.sql", "0002_users.sql", "0003_keys.sql"))
	if err != nil {
		t.Fatal(err)
	}
	if v != 3 {
		t.Fatalf("version = %d, want 3", v)
	}
	rows, err := db.Query("SELECT version, name FROM schema_migrations ORDER BY version")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var got []string
	for rows.Next() {
		var version int
		var name string
		if err := rows.Scan(&version, &name); err != nil {
			t.Fatal(err)
		}
		got = append(got, name)
	}
	if strings.Join(got, ",") != "init,users,keys" {
		t.Fatalf("applied = %v, want [init users keys] in order", got)
	}
}

func TestMigrateIsIdempotent(t *testing.T) {
	db, _ := rawDB(t)
	ctx := context.Background()
	fsys := files("0001_init.sql", "0002_users.sql")
	if _, err := migrate(ctx, db, fsys); err != nil {
		t.Fatal(err)
	}
	var before int64
	if err := db.QueryRow("SELECT sum(applied_at) FROM schema_migrations").Scan(&before); err != nil {
		t.Fatal(err)
	}
	// The migrations use CREATE TABLE without IF NOT EXISTS, so running them
	// a second time would fail.
	v, err := migrate(ctx, db, fsys)
	if err != nil {
		t.Fatalf("second migrate: %v", err)
	}
	if v != 2 || countRows(t, db) != 2 {
		t.Fatalf("after second migrate: version %d, %d rows; want 2 and 2", v, countRows(t, db))
	}
	var after int64
	if err := db.QueryRow("SELECT sum(applied_at) FROM schema_migrations").Scan(&after); err != nil {
		t.Fatal(err)
	}
	if after != before {
		t.Fatal("second migrate rewrote schema_migrations")
	}
}

func TestMigrateAppliesOnlyPending(t *testing.T) {
	db, _ := rawDB(t)
	ctx := context.Background()
	if _, err := migrate(ctx, db, files("0001_init.sql")); err != nil {
		t.Fatal(err)
	}
	v, err := migrate(ctx, db, files("0001_init.sql", "0002_users.sql", "0003_keys.sql"))
	if err != nil {
		t.Fatal(err)
	}
	if v != 3 || countRows(t, db) != 3 {
		t.Fatalf("version %d, %d rows; want 3 and 3", v, countRows(t, db))
	}
}

func TestMigrateRefusesNewerSchema(t *testing.T) {
	db, _ := rawDB(t)
	ctx := context.Background()
	if _, err := migrate(ctx, db, files("0001_init.sql", "0002_users.sql", "0003_keys.sql")); err != nil {
		t.Fatal(err)
	}
	_, err := migrate(ctx, db, files("0001_init.sql", "0002_users.sql"))
	if !errors.Is(err, ErrSchemaTooNew) {
		t.Fatalf("migrate = %v, want ErrSchemaTooNew", err)
	}
	if countRows(t, db) != 3 {
		t.Fatal("refused migrate changed schema_migrations")
	}
}

func TestMigrateRefusesDifferentHistory(t *testing.T) {
	db, _ := rawDB(t)
	ctx := context.Background()
	if _, err := migrate(ctx, db, files("0001_init.sql", "0002_users.sql")); err != nil {
		t.Fatal(err)
	}
	_, err := migrate(ctx, db, files("0001_init.sql", "0002_accounts.sql", "0003_keys.sql"))
	if err == nil || !strings.Contains(err.Error(), "0002_accounts.sql") {
		t.Fatalf("migrate = %v, want an error about 0002_accounts.sql", err)
	}
	if countRows(t, db) != 2 {
		t.Fatal("refused migrate applied migrations")
	}
}

// A failing migration leaves no trace: neither its statements nor its row.
func TestMigrateRollsBackFailedMigration(t *testing.T) {
	db, _ := rawDB(t)
	ctx := context.Background()
	fsys := fstest.MapFS{
		"0001_init.sql":   {Data: []byte("-- nothing")},
		"0002_broken.sql": {Data: []byte("CREATE TABLE half (id INTEGER PRIMARY KEY);\nTHIS IS NOT SQL;")},
	}
	_, err := migrate(ctx, db, fsys)
	if err == nil || !strings.Contains(err.Error(), "0002_broken.sql") {
		t.Fatalf("migrate = %v, want an error about 0002_broken.sql", err)
	}
	if countRows(t, db) != 1 {
		t.Fatalf("%d rows in schema_migrations, want 1", countRows(t, db))
	}
	var n int
	if err := db.QueryRow("SELECT count(*) FROM sqlite_schema WHERE name = 'half'").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatal("table from the failed migration exists")
	}
}

func TestMigrateConcurrently(t *testing.T) {
	_, path := rawDB(t)
	fsys := files("0001_init.sql", "0002_users.sql", "0003_keys.sql")

	var wg sync.WaitGroup
	errs := make(chan error, 4)
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			db, err := sql.Open("sqlite", path+"?"+dsnParams)
			if err != nil {
				errs <- err
				return
			}
			defer db.Close()
			_, err = migrate(context.Background(), db, fsys)
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Error(err)
		}
	}

	db, err := sql.Open("sqlite", path+"?"+dsnParams)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if n := countRows(t, db); n != 3 {
		t.Fatalf("%d rows in schema_migrations, want 3", n)
	}
}

func TestLoadMigrationsRejects(t *testing.T) {
	ok := &fstest.MapFile{Data: []byte("-- ok")}
	cases := map[string]fstest.MapFS{
		"gap":            {"0001_init.sql": ok, "0003_keys.sql": ok},
		"missing first":  {"0002_users.sql": ok},
		"zero version":   {"0000_init.sql": ok, "0001_users.sql": ok},
		"duplicate":      {"0001_init.sql": ok, "0002_users.sql": ok, "0002_keys.sql": ok},
		"short number":   {"001_init.sql": ok},
		"no name":        {"0001_.sql": ok},
		"dash":           {"0001-init.sql": ok},
		"upper case":     {"0001_Init.sql": ok},
		"extension":      {"0001_init.SQL": ok},
		"other file":     {"0001_init.sql": ok, "README.md": ok},
		"subdirectory":   {"0001_init.sql": ok, "0002_users.sql/x": ok},
		"trailing under": {"0001_init_.sql": ok},
	}
	for name, fsys := range cases {
		if ms, err := loadMigrations(fsys); err == nil {
			t.Errorf("%s: loadMigrations succeeded with %d migrations, want an error", name, len(ms))
		}
	}
}

func TestLoadMigrationsErrors(t *testing.T) {
	ok := &fstest.MapFile{Data: []byte("-- ok")}
	_, err := loadMigrations(fstest.MapFS{"0001_init.sql": ok, "0003_keys.sql": ok})
	if err == nil || !strings.Contains(err.Error(), "0003_keys.sql") || !strings.Contains(err.Error(), "0002") {
		t.Errorf("gap error = %v, want it to name 0003_keys.sql and version 0002", err)
	}
	_, err = loadMigrations(fstest.MapFS{"0001_init.sql": ok, "0001_users.sql": ok})
	if err == nil || !strings.Contains(err.Error(), "0001_init.sql") || !strings.Contains(err.Error(), "0001_users.sql") {
		t.Errorf("duplicate error = %v, want it to name both files", err)
	}
}

package postgres

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestRunMigrations(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("mock error: %v", err)
	}
	defer db.Close()

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "00002_skip.sql"), []byte("CREATE TABLE skipped (id INT)"), 0o644); err != nil {
		t.Fatalf("write error: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "00001_init.sql"), []byte("CREATE TABLE example (id INT)"), 0o644); err != nil {
		t.Fatalf("write error: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("ignore"), 0o644); err != nil {
		t.Fatalf("write error: %v", err)
	}

	mock.ExpectExec(regexp.QuoteMeta(`CREATE TABLE IF NOT EXISTS schema_migrations (name TEXT PRIMARY KEY)`)).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE name = $1)`)).
		WithArgs("00001_init.sql").
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("CREATE TABLE example (id INT)")).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(regexp.QuoteMeta(`INSERT INTO schema_migrations (name) VALUES ($1)`)).
		WithArgs("00001_init.sql").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE name = $1)`)).
		WithArgs("00002_skip.sql").
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))

	if err := RunMigrations(context.Background(), db, dir); err != nil {
		t.Fatalf("unexpected migration error: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestRunMigrationsErrors(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("mock error: %v", err)
	}
	defer db.Close()

	mock.ExpectExec(regexp.QuoteMeta(`CREATE TABLE IF NOT EXISTS schema_migrations (name TEXT PRIMARY KEY)`)).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := RunMigrations(context.Background(), db, filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("expected read dir error")
	}

	db, mock, err = sqlmock.New()
	if err != nil {
		t.Fatalf("mock error: %v", err)
	}
	defer db.Close()
	mock.ExpectExec(regexp.QuoteMeta(`CREATE TABLE IF NOT EXISTS schema_migrations (name TEXT PRIMARY KEY)`)).
		WillReturnError(os.ErrPermission)
	if err := RunMigrations(context.Background(), db, t.TempDir()); err == nil {
		t.Fatal("expected schema migration error")
	}
}

func TestMigrationApplied(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("mock error: %v", err)
	}
	defer db.Close()
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE name = $1)`)).
		WithArgs("001.sql").
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	applied, err := migrationApplied(context.Background(), db, "001.sql")
	if err != nil || !applied {
		t.Fatalf("unexpected result: %v %v", applied, err)
	}
}

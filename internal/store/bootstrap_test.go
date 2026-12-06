package store

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestBootstrapAdmin(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "data", "panel.db")
	db, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := EnsureAdmin(ctx, db, ""); err == nil {
		t.Fatal("expected missing secret to fail")
	}
	if _, err := FindUser(ctx, db, "admin"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("unexpected account after failed bootstrap: %v", err)
	}
	other, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	errs := make(chan error, 2)
	for _, conn := range []*sql.DB{db, other} {
		go func() { errs <- EnsureAdmin(ctx, conn, "initial-passphrase") }()
	}
	for range 2 {
		if err := <-errs; err != nil {
			t.Fatal(err)
		}
	}
	original, err := FindUser(ctx, db, "admin")
	if err != nil {
		t.Fatal(err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(original.Hash), []byte("initial-passphrase")); err != nil {
		t.Fatal(err)
	}
	for _, password := range []string{"", "different-passphrase"} {
		if err := EnsureAdmin(ctx, other, password); err != nil {
			t.Fatal(err)
		}
	}
	var count int
	if err := db.QueryRow("SELECT count(*) FROM users").Scan(&count); err != nil || count != 1 {
		t.Fatalf("count=%d, err=%v", count, err)
	}
	persisted, err := FindUser(ctx, other, "admin")
	if err != nil || persisted != original {
		t.Fatalf("bootstrap changed the existing account: %v", err)
	}
}

func TestStoreRejectsUnavailableDatabase(t *testing.T) {
	ctx := context.Background()
	if db, err := Open(ctx, t.TempDir()); err == nil {
		db.Close()
		t.Fatal("a directory cannot be a database file")
	}
	db, err := Open(ctx, filepath.Join(t.TempDir(), "panel.db"))
	if err != nil {
		t.Fatal(err)
	}
	db.Close()
	if err := EnsureAdmin(ctx, db, "secret"); err == nil {
		t.Fatal("expected failure on closed database")
	}
	if _, err := UserExists(ctx, db, 1); err == nil {
		t.Fatal("expected lookup error on closed database")
	}
}

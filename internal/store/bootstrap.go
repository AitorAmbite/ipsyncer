package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/AitorAmbite/ipsyncer/internal/auth"
)

func EnsureAdmin(ctx context.Context, db *sql.DB, password string) error {
	if _, err := FindUser(ctx, db, "admin"); !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	// The unique constraint resolves a race between independent processes.
	// Hash before taking a write lock.
	hash, err := auth.HashPassword(password)
	if err != nil {
		return err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO users (username, password_hash, created_at)
		VALUES ('admin', ?, ?) ON CONFLICT(username) DO NOTHING`,
		hash, time.Now().UTC().Format(time.RFC3339)); err != nil {
		return fmt.Errorf("crear cuenta admin: %w", err)
	}
	return tx.Commit()
}

package store

import (
	"context"
	"database/sql"
)

type User struct {
	ID   int64
	Hash string
}

func FindUser(ctx context.Context, db *sql.DB, username string) (User, error) {
	var user User
	err := db.QueryRowContext(ctx, "SELECT id, password_hash FROM users WHERE username = ?", username).
		Scan(&user.ID, &user.Hash)
	return user, err
}

func UserExists(ctx context.Context, db *sql.DB, id int64) (bool, error) {
	var found bool
	err := db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM users WHERE id = ?)", id).Scan(&found)
	return found, err
}

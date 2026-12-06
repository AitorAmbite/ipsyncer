package store

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"net/url"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

//go:embed migrations/001_users.sql
var schema string

//go:embed migrations/002_cloudflare.sql
var cloudflareSchema string

//go:embed migrations/003_sync.sql
var syncSchema string

//go:embed migrations/004_multi_targets.sql
var multiSchema string

func Open(ctx context.Context, path string) (*sql.DB, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, err
	}
	// Precreate the database with user-only permissions.
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err := file.Close(); err != nil {
		return nil, err
	}
	uri := url.URL{Scheme: "file", Path: path, RawQuery: "_pragma=busy_timeout%285000%29"}
	db, err := sql.Open("sqlite", uri.String())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if err := migrate(ctx, db); err != nil {
		db.Close()
		return nil, fmt.Errorf("migración SQLite: %w", err)
	}
	return db, nil
}

func migrate(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, schema+"\n"+cloudflareSchema+"\n"+syncSchema); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, multiSchema); err != nil {
		return err
	}
	var applied int
	if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM schema_versions WHERE version=4").Scan(&applied); err != nil {
		return err
	}
	if applied == 0 {
		if _, err := tx.ExecContext(ctx, `INSERT INTO sync_targets(zone_id,record_id,record_name,invalid_reason)
   SELECT zone_id,record_id,record_name,target_invalid_reason FROM sync_config WHERE zone_id IS NOT NULL;
   INSERT INTO sync_target_results(target_id,cloudflare_version,cycle_id,checked_at,public_ip,status,reason)
   SELECT t.id,r.cloudflare_version,0,r.checked_at,r.public_ip,r.status,r.reason
   FROM sync_targets t JOIN sync_config c ON c.zone_id=t.zone_id AND c.record_id=t.record_id
   JOIN sync_result r ON r.target_revision=c.target_revision
   JOIN cloudflare_config f ON f.version=r.cloudflare_version;
   INSERT INTO schema_versions(version) VALUES(4);`); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, "UPDATE sync_collection SET status='interrupted' WHERE status='running'"); err != nil {
		return err
	}
	return tx.Commit()
}

package store

import (
	"database/sql"
	"path/filepath"
	"testing"
)

func TestSyncMigrationPreservesExistingRowsAndInterval(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "existing.db")
	old, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := old.ExecContext(ctx, schema+"\n"+cloudflareSchema+`
		INSERT INTO users (username,password_hash,created_at) VALUES ('admin','existing-hash','2026-12-06T00:00:00Z');
		INSERT INTO cloudflare_config VALUES (1,1,'user','',x'1234',x'5678',1,'[]','{}');
	`); err != nil {
		old.Close()
		t.Fatal(err)
	}
	if err := old.Close(); err != nil {
		t.Fatal(err)
	}
	db, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if cfg, err := LoadSyncConfig(ctx, db); err != nil || cfg.IntervalMinutes != 5 || cfg.Target != nil {
		t.Fatalf("migrated defaults: %+v %v", cfg, err)
	}
	if applied, err := SaveSyncInterval(ctx, db, 19); err != nil || !applied {
		t.Fatalf("interval update: %v %v", applied, err)
	}
	if err := migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	user, err := FindUser(ctx, db, "admin")
	if err != nil || user.Hash != "existing-hash" {
		t.Fatalf("legacy user not preserved: %v", err)
	}
	cf, err := LoadCloudflare(ctx, db)
	if err != nil || cf.Version != 1 || len(cf.Ciphertext) != 2 || cf.Ciphertext[0] != 0x12 {
		t.Fatalf("legacy integration not preserved: %v", err)
	}
	cfg, err := LoadSyncConfig(ctx, db)
	if err != nil || cfg.IntervalMinutes != 19 || cfg.ScheduleRevision != 1 {
		t.Fatalf("idempotent migration did not preserve settings: %+v %v", cfg, err)
	}
}

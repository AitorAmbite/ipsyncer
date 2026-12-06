package store

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
)

func TestMultiTargetMigrationDoesNotRestoreRemovedTarget(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "legacy.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(schema + cloudflareSchema + syncSchema)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`UPDATE sync_config SET interval_minutes=17,zone_id='z',record_id='r',record_name='home.test' WHERE id=1`)
	if err != nil {
		t.Fatal(err)
	}
	db.Close()
	db, err = Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	c, err := LoadTargets(ctx, db)
	if err != nil || len(c.Targets) != 1 {
		t.Fatalf("migration: %+v %v", c, err)
	}
	cfg, err := LoadSyncConfig(ctx, db)
	if err != nil || cfg.IntervalMinutes != 17 {
		t.Fatalf("interval: %+v %v", cfg, err)
	}
	if _, err = RemoveTarget(ctx, db, c.Targets[0].Target, c.Targets[0].Revision); err != nil {
		t.Fatal(err)
	}
	db.Close()
	for range 2 {
		db, err = Open(ctx, path)
		if err != nil {
			t.Fatal(err)
		}
		c, err = LoadTargets(ctx, db)
		if err != nil || len(c.Targets) != 0 {
			t.Fatalf("removed destination restored: %+v %v", c, err)
		}
		db.Close()
	}
}

func TestMultiTargetsPreserveOtherSelectionsAndRejectStaleGeneration(t *testing.T) {
	ctx := context.Background()
	db, err := Open(ctx, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	// Integration version zero suffices for testing the transactional store boundary.
	a, rev, err := AddTarget(ctx, db, Target{ZoneID: "z", RecordID: "a", Name: "a.test"}, 0, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	same, sameRev, err := AddTarget(ctx, db, a.Target, rev, 0, 0)
	if err != nil || same.Revision != a.Revision || sameRev != rev {
		t.Fatalf("duplicate changed selection: %+v %d %v", same, sameRev, err)
	}
	b, rev, err := AddTarget(ctx, db, Target{ZoneID: "other", RecordID: "b", Name: "b.test"}, rev, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err = AddTarget(ctx, db, Target{ZoneID: "z", RecordID: "c", Name: "c.test"}, 0, 0, 0); err != ErrConflict {
		t.Fatalf("stale add: %v", err)
	}
	rev, err = RemoveTarget(ctx, db, a.Target, a.Revision)
	if err != nil {
		t.Fatal(err)
	}
	recreated, _, err := AddTarget(ctx, db, a.Target, rev, 0, 0)
	if err != nil || recreated.Revision <= a.Revision {
		t.Fatalf("generation: %+v %v", recreated, err)
	}
	if _, err = RemoveTarget(ctx, db, a.Target, a.Revision); err != ErrConflict {
		t.Fatalf("stale removal: %v", err)
	}
	c, err := LoadTargets(ctx, db)
	if err != nil || len(c.Targets) != 2 || c.Targets[0].Revision != b.Revision {
		t.Fatalf("other selection lost: %+v %v", c, err)
	}
}

func TestMultiMigrationFailureRollsBackMarkerAndSelection(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "legacy.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(schema + cloudflareSchema + syncSchema + multiSchema); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`UPDATE sync_config SET zone_id='z',record_id='r',record_name='home.test' WHERE id=1;
 CREATE TRIGGER reject_import BEFORE INSERT ON sync_targets BEGIN SELECT RAISE(ABORT,'test import failure'); END`); err != nil {
		t.Fatal(err)
	}
	db.Close()
	opened, err := Open(ctx, path)
	if err == nil {
		opened.Close()
		t.Fatal("migration succeeded despite import failure")
	}
	db, err = sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, table := range []string{"schema_versions", "sync_targets"} {
		var n int
		if err = db.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&n); err != nil || n != 0 {
			t.Fatalf("partial migration in %s: %d %v", table, n, err)
		}
	}
	if _, err = db.Exec("DROP TRIGGER reject_import"); err != nil {
		t.Fatal(err)
	}
	db.Close()
	db, err = Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	c, err := LoadTargets(ctx, db)
	if err != nil || len(c.Targets) != 1 {
		t.Fatalf("retry failed: %+v %v", c, err)
	}
}

func TestCycleReopenMarksInterruptedAndManualKeepsPeriodicClassification(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "cycles.db")
	db, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = StartCycle(ctx, db, "periodic", 2); err != nil {
		t.Fatal(err)
	}
	db.Close()
	db, err = Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var status string
	var periodic int64
	if err = db.QueryRow("SELECT status,last_periodic_cycle_id FROM sync_collection").Scan(&status, &periodic); err != nil || status != "interrupted" || periodic != 1 {
		t.Fatalf("reopen: %s %d %v", status, periodic, err)
	}
	if _, err = StartCycle(ctx, db, "manual", 1); err != nil {
		t.Fatal(err)
	}
	if err = db.QueryRow("SELECT last_periodic_cycle_id FROM sync_collection").Scan(&periodic); err != nil || periodic != 1 {
		t.Fatalf("manual changed periodic reference: %d %v", periodic, err)
	}
}

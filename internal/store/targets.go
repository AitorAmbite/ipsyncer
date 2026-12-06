package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

type WatchedTarget struct {
	Target
	Revision      int64  `json:"target_revision"`
	InvalidReason string `json:"-"`
}

type Collection struct {
	Revision int64
	Targets  []WatchedTarget
}

func LoadTargets(ctx context.Context, db queryReader) (Collection, error) {
	var c Collection
	if err := db.QueryRowContext(ctx, "SELECT revision FROM sync_collection WHERE id=1").Scan(&c.Revision); err != nil {
		return c, err
	}
	rows, err := db.QueryContext(ctx, "SELECT id,zone_id,record_id,record_name,invalid_reason FROM sync_targets ORDER BY id")
	if err != nil {
		return c, err
	}
	c.Targets = []WatchedTarget{}
	for rows.Next() {
		var t WatchedTarget
		if err = rows.Scan(&t.Revision, &t.ZoneID, &t.RecordID, &t.Name, &t.InvalidReason); err != nil {
			rows.Close()
			return c, err
		}
		c.Targets = append(c.Targets, t)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return c, err
	}
	return c, nil
}

func AddTarget(ctx context.Context, db *sql.DB, t Target, collectionRevision, integrationVersion, generation int64) (WatchedTarget, int64, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return WatchedTarget{}, 0, err
	}
	defer tx.Rollback()
	var revision, version int64
	if err = tx.QueryRowContext(ctx, `SELECT revision,COALESCE((SELECT version FROM cloudflare_config WHERE id=1),0) FROM sync_collection WHERE id=1`).Scan(&revision, &version); err != nil {
		return WatchedTarget{}, 0, err
	}
	if revision != collectionRevision || version != integrationVersion {
		return WatchedTarget{}, 0, ErrConflict
	}
	current := WatchedTarget{Target: t}
	err = tx.QueryRowContext(ctx, "SELECT id,record_name,invalid_reason FROM sync_targets WHERE zone_id=? AND record_id=?", t.ZoneID, t.RecordID).Scan(&current.Revision, &current.Name, &current.InvalidReason)
	if err == nil {
		if current.InvalidReason == "" && current.Name == t.Name {
			return current, revision, tx.Commit()
		}
		if generation != current.Revision {
			return WatchedTarget{}, 0, ErrConflict
		}
		if _, err = tx.ExecContext(ctx, "DELETE FROM sync_target_results WHERE target_id=?", current.Revision); err != nil {
			return current, 0, err
		}
		if _, err = tx.ExecContext(ctx, "DELETE FROM sync_targets WHERE id=?", current.Revision); err != nil {
			return current, 0, err
		}
	} else if !errors.Is(err, sql.ErrNoRows) {
		return current, 0, err
	}
	result, err := tx.ExecContext(ctx, "INSERT INTO sync_targets(zone_id,record_id,record_name) VALUES(?,?,?)", t.ZoneID, t.RecordID, t.Name)
	if err != nil {
		return current, 0, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return current, 0, err
	}
	if _, err = tx.ExecContext(ctx, "UPDATE sync_collection SET revision=revision+1 WHERE id=1"); err != nil {
		return current, 0, err
	}
	return WatchedTarget{Target: t, Revision: id}, revision + 1, tx.Commit()
}

func RemoveTarget(ctx context.Context, db *sql.DB, t Target, generation int64) (int64, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	ok, err := changed(tx.ExecContext(ctx, "DELETE FROM sync_targets WHERE id=? AND zone_id=? AND record_id=?", generation, t.ZoneID, t.RecordID))
	if err != nil {
		return 0, err
	}
	if !ok {
		return 0, ErrConflict
	}
	if _, err = tx.ExecContext(ctx, "DELETE FROM sync_target_results WHERE target_id=?", generation); err != nil {
		return 0, err
	}
	var revision int64
	if err = tx.QueryRowContext(ctx, "UPDATE sync_collection SET revision=revision+1 WHERE id=1 RETURNING revision").Scan(&revision); err != nil {
		return 0, err
	}
	return revision, tx.Commit()
}

type TargetResult struct {
	SyncResult
	CycleID         int64
	PeriodicCycleID int64
	PeriodicStatus  string
	PeriodicVersion int64
	Version         int64
}

func LoadTargetResult(ctx context.Context, db queryReader, id int64) (*TargetResult, error) {
	var r TargetResult
	var checked string
	err := db.QueryRowContext(ctx, `SELECT checked_at,public_ip,status,reason,cycle_id,cloudflare_version,periodic_cycle_id,periodic_status,periodic_cloudflare_version FROM sync_target_results WHERE target_id=?`, id).Scan(&checked, &r.PublicIP, &r.Status, &r.Reason, &r.CycleID, &r.Version, &r.PeriodicCycleID, &r.PeriodicStatus, &r.PeriodicVersion)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	r.CheckedAt, err = time.Parse(time.RFC3339Nano, checked)
	return &r, err
}

func StartCycle(ctx context.Context, db *sql.DB, kind string, count int) (int64, error) {
	var id int64
	err := db.QueryRowContext(ctx, `UPDATE sync_collection SET cycle_id=cycle_id+1,last_periodic_cycle_id=CASE WHEN ?='periodic' THEN cycle_id+1 ELSE last_periodic_cycle_id END,kind=?,status='running',started_at=?,finished_at='',target_count=?,completed_count=0,error_count=0 WHERE id=1 RETURNING cycle_id`, kind, kind, time.Now().UTC().Format(time.RFC3339Nano), count).Scan(&id)
	return id, err
}
func FinishCycle(ctx context.Context, db *sql.DB, id int64) error {
	_, err := db.ExecContext(ctx, `UPDATE sync_collection SET status='completed',finished_at=? WHERE id=1 AND cycle_id=?`, time.Now().UTC().Format(time.RFC3339Nano), id)
	return err
}
func SaveTargetResult(ctx context.Context, db *sql.DB, id, version, cycle int64, periodic bool, r SyncResult) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	pc := int64(0)
	ps := ""
	pv := int64(0)
	if periodic {
		pc = cycle
		ps = r.Status
		pv = version
	}
	ok, err := changed(tx.ExecContext(ctx, `INSERT INTO sync_target_results(target_id,cloudflare_version,cycle_id,checked_at,public_ip,status,reason,periodic_cycle_id,periodic_status,periodic_cloudflare_version)
 SELECT ?,?,?,?,?,?,?,?,?,? WHERE EXISTS(SELECT 1 FROM sync_targets WHERE id=?) AND (SELECT version FROM cloudflare_config WHERE id=1)=?
 ON CONFLICT(target_id) DO UPDATE SET cloudflare_version=excluded.cloudflare_version,cycle_id=excluded.cycle_id,checked_at=excluded.checked_at,public_ip=excluded.public_ip,status=excluded.status,reason=excluded.reason,
 periodic_cycle_id=CASE WHEN ? THEN excluded.periodic_cycle_id ELSE periodic_cycle_id END,
 periodic_status=CASE WHEN ? THEN excluded.periodic_status ELSE periodic_status END,
 periodic_cloudflare_version=CASE WHEN ? THEN excluded.periodic_cloudflare_version ELSE periodic_cloudflare_version END`, id, version, cycle, r.CheckedAt.UTC().Format(time.RFC3339Nano), r.PublicIP, r.Status, r.Reason, pc, ps, pv, id, version, periodic, periodic, periodic))
	if err != nil {
		return err
	}
	if ok {
		if _, err = tx.ExecContext(ctx, `UPDATE sync_collection SET completed_count=completed_count+1,error_count=error_count+? WHERE id=1 AND cycle_id=?`, boolInt(r.Status == "error"), cycle); err != nil {
			return err
		}
		if r.Reason == "record_unavailable" {
			updated, e := changed(tx.ExecContext(ctx, `UPDATE sync_targets SET invalid_reason='record_unavailable' WHERE id=? AND invalid_reason=''`, id))
			if e != nil {
				return e
			}
			if updated {
				if _, err = tx.ExecContext(ctx, `UPDATE sync_collection SET revision=revision+1 WHERE id=1`); err != nil {
					return err
				}
			}
		}
	}
	if !ok {
		if _, err = tx.ExecContext(ctx, "UPDATE sync_collection SET target_count=target_count-1 WHERE cycle_id=?", cycle); err != nil {
			return err
		}
	}

	return tx.Commit()
}
func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

type queryReader interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

func LoadTarget(ctx context.Context, db queryReader, id int64) (WatchedTarget, error) {
	var t WatchedTarget
	err := db.QueryRowContext(ctx, "SELECT id,zone_id,record_id,record_name,invalid_reason FROM sync_targets WHERE id=?", id).Scan(&t.Revision, &t.ZoneID, &t.RecordID, &t.Name, &t.InvalidReason)
	return t, err
}

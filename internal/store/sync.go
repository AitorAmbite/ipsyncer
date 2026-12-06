package store

import (
	"context"
	"database/sql"
	"errors"
	"math"
	"time"
)

const MaxIntervalMinutes = math.MaxInt64 / int64(time.Minute)

type Target struct {
	ZoneID   string `json:"zone_id"`
	RecordID string `json:"record_id"`
	Name     string `json:"name"`
}

type SyncConfig struct {
	IntervalMinutes  int64
	Target           *Target
	InvalidReason    string
	ScheduleRevision int64
	TargetRevision   int64
}

type SyncResult struct {
	CheckedAt time.Time
	PublicIP  string
	Status    string
	Reason    string
}

func LoadSyncConfig(ctx context.Context, db *sql.DB) (SyncConfig, error) {
	var cfg SyncConfig
	var zone, record, name sql.NullString
	err := db.QueryRowContext(ctx, `SELECT interval_minutes, zone_id, record_id, record_name,
		target_invalid_reason, schedule_revision, target_revision FROM sync_config WHERE id=1`).
		Scan(&cfg.IntervalMinutes, &zone, &record, &name, &cfg.InvalidReason, &cfg.ScheduleRevision, &cfg.TargetRevision)
	if zone.Valid {
		cfg.Target = &Target{ZoneID: zone.String, RecordID: record.String, Name: name.String}
	}
	return cfg, err
}

func SaveSyncInterval(ctx context.Context, db *sql.DB, minutes int64) (bool, error) {
	res, err := db.ExecContext(ctx, `UPDATE sync_config SET interval_minutes=?, schedule_revision=schedule_revision+1
		WHERE id=1 AND interval_minutes<>?`, minutes, minutes)
	return changed(res, err)
}

func SaveSyncTarget(ctx context.Context, db *sql.DB, target *Target, version, revision int64) (bool, error) {
	if target == nil {
		return changed(db.ExecContext(ctx, `UPDATE sync_config SET zone_id=NULL, record_id=NULL, record_name=NULL,
			target_invalid_reason='', schedule_revision=schedule_revision+CASE WHEN zone_id IS NULL THEN 0 ELSE 1 END,
			target_revision=target_revision+1 WHERE id=1`))
	}
	res, err := db.ExecContext(ctx, `UPDATE sync_config SET zone_id=?, record_id=?, record_name=?,
		target_invalid_reason='', schedule_revision=schedule_revision+1, target_revision=target_revision+1
		WHERE id=1 AND target_revision=? AND (SELECT version FROM cloudflare_config WHERE id=1)=?
		AND (zone_id IS NOT ? OR record_id IS NOT ? OR record_name IS NOT ? OR target_invalid_reason<>'')`,
		target.ZoneID, target.RecordID, target.Name, revision, version, target.ZoneID, target.RecordID, target.Name)
	updated, err := changed(res, err)
	if err != nil || updated {
		return updated, err
	}
	var currentVersion, currentRevision int64
	err = db.QueryRowContext(ctx, `SELECT COALESCE((SELECT version FROM cloudflare_config WHERE id=1),0),
		target_revision FROM sync_config WHERE id=1`).Scan(&currentVersion, &currentRevision)
	if err == nil && (currentVersion != version || currentRevision != revision) {
		err = ErrConflict
	}
	return false, err
}

func LoadSyncResult(ctx context.Context, db *sql.DB, targetRevision, cloudflareVersion int64) (*SyncResult, error) {
	var result SyncResult
	var checked string
	err := db.QueryRowContext(ctx, `SELECT checked_at, public_ip, status, reason FROM sync_result
		WHERE id=1 AND target_revision=? AND cloudflare_version=?`, targetRevision, cloudflareVersion).
		Scan(&checked, &result.PublicIP, &result.Status, &result.Reason)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	result.CheckedAt, err = time.Parse(time.RFC3339Nano, checked)
	return &result, err
}

func SaveSyncResult(ctx context.Context, db *sql.DB, targetRevision, cloudflareVersion int64, result SyncResult) error {
	return saveSyncResult(ctx, db, targetRevision, cloudflareVersion, result)
}

type sqlExecutor interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

func saveSyncResult(ctx context.Context, db sqlExecutor, targetRevision, cloudflareVersion int64, result SyncResult) error {
	_, err := db.ExecContext(ctx, `INSERT INTO sync_result
		(id, target_revision, cloudflare_version, checked_at, public_ip, status, reason)
		SELECT 1, ?, ?, ?, ?, ?, ?
		WHERE (SELECT target_revision FROM sync_config WHERE id=1)=?
		AND (SELECT version FROM cloudflare_config WHERE id=1)=?
		ON CONFLICT(id) DO UPDATE SET target_revision=excluded.target_revision,
		cloudflare_version=excluded.cloudflare_version, checked_at=excluded.checked_at,
		public_ip=excluded.public_ip, status=excluded.status, reason=excluded.reason`,
		targetRevision, cloudflareVersion, result.CheckedAt.UTC().Format(time.RFC3339Nano),
		result.PublicIP, result.Status, result.Reason, targetRevision, cloudflareVersion)
	return err
}

func BlockSyncTarget(ctx context.Context, db *sql.DB, targetRevision, cloudflareVersion int64, result SyncResult) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	applied, err := changed(tx.ExecContext(ctx, `UPDATE sync_config SET target_invalid_reason='record_unavailable',
		schedule_revision=schedule_revision+1, target_revision=target_revision+1
		WHERE id=1 AND target_revision=? AND target_invalid_reason=''
		AND (SELECT version FROM cloudflare_config WHERE id=1)=?`, targetRevision, cloudflareVersion))
	if err != nil || !applied {
		return err
	}
	if err := saveSyncResult(ctx, tx, targetRevision+1, cloudflareVersion, result); err != nil {
		return err
	}
	return tx.Commit()
}

func changed(result sql.Result, err error) (bool, error) {
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	return n != 0, err
}

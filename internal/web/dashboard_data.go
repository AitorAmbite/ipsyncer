package web

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/AitorAmbite/ipsyncer/internal/cloudflare"
	"github.com/AitorAmbite/ipsyncer/internal/store"
)

type Dashboard struct {
	PublicIP       *string           `json:"public_ip"`
	LastCheck      *time.Time        `json:"last_check_at"`
	WatchedCount   int               `json:"watched_count"`
	WatchableCount int               `json:"watchable_count"`
	SyncedCount    *int              `json:"synced_count"`
	PendingCount   *int              `json:"pending_count"`
	Records        []Record          `json:"records"`
	Target         *store.Target     `json:"target,omitempty"`
	Sync           *syncStatus       `json:"sync,omitempty"`
	Zones          []cloudflare.Zone `json:"zones,omitempty"`
}

type Record struct {
	ID      string  `json:"id"`
	Zone    string  `json:"zone"`
	Name    string  `json:"name"`
	Type    string  `json:"type"`
	Content *string `json:"content"`
	Proxied *bool   `json:"proxied"`
	TTL     *int    `json:"ttl"`
	Watched *bool   `json:"watched"`
	Status  *string `json:"status"`
}

func emptyDashboard(context.Context) (Dashboard, error) {
	return Dashboard{Records: []Record{}}, nil
}

type syncStatus struct {
	Status         string     `json:"status"`
	Reason         string     `json:"reason,omitempty"`
	CheckedAt      *time.Time `json:"checked_at,omitempty"`
	Manual         string     `json:"manual,omitempty"`
	TargetRevision int64      `json:"target_revision,omitempty"`
}

func (s *server) loadSyncDashboard(ctx context.Context, data *Dashboard) error {
	cfg, err := store.LoadSyncConfig(ctx, s.db)
	if err != nil {
		return err
	}
	integration, err := store.LoadCloudflare(ctx, s.db)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if cfg.Target == nil && integration.Version == 0 {
		return nil
	}
	if len(s.cfKey) == 32 {
		data.Zones = integration.Zones
	}
	data.Target = cfg.Target
	data.Sync = &syncStatus{Status: "waiting"}
	if cfg.Target == nil {
		data.Sync.Reason = "target_required"
		return nil
	}
	if cfg.InvalidReason != "" {
		data.Sync.Reason = cfg.InvalidReason
	} else if len(s.cfKey) != 32 || integration.Version == 0 {
		data.Sync.Reason = "configuration_unavailable"
		return nil
	} else {
		data.WatchedCount = 1
		data.Sync.TargetRevision = cfg.TargetRevision
		data.Sync.Manual = s.sync.ManualStatus(cfg.TargetRevision)
	}
	result, err := store.LoadSyncResult(ctx, s.db, cfg.TargetRevision, integration.Version)
	if err != nil || result == nil {
		return err
	}
	if cfg.InvalidReason == "" {
		data.Sync.Status, data.Sync.Reason = result.Status, result.Reason
	}
	data.Sync.CheckedAt = &result.CheckedAt
	data.LastCheck = &result.CheckedAt
	if result.PublicIP != "" {
		data.PublicIP = &result.PublicIP
	}
	if result.Status == "unchanged" || result.Status == "updated" {
		synced, pending := 1, 0
		data.SyncedCount, data.PendingCount = &synced, &pending
	}
	return nil
}

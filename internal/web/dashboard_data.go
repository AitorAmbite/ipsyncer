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
	CollectionRevision int64             `json:"collection_revision"`
	Targets            []targetStatus    `json:"targets"`
	Cycle              *cycleStatus      `json:"cycle"`
	ErrorCount         int               `json:"error_count"`
	PublicIP           *string           `json:"public_ip"`
	LastCheck          *time.Time        `json:"last_check_at"`
	WatchedCount       int               `json:"watched_count"`
	WatchableCount     int               `json:"watchable_count"`
	SyncedCount        *int              `json:"synced_count"`
	PendingCount       *int              `json:"pending_count"`
	Records            []Record          `json:"records"`
	Target             *store.Target     `json:"target,omitempty"`
	Sync               *syncStatus       `json:"sync,omitempty"`
	Zones              []cloudflare.Zone `json:"zones,omitempty"`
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
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	collection, err := store.LoadTargets(ctx, tx)
	if err != nil {
		return err
	}
	integration, err := store.LoadCloudflare(ctx, tx)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	data.CollectionRevision = collection.Revision
	data.Targets = []targetStatus{}
	data.WatchedCount = len(collection.Targets)
	data.SyncedCount = new(int)
	data.PendingCount = new(int)
	var cycle cycleStatus
	var started, finished string
	var periodic int64
	err = tx.QueryRowContext(ctx, `SELECT cycle_id,last_periodic_cycle_id,kind,status,started_at,finished_at,target_count,completed_count,error_count FROM sync_collection WHERE id=1`).Scan(&cycle.ID, &periodic, &cycle.Kind, &cycle.Status, &started, &finished, &cycle.TargetCount, &cycle.CompletedCount, &cycle.ErrorCount)
	if err != nil {
		return err
	}
	cycle.StartedAt = started
	cycle.FinishedAt = finished
	if cycle.ID > 0 {
		data.Cycle = &cycle
	}
	if len(s.cfKey) == 32 {
		data.Zones = integration.Zones
	}
	for _, t := range collection.Targets {
		row := targetStatus{WatchedTarget: t, Status: "waiting", ZoneName: t.ZoneID, Manual: s.sync.ManualStatus(t.Revision)}
		for _, z := range integration.Zones {
			if z.ID == t.ZoneID {
				row.ZoneName = z.Name
			}
		}
		result, e := store.LoadTargetResult(ctx, tx, t.Revision)
		if e != nil {
			return e
		}
		if result != nil && result.Version == integration.Version {
			row.Status = result.Status
			row.Reason = result.Reason
			row.CheckedAt = &result.CheckedAt
			row.PublicIP = result.PublicIP
			row.ResultCycleID = result.CycleID
			if data.LastCheck == nil || result.CheckedAt.After(*data.LastCheck) {
				data.LastCheck = &result.CheckedAt
				data.PublicIP = nil
				if result.PublicIP != "" {
					v := result.PublicIP
					data.PublicIP = &v
				}
			}
		}
		if t.InvalidReason != "" {
			row.Status = "error"
			row.Reason = t.InvalidReason
		} else if len(s.cfKey) != 32 || integration.Version == 0 {
			row.Reason = "configuration_unavailable"
		}
		if periodic > 0 && result != nil && result.PeriodicCycleID == periodic && result.PeriodicVersion == integration.Version {
			if result.PeriodicStatus == "unchanged" || result.PeriodicStatus == "updated" {
				*data.SyncedCount++
			} else {
				data.ErrorCount++
			}
		} else {
			*data.PendingCount++
		}
		data.Targets = append(data.Targets, row)
	}
	return tx.Commit()
}

type targetStatus struct {
	store.WatchedTarget
	ZoneName      string     `json:"zone_name"`
	Status        string     `json:"status"`
	Reason        string     `json:"reason,omitempty"`
	CheckedAt     *time.Time `json:"checked_at"`
	PublicIP      string     `json:"public_ip"`
	ResultCycleID int64      `json:"result_cycle_id"`
	Manual        string     `json:"manual"`
}
type cycleStatus struct {
	ID             int64  `json:"id"`
	Kind           string `json:"kind"`
	Status         string `json:"status"`
	StartedAt      string `json:"started_at"`
	FinishedAt     string `json:"finished_at"`
	TargetCount    int    `json:"target_count"`
	CompletedCount int    `json:"completed_count"`
	ErrorCount     int    `json:"error_count"`
}

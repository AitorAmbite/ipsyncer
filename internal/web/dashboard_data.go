package web

import (
	"context"
	"time"
)

type Dashboard struct {
	PublicIP       *string    `json:"public_ip"`
	LastCheck      *time.Time `json:"last_check_at"`
	WatchedCount   int        `json:"watched_count"`
	WatchableCount int        `json:"watchable_count"`
	SyncedCount    *int       `json:"synced_count"`
	PendingCount   *int       `json:"pending_count"`
	Records        []Record   `json:"records"`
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

package syncer

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/AitorAmbite/ipsyncer/internal/cloudflare"
	"github.com/AitorAmbite/ipsyncer/internal/store"
)

func TestManualSyncQueuesOnceWithoutWaitingForInterval(t *testing.T) {
	requests := make(chan chan struct{}, 4)
	s := newService(t, transport(func(req *http.Request) (*http.Response, error) {
		if req.Method != http.MethodGet {
			t.Error("matching IP caused a write")
		}
		release := make(chan struct{})
		select {
		case requests <- release:
		case <-req.Context().Done():
			return nil, req.Context().Err()
		}
		select {
		case <-release:
			return recordResponse("8.8.8.8"), nil
		case <-req.Context().Done():
			return nil, req.Context().Err()
		}
	}), "8.8.8.8")
	timers := make(chan time.Duration, 4)
	s.after = func(duration time.Duration) (<-chan time.Time, func()) {
		timers <- duration
		return nil, func() {}
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	cfg, err := store.LoadSyncConfig(ctx, s.db)
	if err != nil {
		t.Fatal(err)
	}
	finished := make(chan struct{})
	go func() { defer close(finished); s.Run(ctx) }()
	first := receive(t, ctx, requests)
	for range 2 {
		if err := s.RequestSync(ctx, zoneID, recordID, cfg.TargetRevision); err != nil {
			t.Fatal(err)
		}
	}
	if state := s.ManualStatus(cfg.TargetRevision); state != "queued" {
		t.Fatalf("want queued, got %q", state)
	}
	select {
	case <-requests:
		t.Fatal("manual request overlapped active check")
	default:
	}
	close(first)
	receive(t, ctx, timers)
	second := receive(t, ctx, requests)
	if state := s.ManualStatus(cfg.TargetRevision); state != "running" {
		t.Fatalf("want running, got %q", state)
	}
	if err := s.RequestSync(ctx, zoneID, recordID, cfg.TargetRevision); err != nil {
		t.Fatal(err)
	}
	close(second)
	if wait := receive(t, ctx, timers); wait != 5*time.Minute {
		t.Fatalf("manual run changed frequency: %v", wait)
	}
	if state := s.ManualStatus(cfg.TargetRevision); state != "" || len(s.wake) != 0 {
		t.Fatalf("duplicate left another manual request: %q", state)
	}
	if err := s.RequestSync(ctx, zoneID, recordID, cfg.TargetRevision); err != nil {
		t.Fatal(err)
	}
	close(receive(t, ctx, requests))
	receive(t, ctx, timers)
	cancel()
	receive(t, t.Context(), finished)
}

func TestQueuedManualSyncDoesNotTransferToReplacementTarget(t *testing.T) {
	s := newService(t, nil, "8.8.8.8")
	ctx := t.Context()
	cfg, err := store.LoadSyncConfig(ctx, s.db)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.RequestSync(ctx, zoneID, recordID, cfg.TargetRevision); err != nil {
		t.Fatal(err)
	}
	c, _ := store.LoadTargets(ctx, s.db)
	if _, err := s.RemoveTarget(ctx, c.Targets[0].Target, c.Targets[0].Revision); err != nil {
		t.Fatal(err)
	}
	if err := s.RequestSync(ctx, zoneID, recordID, cfg.TargetRevision); err != store.ErrConflict {
		t.Fatalf("stale request: %v", err)
	}
	// The worker discards the queued generation before checking any replacement.
	s.manualMu.Lock()
	s.manual = nil
	s.manualMu.Unlock()

}

func TestManualSyncSurvivesCredentialMetadataRevalidation(t *testing.T) {
	manualReading, releaseRead := make(chan struct{}), make(chan struct{})
	var reads, writes int
	s := newService(t, transport(func(req *http.Request) (*http.Response, error) {
		if req.Method == http.MethodPatch {
			writes++
			return recordResponse("8.8.8.8"), nil
		}
		reads++
		if reads == 1 {
			return recordResponse("8.8.8.8"), nil
		}
		close(manualReading)
		select {
		case <-releaseRead:
			return recordResponse("8.8.4.4"), nil
		case <-req.Context().Done():
			return nil, req.Context().Err()
		}
	}), "8.8.8.8")
	timers := make(chan time.Duration, 2)
	s.after = func(duration time.Duration) (<-chan time.Time, func()) {
		timers <- duration
		return nil, func() {}
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	finished := make(chan struct{})
	go func() { defer close(finished); s.Run(ctx) }()
	receive(t, ctx, timers)
	cfg, err := store.LoadSyncConfig(ctx, s.db)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.RequestSync(ctx, zoneID, recordID, cfg.TargetRevision); err != nil {
		t.Fatal(err)
	}
	receive(t, ctx, manualReading)
	if err := s.UpdateCloudflareValidation(ctx, cloudflare.Result{Status: "saved_with_warning"}, 1); err != nil {
		t.Fatal(err)
	}
	close(releaseRead)
	receive(t, ctx, timers)
	cancel()
	receive(t, t.Context(), finished)
	if writes != 1 {
		t.Fatalf("manual cycle performed %d writes after revalidation", writes)
	}
	ctx = t.Context()
	result, err := store.LoadTargetResult(ctx, s.db, cfg.TargetRevision)
	if err != nil || result == nil || result.Status != "updated" {
		t.Fatalf("manual result after concurrent revalidation: %+v, %v", result, err)
	}
	if err := s.UpdateCloudflareValidation(ctx, cloudflare.Result{Status: "saved_with_warning"}, 2); err != nil {
		t.Fatal(err)
	}
	preserved, err := store.LoadTargetResult(ctx, s.db, cfg.TargetRevision)
	if err != nil || preserved == nil || preserved.SyncResult != result.SyncResult {
		t.Fatalf("revalidation discarded last result: %+v, %v", preserved, err)
	}
}

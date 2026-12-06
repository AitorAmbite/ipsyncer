package syncer

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/AitorAmbite/ipsyncer/internal/cloudflare"
	"github.com/AitorAmbite/ipsyncer/internal/store"
)

const zoneID = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
const recordID = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func response(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}
}

func recordResponse(ip string) *http.Response {
	return response(http.StatusOK, fmt.Sprintf(`{"success":true,"result":{"id":%q,"name":"home.example.test","type":"A","content":%q,"ttl":300,"proxied":true}}`, recordID, ip))
}

func newService(t *testing.T, callback transport, publicIP string) *Service {
	t.Helper()
	ctx := t.Context()
	db, err := store.Open(ctx, filepath.Join(t.TempDir(), "sync.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	key := bytes.Repeat([]byte{22}, 32)
	s := New(db, &cloudflare.Client{HTTP: &http.Client{Transport: callback}}, key)
	s.ipClient.Transport = transport(func(req *http.Request) (*http.Response, error) {
		if req.URL.String() != "https://api.ipify.org" || req.Header.Get("Authorization") != "" {
			return nil, fmt.Errorf("unexpected IPv4 request")
		}
		return response(http.StatusOK, publicIP), nil
	})
	cred := cloudflare.Credential{Kind: "user", Token: "test-credential"}
	zones := []cloudflare.Zone{{ID: zoneID, Name: "example.test"}}
	if err := s.SaveCloudflare(ctx, cred, zones, cloudflare.Result{Status: "saved_with_warning"}, 0); err != nil {
		t.Fatal(err)
	}
	if updated, err := store.SaveSyncTarget(ctx, db, &store.Target{ZoneID: zoneID, RecordID: recordID, Name: "home.example.test"}, 1, 0); err != nil || !updated {
		t.Fatalf("seed target: %t %v", updated, err)
	}
	c, err := store.LoadTargets(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err = store.AddTarget(ctx, db, store.Target{ZoneID: zoneID, RecordID: recordID, Name: "home.example.test"}, c.Revision, 1, 0); err != nil {
		t.Fatal(err)
	}
	<-s.wake
	return s
}

func TestSynchronizationDecisionAndResult(t *testing.T) {
	for _, tc := range []struct {
		name, ip, stored, wantStatus, wantReason string
		readStatus, patchStatus, patchCount      int
	}{
		{name: "unchanged", ip: "8.8.8.8", stored: "8.8.8.8", wantStatus: "unchanged"},
		{name: "updated", ip: "8.8.4.4", stored: "8.8.8.8", wantStatus: "updated", patchCount: 1},
		{name: "private address", ip: "10.0.0.1", wantStatus: "error", wantReason: "public_ip_unavailable"},
		{name: "documentation address", ip: "203.0.113.1", wantStatus: "error", wantReason: "public_ip_unavailable"},
		{name: "IPv6", ip: "2001:4860::1", wantStatus: "error", wantReason: "public_ip_unavailable"},
		{name: "missing", ip: "8.8.8.8", readStatus: 404, wantStatus: "error", wantReason: "record_unavailable"},
		{name: "transient read", ip: "8.8.8.8", readStatus: 503, wantStatus: "error", wantReason: "temporary"},
		{name: "unconfirmed write", ip: "8.8.4.4", stored: "8.8.8.8", patchStatus: 502, wantStatus: "error", wantReason: "write_unconfirmed", patchCount: 1},
		{name: "denied write", ip: "8.8.4.4", stored: "8.8.8.8", patchStatus: 403, wantStatus: "error", wantReason: "cloudflare_access_denied", patchCount: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var writes int
			client := transport(func(req *http.Request) (*http.Response, error) {
				if req.URL.Path != "/client/v4/zones/"+zoneID+"/dns_records/"+recordID {
					t.Fatalf("wrong destination: %s", req.URL.Path)
				}
				if req.Method == http.MethodPatch {
					writes++
					body, err := io.ReadAll(req.Body)
					if err != nil || string(body) != fmt.Sprintf(`{"content":%q}`, tc.ip) {
						t.Fatalf("PATCH body %s, error %v", body, err)
					}
					if tc.patchStatus != 0 {
						return response(tc.patchStatus, ""), nil
					}
					return recordResponse(tc.ip), nil
				}
				if tc.readStatus != 0 {
					return response(tc.readStatus, ""), nil
				}
				return recordResponse(tc.stored), nil
			})
			s := newService(t, client, tc.ip)
			ctx := t.Context()
			_, err := store.LoadSyncConfig(ctx, s.db)
			if err != nil {
				t.Fatal(err)
			}
			integration, err := store.LoadCloudflare(ctx, s.db)
			if err != nil {
				t.Fatal(err)
			}
			c, _ := store.LoadTargets(ctx, s.db)
			if err := s.checkTargets(ctx, c.Targets, integration, false); err != nil {
				t.Fatal(err)
			}
			_, err = store.LoadSyncConfig(ctx, s.db)
			if err != nil {
				t.Fatal(err)
			}
			result, err := store.LoadTargetResult(ctx, s.db, c.Targets[0].Revision)
			if err != nil || result == nil || result.Status != tc.wantStatus || result.Reason != tc.wantReason || writes != tc.patchCount {
				t.Fatalf("result %+v, writes %d, error %v", result, writes, err)
			}
			c, _ = store.LoadTargets(ctx, s.db)
			if blocked := c.Targets[0].InvalidReason != ""; blocked != (tc.readStatus == 404) {
				t.Fatalf("unexpected block reason %q", c.Targets[0].InvalidReason)
			}
		})
	}
}

func TestWorkerAppliesLatestIntervalWithoutOverlapping(t *testing.T) {
	requests := make(chan chan struct{}, 2)
	s := newService(t, transport(func(req *http.Request) (*http.Response, error) {
		finish := make(chan struct{})
		select {
		case requests <- finish:
		case <-req.Context().Done():
			return nil, req.Context().Err()
		}
		select {
		case <-finish:
			return recordResponse("8.8.8.8"), nil
		case <-req.Context().Done():
			return nil, req.Context().Err()
		}
	}), "8.8.8.8")
	timers := make(chan time.Duration, 8)
	s.after = func(duration time.Duration) (<-chan time.Time, func()) {
		timers <- duration
		return nil, func() {}
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	finished := make(chan struct{})
	go func() { defer close(finished); s.Run(ctx) }()
	first := receive(t, ctx, requests)
	for _, minutes := range []int64{8, 11, 5} {
		if err := s.SetInterval(ctx, minutes); err != nil {
			t.Fatal(err)
		}
	}
	select {
	case <-requests:
		t.Fatal("checks overlapped")
	default:
	}
	close(first)
	if wait := receive(t, ctx, timers); wait != 5*time.Minute {
		t.Fatalf("initial interval %v", wait)
	}
	close(receive(t, ctx, requests))
	if wait := receive(t, ctx, timers); wait != 5*time.Minute {
		t.Fatalf("last committed interval %v", wait)
	}
	if err := s.SetInterval(ctx, 5); err != nil {
		t.Fatal(err)
	}
	if len(s.wake) != 0 {
		t.Fatal("unchanged setting woke worker")
	}
	if err := s.SetInterval(ctx, 7); err != nil {
		t.Fatal(err)
	}
	close(receive(t, ctx, requests))
	if wait := receive(t, ctx, timers); wait != 7*time.Minute {
		t.Fatalf("new wait %v", wait)
	}
	if err := s.SetInterval(ctx, 9); err != nil {
		t.Fatal(err)
	}
	receive(t, ctx, requests) // Stop while the provider request is in flight.
	cancel()
	select {
	case <-finished:
	case <-time.After(time.Second):
		t.Fatal("worker did not cancel the provider request")
	}
}

func TestTargetClearedDuringReadPreventsWrite(t *testing.T) {
	started, release := make(chan struct{}), make(chan struct{})
	s := newService(t, transport(func(req *http.Request) (*http.Response, error) {
		if req.Method == http.MethodPatch {
			t.Error("issued PATCH after target removal")
			return response(http.StatusForbidden, ""), nil
		}
		close(started)
		select {
		case <-release:
			return recordResponse("8.8.8.8"), nil
		case <-req.Context().Done():
			return nil, req.Context().Err()
		}
	}), "8.8.4.4")
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	timers := make(chan time.Duration, 2)
	s.after = func(duration time.Duration) (<-chan time.Time, func()) {
		timers <- duration
		return nil, func() {}
	}
	finished := make(chan struct{})
	go func() { defer close(finished); s.Run(ctx) }()
	receive(t, ctx, started)
	c, _ := store.LoadTargets(ctx, s.db)
	if _, err := s.RemoveTarget(ctx, c.Targets[0].Target, c.Targets[0].Revision); err != nil {
		t.Fatalf("could not clear target: %v", err)
	}
	close(release)
	receive(t, ctx, timers)
	cancel()
	receive(t, t.Context(), finished)
	cfg, err := store.LoadTargets(t.Context(), s.db)
	if err != nil || len(cfg.Targets) != 0 {
		t.Fatalf("target not cleared: %+v, %v", cfg, err)
	}
}

func receive[T any](t *testing.T, ctx context.Context, ch <-chan T) T {
	t.Helper()
	select {
	case value := <-ch:
		return value
	case <-ctx.Done():
		t.Fatal(ctx.Err())
		return *new(T)
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for worker")
		return *new(T)
	}
}

func TestPendingSelectionCannotRestoreClearedTarget(t *testing.T) {
	started, release := make(chan struct{}), make(chan struct{})
	s := newService(t, transport(func(req *http.Request) (*http.Response, error) {
		close(started)
		select {
		case <-release:
			return recordResponse("8.8.8.8"), nil
		case <-req.Context().Done():
			return nil, req.Context().Err()
		}
	}), "8.8.8.8")
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	c, _ := store.LoadTargets(ctx, s.db)
	pending := make(chan error, 1)
	go func() { _, _, err := s.AddTarget(ctx, c.Targets[0].Target, c.Revision, 0); pending <- err }()
	receive(t, ctx, started)
	if _, err := s.RemoveTarget(ctx, c.Targets[0].Target, c.Targets[0].Revision); err != nil {
		t.Fatal(err)
	}
	close(release)
	if err := receive(t, ctx, pending); err != store.ErrConflict {
		t.Fatalf("stale selection was not rejected: %v", err)
	}
	remaining, err := store.LoadTargets(ctx, s.db)
	if err != nil || len(remaining.Targets) != 0 {
		t.Fatalf("selection restored: %+v %v", remaining, err)
	}
}

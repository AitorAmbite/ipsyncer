package web

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/AitorAmbite/ipsyncer/internal/store"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestDashboardEmptyAndUnavailable(t *testing.T) {
	f := newFixture(t, nil)
	cookie := f.loginCookie(t)
	w := f.send(http.MethodGet, "/api/dashboard", "", cookie)
	const empty = `{"collection_revision":0,"targets":[],"cycle":null,"error_count":0,"public_ip":null,"last_check_at":null,"watched_count":0,"watchable_count":0,"synced_count":0,"pending_count":0,"records":[]}`
	if w.Code != 200 || w.Body.String() != empty || !strings.HasPrefix(w.Header().Get("Content-Type"), "application/json") {
		t.Fatalf("empty dashboard: %d %s", w.Code, w.Body)
	}
	w = f.send(http.MethodGet, "/dashboard", "", cookie)
	if w.Code != 200 || !strings.HasPrefix(w.Header().Get("Content-Type"), "text/html") ||
		!strings.Contains(w.Body.String(), "Registros DNS") || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("dashboard page: %d %v", w.Code, w.Header())
	}
	f = newFixture(t, func(context.Context) (Dashboard, error) {
		return Dashboard{}, errors.New("internal database failure")
	})
	w = f.send(http.MethodGet, "/api/dashboard", "", f.loginCookie(t))
	if w.Code != 503 || strings.Contains(w.Body.String(), "internal database failure") ||
		!strings.Contains(w.Body.String(), `"code":"unavailable"`) {
		t.Fatalf("dashboard failure: %d %s", w.Code, w.Body)
	}
}

func TestDashboardLatestIPFailureClearsOlderPublicIP(t *testing.T) {
	f, cookie, key := cfFixture(t)
	seedCF(t, f, key)
	c, _ := store.LoadTargets(t.Context(), f.db)
	a, rev, err := store.AddTarget(t.Context(), f.db, store.Target{ZoneID: strings.Repeat("a", 32), RecordID: strings.Repeat("b", 32), Name: "a.test"}, c.Revision, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	b, _, err := store.AddTarget(t.Context(), f.db, store.Target{ZoneID: a.ZoneID, RecordID: strings.Repeat("c", 32), Name: "b.test"}, rev, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	for i, target := range []store.WatchedTarget{a, b} {
		r := store.SyncResult{CheckedAt: now.Add(time.Duration(i) * time.Second), PublicIP: "8.8.8.8", Status: "updated"}
		if i == 1 {
			r.PublicIP = ""
			r.Status = "error"
			r.Reason = "public_ip_unavailable"
		}
		if err = store.SaveTargetResult(t.Context(), f.db, target.Revision, 1, int64(i+1), false, r); err != nil {
			t.Fatal(err)
		}
	}
	w := f.send("GET", "/api/dashboard", "", cookie)
	var data Dashboard
	if err = json.Unmarshal(w.Body.Bytes(), &data); err != nil || w.Code != 200 || data.PublicIP != nil || data.LastCheck == nil || !data.LastCheck.Equal(now.Add(time.Second)) {
		t.Fatalf("stale public IP: %s %v", w.Body, err)
	}
}

func TestDashboardMixedCountersDoNotTreatManualAsGlobalSuccess(t *testing.T) {
	f, cookie, key := cfFixture(t)
	seedCF(t, f, key)
	c, _ := store.LoadTargets(t.Context(), f.db)
	var targets []store.WatchedTarget
	for _, id := range []string{"b", "c", "d"} {
		target, rev, err := store.AddTarget(t.Context(), f.db, store.Target{ZoneID: strings.Repeat("a", 32), RecordID: strings.Repeat(id, 32), Name: id + ".test"}, c.Revision, 1, 0)
		if err != nil {
			t.Fatal(err)
		}
		c.Revision = rev
		targets = append(targets, target)
	}
	cycle, err := store.StartCycle(t.Context(), f.db, "periodic", 3)
	if err != nil {
		t.Fatal(err)
	}
	for i, status := range []string{"updated", "error"} {
		if err = store.SaveTargetResult(t.Context(), f.db, targets[i].Revision, 1, cycle, true, store.SyncResult{CheckedAt: time.Now().UTC(), PublicIP: "8.8.8.8", Status: status}); err != nil {
			t.Fatal(err)
		}
	}
	manual, err := store.StartCycle(t.Context(), f.db, "manual", 1)
	if err != nil {
		t.Fatal(err)
	}
	if err = store.SaveTargetResult(t.Context(), f.db, targets[2].Revision, 1, manual, false, store.SyncResult{CheckedAt: time.Now().UTC(), PublicIP: "8.8.8.8", Status: "updated"}); err != nil {
		t.Fatal(err)
	}
	w := f.send("GET", "/api/dashboard", "", cookie)
	var data Dashboard
	if err = json.Unmarshal(w.Body.Bytes(), &data); err != nil || w.Code != 200 || data.WatchedCount != 3 || data.SyncedCount == nil || *data.SyncedCount != 1 || data.ErrorCount != 1 || data.PendingCount == nil || *data.PendingCount != 1 {
		t.Fatalf("mixed counters: %s %v", w.Body, err)
	}
}

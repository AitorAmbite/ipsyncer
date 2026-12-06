package syncer

import (
	"fmt"
	"github.com/AitorAmbite/ipsyncer/internal/store"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestMultiCycleUsesOneIPAndContinuesAfterRecordFailure(t *testing.T) {
	reads := map[string]int{}
	writes := map[string]int{}
	s := newService(t, transport(func(req *http.Request) (*http.Response, error) {
		id := req.URL.Path[strings.LastIndex(req.URL.Path, "/")+1:]
		reads[id]++
		if id == strings.Repeat("c", 32) {
			return response(403, ""), nil
		}
		content := "8.8.8.8"
		if id == strings.Repeat("d", 32) {
			content = "8.8.4.4"
		}
		if req.Method == "PATCH" {
			writes[id]++
			content = "8.8.8.8"
		}
		return response(200, fmt.Sprintf(`{"success":true,"result":{"id":%q,"name":"home.example.test","type":"A","content":%q,"ttl":300,"proxied":true}}`, id, content)), nil
	}), "8.8.8.8")
	ctx := t.Context()
	for _, id := range []string{strings.Repeat("c", 32), strings.Repeat("d", 32)} {
		c, _ := store.LoadTargets(ctx, s.db)
		if _, _, err := store.AddTarget(ctx, s.db, store.Target{ZoneID: zoneID, RecordID: id, Name: "home.example.test"}, c.Revision, 1, 0); err != nil {
			t.Fatal(err)
		}
	}
	ipCalls := 0
	s.ipClient.Transport = transport(func(*http.Request) (*http.Response, error) { ipCalls++; return response(200, "8.8.8.8"), nil })
	c, _ := store.LoadTargets(ctx, s.db)
	cf, _ := store.LoadCloudflare(ctx, s.db)
	if err := s.checkTargets(ctx, c.Targets, cf, false); err != nil {
		t.Fatal(err)
	}
	if ipCalls != 1 || writes[recordID] != 0 || writes[strings.Repeat("d", 32)] != 1 {
		t.Fatalf("IP=%d writes=%v", ipCalls, writes)
	}
	for i, want := range []string{"unchanged", "error", "updated"} {
		r, err := store.LoadTargetResult(ctx, s.db, c.Targets[i].Revision)
		if err != nil || r == nil || r.Status != want || r.PeriodicCycleID != 1 {
			t.Fatalf("result %d: %+v %v", i, r, err)
		}
	}
	if reads[strings.Repeat("d", 32)] != 2 {
		t.Fatalf("last record not checked and written: %v", reads)
	}
	// A manual check changes only the selected destination and keeps periodic classification.
	if err := s.checkTargets(ctx, c.Targets[:1], cf, true); err != nil {
		t.Fatal(err)
	}
	r, _ := store.LoadTargetResult(ctx, s.db, c.Targets[0].Revision)
	if r.CycleID != 2 || r.PeriodicCycleID != 1 {
		t.Fatalf("manual changed periodic reference: %+v", r)
	}
}

func TestMultiManualQueueRejectsOtherDestination(t *testing.T) {
	s := newService(t, nil, "8.8.8.8")
	ctx := t.Context()
	c, _ := store.LoadTargets(ctx, s.db)
	other, _, err := store.AddTarget(ctx, s.db, store.Target{ZoneID: zoneID, RecordID: strings.Repeat("c", 32), Name: "other.test"}, c.Revision, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.RequestSync(ctx, zoneID, recordID, c.Targets[0].Revision); err != nil {
		t.Fatal(err)
	}
	if err = s.RequestSync(ctx, zoneID, other.RecordID, other.Revision); err != ErrManualBusy {
		t.Fatalf("queue overwritten: %v", err)
	}
	if s.ManualStatus(c.Targets[0].Revision) != "queued" {
		t.Fatal("first request lost")
	}
}

func TestMultiInvalidIPProducesNoDNSRequests(t *testing.T) {
	s := newService(t, transport(func(*http.Request) (*http.Response, error) {
		t.Error("DNS called with invalid IP")
		return response(500, ""), nil
	}), "invalid")
	c, _ := store.LoadTargets(t.Context(), s.db)
	cf, _ := store.LoadCloudflare(t.Context(), s.db)
	if err := s.checkTargets(t.Context(), c.Targets, cf, false); err != nil {
		t.Fatal(err)
	}
	r, err := store.LoadTargetResult(t.Context(), s.db, c.Targets[0].Revision)
	if err != nil || r == nil || r.Reason != "public_ip_unavailable" || r.Status != "error" || time.Since(r.CheckedAt) > time.Second {
		t.Fatalf("invalid IP result: %+v %v", r, err)
	}
}

func TestMultiCyclePersistenceFailureMarksInterrupted(t *testing.T) {
	s := newService(t, transport(func(*http.Request) (*http.Response, error) { return recordResponse("8.8.8.8"), nil }), "8.8.8.8")
	ctx := t.Context()
	c, _ := store.LoadTargets(ctx, s.db)
	cf, _ := store.LoadCloudflare(ctx, s.db)
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER reject_result BEFORE INSERT ON sync_target_results BEGIN SELECT RAISE(ABORT,'test persistence failure'); END`); err != nil {
		t.Fatal(err)
	}
	if err := s.checkTargets(ctx, c.Targets, cf, false); err == nil {
		t.Fatal("persistence failure reported as success")
	}
	var status string
	if err := s.db.QueryRowContext(ctx, "SELECT status FROM sync_collection WHERE id=1").Scan(&status); err != nil || status != "interrupted" {
		t.Fatalf("cycle left active: %q %v", status, err)
	}
}

func TestMultiMatchingReadAfterRemovalCompletesProgress(t *testing.T) {
	var s *Service
	s = newService(t, transport(func(*http.Request) (*http.Response, error) {
		c, err := store.LoadTargets(t.Context(), s.db)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = s.RemoveTarget(t.Context(), c.Targets[0].Target, c.Targets[0].Revision); err != nil {
			t.Fatal(err)
		}
		return recordResponse("8.8.8.8"), nil
	}), "8.8.8.8")
	c, _ := store.LoadTargets(t.Context(), s.db)
	cf, _ := store.LoadCloudflare(t.Context(), s.db)
	if err := s.checkTargets(t.Context(), c.Targets, cf, false); err != nil {
		t.Fatal(err)
	}
	var total, completed int
	var status string
	if err := s.db.QueryRow("SELECT target_count,completed_count,status FROM sync_collection").Scan(&total, &completed, &status); err != nil || total != 0 || completed != 0 || status != "completed" {
		t.Fatalf("progress: %d/%d %s %v", completed, total, status, err)
	}
}

func TestMultiPerRecordDeadlineDoesNotStarveFollowingDestination(t *testing.T) {
	s := newService(t, transport(func(req *http.Request) (*http.Response, error) {
		if strings.HasSuffix(req.URL.Path, recordID) {
			<-req.Context().Done()
			return nil, req.Context().Err()
		}
		deadline, ok := req.Context().Deadline()
		if !ok || time.Until(deadline) < 24*time.Second {
			t.Error("following record inherited expired cycle deadline")
		}
		return response(200, fmt.Sprintf(`{"success":true,"result":{"id":%q,"name":"next.test","type":"A","content":"8.8.8.8","ttl":300,"proxied":false}}`, strings.Repeat("d", 32))), nil
	}), "8.8.8.8")
	c, _ := store.LoadTargets(t.Context(), s.db)
	next, _, err := store.AddTarget(t.Context(), s.db, store.Target{ZoneID: zoneID, RecordID: strings.Repeat("d", 32), Name: "next.test"}, c.Revision, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	c, _ = store.LoadTargets(t.Context(), s.db)
	cf, _ := store.LoadCloudflare(t.Context(), s.db)
	if err = s.checkTargets(t.Context(), c.Targets, cf, false); err != nil {
		t.Fatal(err)
	}
	r, err := store.LoadTargetResult(t.Context(), s.db, next.Revision)
	if err != nil || r == nil || r.Status != "unchanged" {
		t.Fatalf("following destination starved: %+v %v", r, err)
	}
}

func TestMultiRateLimitDoesNotRepeatProviderRequests(t *testing.T) {
	calls := 0
	s := newService(t, transport(func(*http.Request) (*http.Response, error) {
		calls++
		r := response(429, "")
		r.Header.Set("Retry-After", "30")
		return r, nil
	}), "8.8.8.8")
	c, _ := store.LoadTargets(t.Context(), s.db)
	if _, _, err := store.AddTarget(t.Context(), s.db, store.Target{ZoneID: zoneID, RecordID: strings.Repeat("d", 32), Name: "next.test"}, c.Revision, 1, 0); err != nil {
		t.Fatal(err)
	}
	c, _ = store.LoadTargets(t.Context(), s.db)
	cf, _ := store.LoadCloudflare(t.Context(), s.db)
	if err := s.checkTargets(t.Context(), c.Targets, cf, false); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatalf("ignored rate limit: %d requests", calls)
	}
	for _, target := range c.Targets {
		r, err := store.LoadTargetResult(t.Context(), s.db, target.Revision)
		if err != nil || r == nil || r.Status != "error" || r.Reason != "rate_limited" {
			t.Fatalf("rate limit not reported: %+v %v", r, err)
		}
	}
}

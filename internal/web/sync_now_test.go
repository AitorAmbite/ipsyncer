package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/AitorAmbite/ipsyncer/internal/store"
)

func TestSyncNowRequiresSessionOriginAndCurrentTarget(t *testing.T) {
	f, cookie, key := cfFixture(t)
	const path = "/api/dashboard/sync"
	const zone = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	const recordID = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	const body = `{"zone_id":"` + zone + `","record_id":"` + recordID + `","target_revision":1}`

	if w := f.send("POST", path, body, nil); w.Code != 401 {
		t.Fatalf("missing session: %d", w.Code)
	}
	req := httptest.NewRequest(http.MethodPost, testOrigin+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "https://other.example")
	req.AddCookie(cookie)
	if w := serve(f.router, req); w.Code != 403 {
		t.Fatalf("invalid origin: %d", w.Code)
	}
	assertCFError(t, f, cookie, path, `{}`, 400, "invalid_request")
	assertCFError(t, f, cookie, path, body, 409, "target_required")
	seedCF(t, f, key)
	target := &store.Target{ZoneID: zone, RecordID: recordID, Name: "home.example.test"}
	if ok, err := store.SaveSyncTarget(t.Context(), f.db, target, 1, 0); err != nil || !ok {
		t.Fatalf("save target: %t %v", ok, err)
	}
	assertCFError(t, f, cookie, path, strings.Replace(body, recordID, strings.Repeat("c", 32), 1), 409, "conflict")
	// The same IDs can refer to a target with a newer confirmed name.
	target.Name = "renamed.example.test"
	if ok, err := store.SaveSyncTarget(t.Context(), f.db, target, 1, 1); err != nil || !ok {
		t.Fatalf("reselect target: %t %v", ok, err)
	}
	assertCFError(t, f, cookie, path, body, 409, "conflict")
	if w := f.send("GET", "/api/dashboard", "", cookie); strings.Contains(w.Body.String(), `"manual":`) {
		t.Fatalf("stale revision enqueued a sync: %s", w.Body)
	}
	current := strings.Replace(body, `"target_revision":1`, `"target_revision":2`, 1)
	for range 2 {
		w := f.send("POST", path, current, cookie)
		if w.Code != 202 || w.Body.String() != `{"accepted":true}` {
			t.Fatalf("manual sync: %d %s", w.Code, w.Body)
		}
	}
	w := f.send("GET", "/api/dashboard", "", cookie)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"manual":"queued"`) {
		t.Fatalf("dashboard not queued: %d %s", w.Code, w.Body)
	}
}

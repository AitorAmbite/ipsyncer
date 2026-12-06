package web

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/AitorAmbite/ipsyncer/internal/cloudflare"
	"github.com/AitorAmbite/ipsyncer/internal/config"
	"github.com/AitorAmbite/ipsyncer/internal/store"
)

func TestDNSCatalogAndTargetUseZoneAndRecordIdentity(t *testing.T) {
	f, cookie, key := cfFixture(t)
	const zone = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	const other = "cccccccccccccccccccccccccccccccc"
	const recordID = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	const fullRecord = `{"id":"` + recordID + `","type":"A","name":"home.example.test","content":"8.8.8.8","ttl":300,"proxied":true}`
	result := cloudflare.Result{Status: "saved_with_warning"}
	cred := cloudflare.Credential{Kind: "user", Token: "test-credential"}
	zones := []cloudflare.Zone{{ID: zone, Name: "First"}, {ID: other, Name: "Second"}}
	if err := store.SaveCloudflare(t.Context(), f.db, key, cred, zones, result, 0); err != nil {
		t.Fatal(err)
	}
	upstreamStatus := 200
	detailName := "home.example.test"
	client := cloudflare.New()
	client.HTTP.Transport = cfTransport(func(req *http.Request) (*http.Response, error) {
		if req.Method != "GET" || req.URL.Host != "api.cloudflare.com" {
			t.Fatalf("unexpected provider request: %s %s", req.Method, req.URL.Host)
		}
		body := `{"success":true,"result":` + strings.Replace(fullRecord, "home.example.test", detailName, 1) + `}`
		if strings.HasSuffix(req.URL.Path, "/dns_records") {
			query := req.URL.Query()
			if query.Get("name.contains") != "home" || query.Get("page") != "2" || query.Get("type") != "A" || query.Get("per_page") != "50" {
				t.Fatalf("unexpected list query: %v", query)
			}
			body = `{"success":true,"result":[` + fullRecord + `],"result_info":{"total_pages":2}}`
		}
		return &http.Response{StatusCode: upstreamStatus, Header: http.Header{"Retry-After": {"30"}}, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	f.router = newRouter(config.Config{Origin: testOrigin, JWTSecret: testSecret, Secure: true, CloudflareKey: key}, f.db, func() time.Time { return *f.now }, emptyDashboard, client)
	catalog := "/api/dashboard/records"
	w := f.send("GET", catalog+"?zone_id="+zone+"&page=2&q=home", "", cookie)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"total_pages":2`) || !strings.Contains(w.Body.String(), `"zone_id":"`+zone+`"`) {
		t.Fatalf("catalog: %d %s", w.Code, w.Body)
	}
	if w := f.send("GET", catalog+"?zone_id="+zone+"&page=0", "", cookie); w.Code != 400 {
		t.Fatalf("invalid page: %d", w.Code)
	}
	if w := f.send("GET", catalog+"?zone_id="+strings.Repeat("d", 32), "", cookie); w.Code != 409 {
		t.Fatalf("unselected zone: %d", w.Code)
	}

	endpoint := "/api/dashboard/targets/add"
	if w := f.send("POST", endpoint, `{"target":null}`, nil); w.Code != 401 {
		t.Fatalf("unauthorized target removal: %d", w.Code)
	}
	for _, body := range []string{`{}`, `{"target":{"record_id":"bad"}}`, fmt.Sprintf(`{"target":{"zone_id":%q,"record_id":%q,"name":"forged"}}`, zone, recordID)} {
		assertCFError(t, f, cookie, endpoint, body, 400, "invalid_request")
	}
	selectTarget := func(zone string) string {
		c, _ := store.LoadTargets(t.Context(), f.db)
		return fmt.Sprintf(`{"zone_id":%q,"record_id":%q,"expected_name":"home.example.test","collection_revision":%d}`, zone, recordID, c.Revision)
	}
	for _, selected := range []string{zone, other} {
		w := f.send("POST", endpoint, selectTarget(selected), cookie)
		if w.Code != 200 || !strings.Contains(w.Body.String(), `"name":"home.example.test"`) || !strings.Contains(w.Body.String(), selected) {
			t.Fatalf("select target: %d %s", w.Code, w.Body)
		}
	}
	detailName = "renamed.example.test"
	assertCFError(t, f, cookie, endpoint, selectTarget(zone), 409, "conflict")
	stillSelected, err := store.LoadTargets(t.Context(), f.db)
	if err != nil || len(stillSelected.Targets) != 2 {
		t.Fatalf("changed collection: %+v %v", stillSelected, err)
	}

	detailName = "home.example.test"
	upstreamStatus = 404
	assertCFError(t, f, cookie, endpoint, selectTarget(zone), 409, "target_unavailable")
	upstreamStatus = 401
	assertCFError(t, f, cookie, endpoint, selectTarget(zone), 403, "cloudflare_access_denied")
	upstreamStatus = 503
	assertCFError(t, f, cookie, endpoint, selectTarget(zone), 503, "unavailable")
	upstreamStatus = 429
	w = f.send("GET", catalog+"?zone_id="+zone+"&page=2&q=home", "", cookie)
	if w.Code != 429 || w.Header().Get("Retry-After") == "" {
		t.Fatalf("rate limit: %d %s", w.Code, w.Body)
	}

	cfg, err := store.LoadTargets(t.Context(), f.db)
	if err != nil || len(cfg.Targets) != 2 {
		t.Fatalf("failed selection changed collection: %+v %v", cfg, err)
	}
	cycle, err := store.StartCycle(t.Context(), f.db, "periodic", 2)
	if err != nil {
		t.Fatal(err)
	}

	checked := time.Now().UTC().Truncate(time.Second)
	if err := store.SaveTargetResult(t.Context(), f.db, cfg.Targets[1].Revision, 1, cycle, true, store.SyncResult{CheckedAt: checked, PublicIP: "8.8.4.4", Status: "updated"}); err != nil {
		t.Fatal(err)
	}
	w = f.send("GET", "/api/dashboard", "", cookie)
	var summary Dashboard
	if err := json.Unmarshal(w.Body.Bytes(), &summary); err != nil || w.Code != 200 || len(summary.Targets) != 2 ||
		summary.Targets[1].ZoneID != other || summary.Targets[1].Status != "updated" || !summary.LastCheck.Equal(checked) ||
		summary.SyncedCount == nil || *summary.SyncedCount != 1 || strings.Contains(w.Body.String(), cred.Token) {
		t.Fatalf("summary: %d %s, error %v", w.Code, w.Body, err)
	}
	if err := store.SaveCloudflare(t.Context(), f.db, key, cred, zones[:1], result, 1); err != nil {
		t.Fatal(err)
	}
	w = f.send("GET", "/api/dashboard", "", cookie)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"reason":"zone_out_of_scope"`) ||
		strings.Contains(w.Body.String(), `"status":"updated"`) {
		t.Fatalf("excluded target still shown as updated: %d %s", w.Code, w.Body)
	}
	// Removing a target does not need Cloudflare, even if the integration key is missing.
	f.router = newRouter(config.Config{Origin: testOrigin, JWTSecret: testSecret, Secure: true}, f.db, func() time.Time { return *f.now }, emptyDashboard)
	remove := fmt.Sprintf(`{"zone_id":%q,"record_id":%q,"target_revision":%d}`, other, recordID, cfg.Targets[1].Revision)
	if w := f.send("POST", "/api/dashboard/targets/remove", remove, cookie); w.Code != 200 {
		t.Fatalf("remove: %d %s", w.Code, w.Body)
	}
	if w := f.send("POST", "/api/dashboard/target", `{"target":null}`, cookie); w.Code != 410 {
		t.Fatalf("legacy: %d %s", w.Code, w.Body)
	}
	remaining, err := store.LoadTargets(t.Context(), f.db)
	if err != nil || len(remaining.Targets) != 1 {
		t.Fatalf("other target lost: %+v %v", remaining, err)
	}
}

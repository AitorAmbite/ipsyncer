package web

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/AitorAmbite/ipsyncer/internal/store"
)

func TestSettingsValidatesAndPersistsInterval(t *testing.T) {
	f := newFixture(t, nil)
	cookie := f.loginCookie(t)
	page := f.send("GET", "/settings", "", cookie)
	if page.Code != 200 || !strings.Contains(page.Body.String(), "Guardar intervalo") {
		t.Fatalf("settings HTML: %d", page.Code)
	}
	endpoint := "/api/settings"
	if r := f.send("GET", endpoint, "", cookie); r.Body.String() != `{"interval_minutes":5}` {
		t.Fatalf("initial interval: %s", r.Body)
	}
	if r := f.send("POST", endpoint, `{"interval_minutes":11}`, nil); r.Code != 401 {
		t.Fatalf("unauthorized mutation: %d", r.Code)
	}
	req := httptest.NewRequest(http.MethodPost, testOrigin+endpoint, strings.NewReader(`{"interval_minutes":11}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "https://other.example")
	req.AddCookie(cookie)
	if r := serve(f.router, req); r.Code != 403 {
		t.Fatalf("cross-origin mutation: %d", r.Code)
	}
	for _, body := range []string{`{}`, `{"interval_minutes":0}`, `{"interval_minutes":1.5}`, fmt.Sprintf(`{"interval_minutes":%d}`, store.MaxIntervalMinutes+1)} {
		assertCFError(t, f, cookie, endpoint, body, 400, "invalid_request")
	}
	if r := f.send("POST", endpoint, `{"interval_minutes":12}`, cookie); r.Code != 200 || r.Body.String() != `{"interval_minutes":12}` {
		t.Fatalf("saved interval: %d %s", r.Code, r.Body)
	}
	if r := f.send("GET", endpoint, "", cookie); r.Body.String() != `{"interval_minutes":12}` {
		t.Fatalf("persisted interval: %s", r.Body)
	}
	cfg, err := store.LoadSyncConfig(t.Context(), f.db)
	if err != nil || cfg.ScheduleRevision != 1 {
		t.Fatalf("rejected mutations changed revision: %+v, %v", cfg, err)
	}
}

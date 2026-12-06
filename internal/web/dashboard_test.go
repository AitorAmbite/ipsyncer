package web

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
)

func TestDashboardEmptyAndUnavailable(t *testing.T) {
	f := newFixture(t, nil)
	cookie := f.loginCookie(t)
	w := f.send(http.MethodGet, "/api/dashboard", "", cookie)
	const empty = `{"public_ip":null,"last_check_at":null,"watched_count":0,"watchable_count":0,"synced_count":null,"pending_count":null,"records":[]}`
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

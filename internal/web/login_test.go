package web

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/AitorAmbite/ipsyncer/internal/config"
	"github.com/AitorAmbite/ipsyncer/internal/store"
)

const (
	testOrigin = "https://panel.example"
	testSecret = "test-key-not-a-production-secret"
	validLogin = `{"username":"admin","password":"test-passphrase"}`
)

type fixture struct {
	router http.Handler
	db     *sql.DB
	now    *time.Time
}

func newFixture(t *testing.T, provider func(context.Context) (Dashboard, error)) fixture {
	t.Helper()
	ctx := context.Background()
	db, err := store.Open(ctx, filepath.Join(t.TempDir(), "ipsyncer.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := store.EnsureAdmin(ctx, db, "test-passphrase"); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	if provider == nil {
		provider = emptyDashboard
	}
	cfg := config.Config{Origin: testOrigin, JWTSecret: testSecret, Secure: true}
	return fixture{router: newRouter(cfg, db, func() time.Time { return now }, provider), db: db, now: &now}
}

func (f fixture) send(method, path, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, testOrigin+path, strings.NewReader(body))
	if method == http.MethodPost {
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", testOrigin)
	}
	if cookie != nil {
		r.AddCookie(cookie)
	}
	return serve(f.router, r)
}

func serve(h http.Handler, r *http.Request) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func (f fixture) loginCookie(t *testing.T) *http.Cookie {
	t.Helper()
	r := f.send(http.MethodPost, "/api/login", validLogin, nil)
	cookies := r.Result().Cookies()
	if r.Code != 200 || len(cookies) != 1 || r.Body.String() != `{"redirect":"/dashboard"}` ||
		r.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("login status %d and %d cookies", r.Code, len(cookies))
	}
	return cookies[0]
}

func TestLoginValidationAndRateLimit(t *testing.T) {
	f := newFixture(t, nil)
	for _, raw := range []string{
		`{}`, `null`, `{`, validLogin + `{}`, strings.Repeat(" ", 4096) + validLogin,
		`{"username":"admin","password":"a","extra":true}`,
	} {
		w := f.send(http.MethodPost, "/api/login", raw, nil)
		if w.Code != 400 || w.Header().Get("Set-Cookie") != "" {
			t.Fatalf("invalid input returned %d and should not set a cookie", w.Code)
		}
	}
	var invalidBody string
	for i, username := range []string{"unknown", "admin", "admin", "admin", "admin"} {
		r := httptest.NewRequest(http.MethodPost, testOrigin+"/api/login", strings.NewReader(
			`{"username":"`+username+`","password":"wrong"}`))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Referer", testOrigin+"/login")
		r.Header.Set("X-Forwarded-For", fmt.Sprintf("192.0.2.%d", i+1))
		w := serve(f.router, r)
		if i == 0 {
			invalidBody = w.Body.String()
		}
		if w.Code != 401 || w.Body.String() != invalidBody || w.Header().Get("Set-Cookie") != "" {
			t.Fatalf("credentials response: status=%d body=%s", w.Code, w.Body)
		}
	}
	w := f.send(http.MethodPost, "/api/login", validLogin, nil)
	if w.Code != 429 || w.Header().Get("Retry-After") != "900" {
		t.Fatalf("expected 429/900, got %d/%s", w.Code, w.Header().Get("Retry-After"))
	}
	*f.now = f.now.Add(15 * time.Minute)
	if cookie := f.loginCookie(t); !cookie.Secure || !cookie.HttpOnly || cookie.SameSite != http.SameSiteStrictMode {
		t.Fatal("login cookie lacks security attributes")
	}
	f.db.Close()
	if w := f.send(http.MethodPost, "/api/login", validLogin, nil); w.Code != 503 {
		t.Fatalf("closed database produced %d", w.Code)
	}
}

func TestPostRequiresTrustedOriginAndJSON(t *testing.T) {
	f := newFixture(t, nil)
	for _, path := range []string{"/api/login", "/api/logout"} {
		for _, tc := range []struct {
			origin, referer, media string
			want                   int
		}{
			{"", "", "application/json", 403},
			{"https://outside.example", testOrigin, "application/json", 403},
			{"null", testOrigin, "application/json", 403},
			{"", "https://panel.example.outside.example/", "application/json", 403},
			{testOrigin, "", "text/plain", 400},
		} {
			r := httptest.NewRequest(http.MethodPost, testOrigin+path, strings.NewReader("{}"))
			r.Header.Set("Origin", tc.origin)
			r.Header.Set("Referer", tc.referer)
			r.Header.Set("Content-Type", tc.media)
			w := serve(f.router, r)
			if w.Code != tc.want || w.Header().Get("Set-Cookie") != "" {
				t.Fatalf("%s: expected %d and no cookie, got %d", path, tc.want, w.Code)
			}
		}
	}
}

func TestTrustedProxyKeepsIndependentLoginLimits(t *testing.T) {
	f := newFixture(t, nil)
	cfg := config.Config{Origin: testOrigin, JWTSecret: testSecret, Secure: true, TrustedProxyIP: "10.0.0.2"}
	router := newRouter(cfg, f.db, func() time.Time { return *f.now }, emptyDashboard)
	fromProxy := func(clientIP, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, testOrigin+"/api/login", strings.NewReader(body))
		r.RemoteAddr = "10.0.0.2:48903"
		r.Header.Set("X-Forwarded-For", clientIP)
		r.Header.Set("Origin", testOrigin)
		r.Header.Set("Content-Type", "application/json")
		return serve(router, r)
	}
	for range 5 {
		w := fromProxy("192.0.2.1", `{"username":"admin","password":"incorrecta"}`)
		if w.Code != 401 {
			t.Fatalf("unexpected status for incorrect credentials: %d", w.Code)
		}
	}
	if w := fromProxy("192.0.2.1", validLogin); w.Code != 429 {
		t.Fatalf("client limit was not enforced: %d", w.Code)
	}
	if w := fromProxy("192.0.2.2", validLogin); w.Code != 200 {
		t.Fatalf("unrelated client was blocked: %d", w.Code)
	}
}

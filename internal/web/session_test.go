package web

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestProtectedRoutesAndLogout(t *testing.T) {
	f := newFixture(t, nil)
	expectRedirect := func(path, target string, cookie *http.Cookie) {
		t.Helper()
		w := f.send(http.MethodGet, path, "", cookie)
		if w.Code != 303 || w.Header().Get("Location") != target {
			t.Fatalf("%s: expected redirect to %s, got %d/%s", path, target, w.Code, w.Header().Get("Location"))
		}
	}
	expectRedirect("/", "/login", nil)
	login := f.send(http.MethodGet, "/login?reason=session", "", nil)
	if login.Code != 200 || !strings.Contains(login.Body.String(), "Inicia sesión para continuar.") ||
		!strings.Contains(login.Body.String(), "Mostrar") {
		t.Fatalf("unexpected login page: %d", login.Code)
	}
	cookie := f.loginCookie(t)
	expectRedirect("/", "/dashboard", cookie)
	expectRedirect("/login", "/dashboard", cookie)
	invalid := *cookie
	invalid.Value = "invalid"
	reject := func(c *http.Cookie) {
		t.Helper()
		expectRedirect("/dashboard", "/login?reason=session", c)
		w := f.send(http.MethodGet, "/api/dashboard", "", c)
		if w.Code != 401 || !strings.HasPrefix(w.Header().Get("Content-Type"), "application/json") ||
			strings.Contains(w.Body.String(), "records") {
			t.Fatalf("private API: %d %s", w.Code, w.Body)
		}
	}
	reject(nil)
	reject(&invalid)
	*f.now = f.now.Add(time.Hour)
	reject(cookie)
	for _, c := range []*http.Cookie{nil, f.loginCookie(t)} {
		w := f.send(http.MethodPost, "/api/logout", "{}", c)
		cookies := w.Result().Cookies()
		if w.Code != 204 || len(cookies) != 1 || cookies[0].Name != cookie.Name ||
			cookies[0].Value != "" || cookies[0].MaxAge >= 0 || cookies[0].Path != cookie.Path {
			t.Fatalf("logout did not remove the cookie: %d", w.Code)
		}
	}
	for _, body := range []string{"null", `{"extra":true}`} {
		if w := f.send(http.MethodPost, "/api/logout", body, cookie); w.Code != 400 {
			t.Fatalf("logout accepted invalid body with %d", w.Code)
		}
	}
}

func TestSessionRequiresExistingAccount(t *testing.T) {
	f := newFixture(t, nil)
	cookie := f.loginCookie(t)
	if _, err := f.db.Exec("DELETE FROM users"); err != nil {
		t.Fatal(err)
	}
	if w := f.send(http.MethodGet, "/api/dashboard", "", cookie); w.Code != 401 {
		t.Fatalf("deleted account kept access: %d", w.Code)
	}
	f.db.Close()
	for _, path := range []string{"/dashboard", "/api/dashboard"} {
		if w := f.send(http.MethodGet, path, "", cookie); w.Code != 503 {
			t.Fatalf("closed database returned %d for %s", w.Code, path)
		}
	}
}

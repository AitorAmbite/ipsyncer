package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/AitorAmbite/ipsyncer/internal/config"
)

func TestLANLoginRequiresLocalPeerAndMatchingOrigin(t *testing.T) {
	f := newFixture(t, nil)
	f.router = newRouter(config.Config{LANPort: "8080", JWTSecret: testSecret},
		f.db, func() time.Time { return *f.now }, emptyDashboard)

	for _, tc := range []struct {
		name, host, peer, origin string
		status                   int
	}{
		{"private client", "192.168.1.50:8080", "192.168.1.11:34221", "http://192.168.1.50:8080", http.StatusOK},
		{"another private server address", "10.0.0.50:8080", "10.0.0.11:34221", "http://10.0.0.50:8080", http.StatusOK},
		{"loopback", "127.0.0.1:8080", "[::ffff:127.0.0.1]:34221", "http://127.0.0.1:8080", http.StatusOK},
		{"different origin", "192.168.1.50:8080", "192.168.1.11:34221", "http://192.168.1.51:8080", http.StatusForbidden},
		{"missing origin", "192.168.1.50:8080", "192.168.1.11:34221", "", http.StatusForbidden},
		{"different port", "192.168.1.50:9090", "192.168.1.11:34221", "http://192.168.1.50:9090", http.StatusForbidden},
		{"public peer", "192.168.1.50:8080", "8.8.8.8:34221", "http://192.168.1.50:8080", http.StatusForbidden},
		{"DNS name", "panel.example:8080", "192.168.1.11:34221", "http://panel.example:8080", http.StatusForbidden},
		{"public host", "8.8.8.8:8080", "192.168.1.11:34221", "http://8.8.8.8:8080", http.StatusForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "http://"+tc.host+"/api/login", strings.NewReader(validLogin))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Origin", tc.origin)
			req.Header.Set("X-Forwarded-For", "192.168.1.11")
			req.RemoteAddr = tc.peer
			w := serve(f.router, req)
			if w.Code != tc.status {
				t.Fatalf("got %d, want %d", w.Code, tc.status)
			}
			if tc.status == http.StatusOK {
				cookies := w.Result().Cookies()
				if len(cookies) != 1 || cookies[0].Secure || !cookies[0].HttpOnly || cookies[0].SameSite != http.SameSiteStrictMode {
					t.Fatal("incorrect LAN session cookie")
				}
			}
		})
	}
}

func TestLANDefaultPortAllowsBrowserHostWithoutPort(t *testing.T) {
	f := newFixture(t, nil)
	f.router = newRouter(config.Config{LANPort: "80", JWTSecret: testSecret},
		f.db, func() time.Time { return *f.now }, emptyDashboard)

	req := httptest.NewRequest(http.MethodPost, "http://192.168.1.50/api/login", strings.NewReader(validLogin))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "http://192.168.1.50")
	req.RemoteAddr = "192.168.1.11:34221"
	if w := serve(f.router, req); w.Code != http.StatusOK {
		t.Fatalf("HTTP default port rejected with %d", w.Code)
	}
}

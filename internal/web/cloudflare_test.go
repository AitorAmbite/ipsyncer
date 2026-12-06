package web

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/AitorAmbite/ipsyncer/internal/cloudflare"
	"github.com/AitorAmbite/ipsyncer/internal/config"
	"github.com/AitorAmbite/ipsyncer/internal/store"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type cfTransport func(*http.Request) (*http.Response, error)

func (f cfTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestCloudflareProtectedRoutes(t *testing.T) {
	f := newFixture(t, nil)
	for _, p := range []string{"/api/cloudflare", "/settings/cloudflare"} {
		w := f.send("GET", p, "", nil)
		if p == "/api/cloudflare" && w.Code != 401 || p == "/settings/cloudflare" && w.Code != 303 {
			t.Fatal(w.Code)
		}
	}
	cookie := f.loginCookie(t)
	w := f.send("GET", "/api/cloudflare", "", cookie)
	if w.Code != 503 || !strings.Contains(w.Body.String(), "configuration_unavailable") {
		t.Fatal(w.Body.String())
	}
	w = f.send("GET", "/settings/cloudflare", "", cookie)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "textContent") && !strings.Contains(w.Body.String(), "cf-form") {
		t.Fatal(w.Code)
	}
}
func TestCloudflareSaveRevalidateAndPreserve(t *testing.T) {
	f := newFixture(t, nil)
	key := bytes.Repeat([]byte{3}, 32)
	s := &server{db: f.db, cfKey: key, cf: cloudflare.New()}
	denied := false
	s.cf.HTTP.Transport = cfTransport(func(r *http.Request) (*http.Response, error) {
		body := `{"success":true,"result":[]}`
		code := 200
		if strings.HasSuffix(r.URL.Path, "verify") {
			body = `{"success":true,"result":{"status":"active"}}`
		}
		if r.URL.Path == "/client/v4/zones" {
			zs := []string{}
			for i := 0; i < 40; i++ {
				zs = append(zs, fmt.Sprintf(`{"id":"%032x","name":"zone"}`, i))
			}
			body = `{"success":true,"result":[` + strings.Join(zs, ",") + `],"result_info":{"total_pages":1}}`
		}
		if denied && strings.Contains(r.URL.Path, "dns_records") {
			code = 403
		}
		return &http.Response{StatusCode: code, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	router := newRouter(config.Config{Origin: testOrigin, JWTSecret: testSecret, Secure: true, CloudflareKey: key}, f.db, func() time.Time { return *f.now }, emptyDashboard, s.cf)
	f.router = router
	cookie := f.loginCookie(t)
	call := func(path, body string) *httptest.ResponseRecorder { return f.send("POST", path, body, cookie) }
	ids := []string{}
	for i := 0; i < 40; i++ {
		ids = append(ids, fmt.Sprintf("%032x", i))
	}
	raw, _ := json.Marshal(map[string]any{"token": strings.Repeat("x", 1024), "token_kind": "user", "zone_ids": ids, "expected_version": 0})
	raw = append(bytes.Repeat([]byte(" "), 4096), raw...)
	w := call("/api/cloudflare/configure", string(raw))
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"saved":true`) || strings.Contains(w.Body.String(), strings.Repeat("x", 64)) {
		t.Fatalf("save: %d %s", w.Code, w.Body.String())
	}
	denied = true
	w = call("/api/cloudflare/configure", strings.Replace(string(raw), `"expected_version":0`, `"expected_version":1`, 1))
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"saved":false`) {
		t.Fatal(w.Body.String())
	}
	cfg, e := store.LoadCloudflare(context.Background(), f.db)
	if e != nil || cfg.Version != 1 {
		t.Fatal("failed candidate changed config")
	}
	w = call("/api/cloudflare/revalidate", `{"expected_version":1}`)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"incomplete"`) {
		t.Fatal(w.Body.String())
	}
	w = call("/api/cloudflare/revalidate", `{"expected_version":1}`)
	if w.Code != 409 {
		t.Fatal("stale result accepted")
	}
}

func TestCloudflareDecodeRejectsOversizeEarly(t *testing.T) {
	reader := &countedCFReader{Reader: strings.NewReader(`{"token":"` + strings.Repeat("a", 100000) + `"}`)}
	if _, err := decodeCF(context.Background(), reader); err == nil {
		t.Fatal("oversized token accepted")
	}
	if reader.n >= 20000 {
		t.Fatalf("read too much before rejecting: %d", reader.n)
	}
	for _, raw := range []string{`{"token":[[[[]]]]}`, `{"expected_version":` + strings.Repeat("9", 100000) + `}`, `{"token":"x","token":"y"}`, `{"zone_ids":["bad"]}`, `{"unknown":true}`, `null`} {
		if _, err := decodeCF(context.Background(), strings.NewReader(raw)); err == nil {
			t.Fatal("invalid body accepted")
		}
	}
}

type countedCFReader struct {
	io.Reader
	n int
}

func (r *countedCFReader) Read(p []byte) (int, error) {
	n, e := r.Reader.Read(p)
	r.n += n
	return n, e
}

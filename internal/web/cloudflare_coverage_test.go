package web

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/AitorAmbite/ipsyncer/internal/cloudflare"
	"github.com/AitorAmbite/ipsyncer/internal/config"
	"github.com/AitorAmbite/ipsyncer/internal/store"
)

func cfFixture(t *testing.T) (fixture, *http.Cookie, []byte) {
	t.Helper()
	f := newFixture(t, nil)
	key := bytes.Repeat([]byte{7}, 32)
	f.router = newRouter(config.Config{Origin: testOrigin, JWTSecret: testSecret, Secure: true, CloudflareKey: key}, f.db, func() time.Time { return *f.now }, emptyDashboard)
	return f, f.loginCookie(t), key
}
func seedCF(t *testing.T, f fixture, key []byte) {
	t.Helper()
	err := store.SaveCloudflare(context.Background(), f.db, key, cloudflare.Credential{Token: "fixture-sensitive-token", Kind: "user"}, []cloudflare.Zone{{ID: strings.Repeat("a", 32), Name: "Selected zone"}}, cloudflare.Result{Status: "saved_with_warning", Checks: []cloudflare.Check{{Capability: "dns_edit", Status: "unverifiable"}}}, 0)
	if err != nil {
		t.Fatal(err)
	}
}
func assertCFError(t *testing.T, f fixture, cookie *http.Cookie, path, body string, status int, code string) {
	t.Helper()
	w := f.send("POST", path, body, cookie)
	var data struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &data); err != nil {
		t.Fatal(err)
	}
	if w.Code != status || data.Error.Code != code {
		t.Fatalf("got %d %s", w.Code, w.Body.String())
	}
}
func TestCloudflareStoredMetadataAndProtection(t *testing.T) {
	f, cookie, key := cfFixture(t)
	w := f.send("GET", "/api/cloudflare", "", cookie)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"configured":false`) {
		t.Fatal(w.Body.String())
	}
	seedCF(t, f, key)
	w = f.send("GET", "/api/cloudflare", "", cookie)
	var data struct {
		Configured bool              `json:"configured"`
		Version    int               `json:"version"`
		Zones      []cloudflare.Zone `json:"zones"`
		Validation cloudflare.Result `json:"validation"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &data); err != nil {
		t.Fatal(err)
	}
	if w.Code != 200 || !data.Configured || data.Version != 1 || len(data.Zones) != 1 || data.Zones[0].Name != "Selected zone" || data.Validation.Status != "saved_with_warning" {
		t.Fatal(w.Body.String())
	}
	for _, secret := range []string{"fixture-sensitive-token", "ciphertext", "nonce"} {
		if strings.Contains(w.Body.String(), secret) {
			t.Fatal("secret metadata exposed")
		}
	}
	if _, err := f.db.Exec("UPDATE cloudflare_config SET ciphertext=x'00'"); err != nil {
		t.Fatal(err)
	}
	w = f.send("GET", "/api/cloudflare", "", cookie)
	if w.Code != 503 || !strings.Contains(w.Body.String(), "configuration_unavailable") {
		t.Fatal(w.Body.String())
	}
	assertCFError(t, f, cookie, "/api/cloudflare/revalidate", `{"expected_version":1}`, 503, "configuration_unavailable")
	body := `{"token":"candidate","token_kind":"user","zone_ids":["aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"],"expected_version":1}`
	assertCFError(t, f, cookie, "/api/cloudflare/configure", body, 503, "configuration_unavailable")
}
func TestCloudflareInvalidRequestsAndMissingConfiguration(t *testing.T) {
	f, cookie, _ := cfFixture(t)
	for _, body := range []string{`{`, `{}`, `{"token":"x","token_kind":"account","account_id":"bad"}`, `{"token":"x","token_kind":"user"}`, `{"token":"x","token_kind":"user","expected_version":0,"zone_ids":[]}`} {
		assertCFError(t, f, cookie, "/api/cloudflare/configure", body, 400, "invalid_request")
	}
	for _, body := range []string{`{`, `{}`} {
		assertCFError(t, f, cookie, "/api/cloudflare/revalidate", body, 400, "invalid_request")
	}
	assertCFError(t, f, cookie, "/api/cloudflare/revalidate", `{"expected_version":0}`, 409, "not_configured")
	assertCFError(t, f, cookie, "/api/cloudflare/configure", `{"token":"x","token_kind":"user","zone_ids":["aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"],"expected_version":3}`, 409, "conflict")
}
func TestCloudflareDatabaseFailureIsSanitized(t *testing.T) {
	f, cookie, key := cfFixture(t)
	seedCF(t, f, key)
	if _, err := f.db.Exec("DROP TABLE cloudflare_config"); err != nil {
		t.Fatal(err)
	}
	w := f.send("GET", "/api/cloudflare", "", cookie)
	if w.Code != 503 || strings.Contains(w.Body.String(), "SQL") {
		t.Fatal(w.Body.String())
	}
	assertCFError(t, f, cookie, "/api/cloudflare/revalidate", `{"expected_version":1}`, 503, "unavailable")
	assertCFError(t, f, cookie, "/api/cloudflare/configure", `{"token":"x","token_kind":"user","zone_ids":["aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"],"expected_version":1}`, 503, "unavailable")
}
func TestCloudflareBusyAndReleaseAfterFailure(t *testing.T) {
	f, cookie, key := cfFixture(t)
	started := make(chan struct{})
	release := make(chan struct{})
	calls := 0
	client := cloudflare.New()
	client.HTTP.Transport = cfTransport(func(r *http.Request) (*http.Response, error) {
		calls++
		if calls == 1 {
			close(started)
			<-release
		}
		return &http.Response{StatusCode: 503, Body: io.NopCloser(strings.NewReader(""))}, nil
	})
	f.router = newRouter(config.Config{Origin: testOrigin, JWTSecret: testSecret, Secure: true, CloudflareKey: key}, f.db, func() time.Time { return *f.now }, emptyDashboard, client)
	done := make(chan int, 1)
	go func() {
		done <- f.send("POST", "/api/cloudflare/zones", `{"token":"x","token_kind":"user"}`, cookie).Code
	}()
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("request not started")
	}
	assertCFError(t, f, cookie, "/api/cloudflare/revalidate", `{"expected_version":0}`, 429, "busy")
	close(release)
	if status := <-done; status != 200 {
		t.Fatal(status)
	}
	w := f.send("POST", "/api/cloudflare/zones", `{"token":"x","token_kind":"user"}`, cookie)
	if w.Code != 200 || calls != 2 || !strings.Contains(w.Body.String(), `"partial":false`) || !strings.Contains(w.Body.String(), `"status":"unverifiable"`) {
		t.Fatal("lock not released", w.Body.String())
	}
}

func TestCloudflarePersistenceFailurePreservesConfiguration(t *testing.T) {
	f, cookie, key := cfFixture(t)
	seedCF(t, f, key)
	client := cloudflare.New()
	client.HTTP.Transport = cfTransport(func(r *http.Request) (*http.Response, error) {
		body := `{"success":true,"result":[]}`
		if strings.HasSuffix(r.URL.Path, "verify") {
			body = `{"success":true,"result":{"status":"active"}}`
		}
		if strings.HasSuffix(r.URL.Path, "/zones") {
			body = `{"success":true,"result":[{"id":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","name":"Selected zone"}],"result_info":{"total_pages":1}}`
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	f.router = newRouter(config.Config{Origin: testOrigin, JWTSecret: testSecret, Secure: true, CloudflareKey: key}, f.db, func() time.Time { return *f.now }, emptyDashboard, client)
	if _, err := f.db.Exec(`CREATE TRIGGER reject_cf_update BEFORE UPDATE ON cloudflare_config BEGIN SELECT RAISE(ABORT,'fixture failure'); END`); err != nil {
		t.Fatal(err)
	}
	assertCFError(t, f, cookie, "/api/cloudflare/configure", `{"token":"replacement","token_kind":"user","zone_ids":["aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"],"expected_version":1}`, 503, "unavailable")
	assertCFError(t, f, cookie, "/api/cloudflare/revalidate", `{"expected_version":1}`, 503, "unavailable")
	cfg, err := store.LoadCloudflare(context.Background(), f.db)
	if err != nil {
		t.Fatal(err)
	}
	token, err := cfg.Token(key)
	if err != nil || token != "fixture-sensitive-token" || cfg.Version != 1 || cfg.Validation.Status != "saved_with_warning" {
		t.Fatal("failed persistence altered previous configuration")
	}
}

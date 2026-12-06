package cloudflare

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestValidateWarningAndFailures(t *testing.T) {
	for _, tc := range []struct {
		name, fail, status string
		partial            bool
	}{{"warning", "", "saved_with_warning", false}, {"denied", "403", "incomplete", false}, {"temporary", "503", "unverifiable", false}, {"invalid", "401", "invalid", false}} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			c := New()
			c.HTTP.Transport = transport(func(r *http.Request) (*http.Response, error) {
				calls++
				if r.Method != "GET" || r.URL.Host != "api.cloudflare.com" || r.Header.Get("Authorization") != "Bearer test-token" {
					t.Fatal("unsafe request")
				}
				status := 200
				body := `{"success":true,"result":{"status":"active"}}`
				if strings.Contains(r.URL.Path, "dns_records") {
					body = `{"success":true,"result":[]}`
					if tc.fail == "403" {
						status = 403
					}
					if tc.fail == "503" {
						status = 503
					}
				} else if r.URL.Path == "/client/v4/zones" {
					body = `{"success":true,"result":[{"id":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","name":"zone"}],"result_info":{"total_pages":1}}`
				}
				if tc.fail == "401" {
					status = 401
				}
				return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}, nil
			})
			_, r := c.Validate(context.Background(), Credential{Token: "test-token", Kind: "user"}, []string{strings.Repeat("a", 32)})
			if r.Status != tc.status {
				t.Fatalf("got %s: %+v", r.Status, r)
			}
			if r.Savable() != (tc.name == "warning") {
				t.Fatal("incorrect persistence decision")
			}
			if tc.name == "invalid" && calls != 1 {
				t.Fatal("continued after invalid credential")
			}
			if tc.name == "warning" {
				if len(r.Checks) != 4 || r.Checks[3].Status != "unverifiable" {
					t.Fatal(r)
				}
			}
		})
	}
}
func TestValidateUnlimitedZonesAndAccount(t *testing.T) {
	c := New()
	pages := 0
	c.HTTP.Transport = transport(func(r *http.Request) (*http.Response, error) {
		body := `{"success":true,"result":[]}`
		switch {
		case strings.HasSuffix(r.URL.Path, "/verify"):
			if !strings.Contains(r.URL.Path, "/accounts/") {
				t.Fatal("wrong token endpoint")
			}
			body = `{"success":true,"result":{"status":"active"}}`
		case strings.HasSuffix(r.URL.Path, "/zones"):
			pages++
			zs := []string{}
			for i := 0; i < 30; i++ {
				zs = append(zs, fmt.Sprintf(`{"id":"%032x","name":"zone"}`, i))
			}
			body = `{"success":true,"result":[` + strings.Join(zs, ",") + `],"result_info":{"total_pages":1}}`
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	ids := []string{}
	for i := 0; i < 30; i++ {
		ids = append(ids, fmt.Sprintf("%032x", i))
	}
	zs, r := c.Validate(context.Background(), Credential{Token: "test", Kind: "account", Account: strings.Repeat("a", 32)}, ids)
	if !r.Savable() || len(zs) != 30 || pages != 1 {
		t.Fatalf("truncated: %d %+v", len(zs), r)
	}
}
func TestCancelledDiscoveryIsPartial(t *testing.T) {
	c := New()
	c.HTTP.Transport = transport(func(r *http.Request) (*http.Response, error) { return nil, context.DeadlineExceeded })
	ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond)
	defer cancel()
	_, r := c.Discover(ctx, Credential{Token: "x", Kind: "user"})
	if r.Status != "unverifiable" || r.Savable() || r.Checks[0].Code != "temporary" {
		t.Fatal(r)
	}
}

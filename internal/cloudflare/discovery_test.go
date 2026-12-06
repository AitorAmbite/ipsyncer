package cloudflare

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestDiscoveryPaginationAndPartialResults(t *testing.T) {
	for _, tc := range []struct {
		name, second string
		status       int
		want         int
		partial      bool
	}{{"complete", `{"success":true,"result":[{"id":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb","name":"second"}],"result_info":{"total_pages":2}}`, 200, 2, false}, {"rate limited", "", 429, 1, true}, {"malformed zones", `{"success":true,"result":{}}`, 200, 1, true}, {"invalid ID", `{"success":true,"result":[{"id":"invalid"}],"result_info":{"total_pages":2}}`, 200, 1, true}, {"duplicate pages", `{"success":true,"result":[{"id":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}],"result_info":{"total_pages":3}}`, 200, 1, true}} {
		t.Run(tc.name, func(t *testing.T) {
			c := New()
			pages := []string{}
			c.HTTP.Transport = transport(func(r *http.Request) (*http.Response, error) {
				body := `{"success":true,"result":{"status":"active"}}`
				status := 200
				if strings.HasSuffix(r.URL.Path, "/zones") {
					pages = append(pages, r.URL.Query().Get("page"))
					if len(pages) == 1 {
						body = `{"success":true,"result":[{"id":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","name":"first"}],"result_info":{"total_pages":2}}`
					} else {
						body = tc.second
						status = tc.status
					}
				}
				return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}, nil
			})
			zs, r := c.Discover(context.Background(), Credential{Token: "fixture", Kind: "user"})
			if len(zs) != tc.want || r.Partial != tc.partial || r.Savable() || strings.Join(pages, ",") != "1,2" {
				t.Fatalf("zones=%+v result=%+v pages=%v", zs, r, pages)
			}
			if zs[0].Name != "first" {
				t.Fatal("lost previous page")
			}
		})
	}
}
func TestProviderMalformedAndOversizedResponses(t *testing.T) {
	for _, body := range []string{`{`, `{"success":false}`, strings.Repeat("x", (1<<20)+1)} {
		t.Run(fmt.Sprint(len(body)), func(t *testing.T) {
			c := New()
			c.HTTP.Transport = transport(func(*http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
			})
			_, r := c.Validate(context.Background(), Credential{Token: "fixture", Kind: "user"}, []string{strings.Repeat("a", 32)})
			if r.Status != "unverifiable" || r.Savable() || r.Checks[0].Code != "temporary" {
				t.Fatal(r)
			}
		})
	}
}
func TestProviderRedirectIsNotFollowed(t *testing.T) {
	c := New()
	calls := 0
	c.HTTP.Transport = transport(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.URL.Host != "api.cloudflare.com" {
			t.Fatal("token redirected to another host")
		}
		return &http.Response{StatusCode: 302, Header: http.Header{"Location": []string{"https://other.invalid/token"}}, Body: io.NopCloser(strings.NewReader("")), Request: r}, nil
	})
	_, r := c.Discover(context.Background(), Credential{Token: "fixture", Kind: "user"})
	if calls != 1 || r.Status != "unverifiable" || r.Savable() {
		t.Fatalf("calls=%d result=%+v", calls, r)
	}
}
func TestSelectedZoneOutsideScopeCannotBeSaved(t *testing.T) {
	c := New()
	calls := 0
	c.HTTP.Transport = transport(func(r *http.Request) (*http.Response, error) {
		calls++
		body := `{"success":true,"result":{"status":"active"}}`
		if strings.HasSuffix(r.URL.Path, "/zones") {
			body = `{"success":true,"result":[],"result_info":{"total_pages":1}}`
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	zs, r := c.Validate(context.Background(), Credential{Token: "fixture", Kind: "user"}, []string{strings.Repeat("a", 32)})
	if len(zs) != 0 || r.Status != "incomplete" || r.Savable() || calls != 2 || r.Checks[len(r.Checks)-1].ZoneID != strings.Repeat("a", 32) {
		t.Fatal(r)
	}
}

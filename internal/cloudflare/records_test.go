package cloudflare

import (
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"strings"
	"testing"
)

type recordTransport func(*http.Request) (*http.Response, error)

func (f recordTransport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestUpdateContentRequiresMatchingNameInResponse(t *testing.T) {
	const zone = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	const id = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	client := New()
	client.HTTP.Transport = recordTransport(func(req *http.Request) (*http.Response, error) {
		body, err := io.ReadAll(req.Body)
		if err != nil || req.Method != "PATCH" || req.URL.Path != "/client/v4/zones/"+zone+"/dns_records/"+id ||
			string(body) != `{"content":"8.8.4.4"}` {
			t.Fatalf("unexpected PATCH: %s %s %s, error %v", req.Method, req.URL.Path, body, err)
		}
		payload := fmt.Sprintf(`{"success":true,"result":{"id":%q,"name":"renamed.example.test","type":"A","content":"8.8.4.4"}}`, id)
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(payload))}, nil
	})
	if err := client.UpdateContent(t.Context(), "test-credential", zone, id, "home.example.test", netip.MustParseAddr("8.8.4.4")); err == nil {
		t.Fatal("confirmed a write for a different name")
	}
}

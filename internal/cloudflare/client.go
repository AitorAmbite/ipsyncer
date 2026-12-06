package cloudflare

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type Zone struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
type Credential struct {
	Token   string `json:"token"`
	Kind    string `json:"token_kind"`
	Account string `json:"account_id"`
}
type Check struct {
	Capability string `json:"capability"`
	ZoneID     string `json:"zone_id,omitempty"`
	Status     string `json:"status"`
	Code       string `json:"code"`
	Message    string `json:"message"`
}
type Result struct {
	Scope     string    `json:"scope"`
	Version   int64     `json:"config_version"`
	CheckedAt time.Time `json:"checked_at"`
	Status    string    `json:"status"`
	Partial   bool      `json:"partial"`
	Checks    []Check   `json:"checks"`
}

func (r Result) Savable() bool {
	return !r.Partial && (r.Status == "saved_with_warning" || r.Status == "ready")
}

var idPattern = regexp.MustCompile(`^[a-fA-F0-9]{32}$`)

func ValidID(s string) bool { return idPattern.MatchString(s) }
func (c Credential) Valid() bool {
	return strings.TrimSpace(c.Token) != "" && len(c.Token) <= 1024 && !strings.ContainsFunc(c.Token, func(r rune) bool { return r <= 32 || r == 127 }) && (c.Kind == "user" && c.Account == "" || c.Kind == "account" && ValidID(c.Account))
}

type Client struct{ HTTP *http.Client }

func New() *Client {
	return &Client{HTTP: &http.Client{Timeout: 25 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

type envelope struct {
	Success bool            `json:"success"`
	Result  json.RawMessage `json:"result"`
	Info    struct {
		TotalPages int `json:"total_pages"`
	} `json:"result_info"`
}

func (c *Client) get(ctx context.Context, token, path string) (envelope, string) {
	out, err := c.request(ctx, http.MethodGet, token, path, nil)
	switch {
	case err == nil:
		return out, ""
	case err.Status == http.StatusUnauthorized:
		return out, "invalid"
	case err.Status == http.StatusForbidden:
		return out, "denied"
	default:
		return out, "temporary"
	}
}

func (c *Client) request(ctx context.Context, method, token, path string, body []byte) (envelope, *APIError) {
	var out envelope
	req, err := http.NewRequestWithContext(ctx, method, "https://api.cloudflare.com/client/v4"+path, bytes.NewReader(body))
	if err != nil {
		return out, &APIError{}
	}
	req.Header.Set("Authorization", "Bearer "+token)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return out, &APIError{}
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return out, &APIError{Status: resp.StatusCode, RetryAfter: parseRetryAfter(resp.Header.Get("Retry-After"))}
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, (1<<20)+1))
	if err != nil || len(data) > 1<<20 || json.Unmarshal(data, &out) != nil || !out.Success {
		return out, &APIError{}
	}
	return out, nil
}

func check(cap, zone, code string) Check {
	x := Check{Capability: cap, ZoneID: zone, Code: code, Status: "verified", Message: "Verificado"}
	switch code {
	case "invalid":
		x.Status = "denied"
		x.Message = "Credencial inválida, caducada o revocada. Sustituye el token y vuelve a comprobar."
	case "denied":
		x.Status = "denied"
		x.Message = "Acceso denegado. Revisa los permisos y el alcance de zonas en Cloudflare y vuelve a comprobar. No se puede determinar el permiso exacto ausente."
	case "temporary":
		x.Status = "unverifiable"
		x.Message = "No se pudo completar la comprobación. Reintenta más tarde; no implica que falten permisos."
	case "edit_unverifiable":
		x.Status = "unverifiable"
		x.Message = "Zone / DNS / Edit: no verificable sin permisos adicionales o modificar DNS. Revisa el permiso en Cloudflare. Se puede guardar con advertencia si las demás comprobaciones son satisfactorias."
	}
	return x
}
func (c *Client) Discover(ctx context.Context, cred Credential) ([]Zone, Result) {
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	r := Result{Scope: "candidate", CheckedAt: time.Now().UTC(), Status: "unverifiable", Checks: []Check{}}
	zones := []Zone{}
	p := "/user/tokens/verify"
	if cred.Kind == "account" {
		p = "/accounts/" + cred.Account + "/tokens/verify"
	}
	env, code := c.get(ctx, cred.Token, p)
	if code == "" {
		var state struct {
			Status string `json:"status"`
		}
		if json.Unmarshal(env.Result, &state) != nil {
			code = "temporary"
		} else if state.Status != "active" {
			code = "invalid"
		}
	}
	r.Checks = append(r.Checks, check("credential", "", code))
	if code != "" {
		finish(&r)
		return zones, r
	}
	seen := map[string]bool{}
	for page := 1; ; page++ {
		env, code = c.get(ctx, cred.Token, "/zones?per_page=50&page="+strconv.Itoa(page))
		if code != "" {
			r.Partial = true
			r.Checks = append(r.Checks, check("zone_read", "", code))
			break
		}
		var batch []Zone
		if json.Unmarshal(env.Result, &batch) != nil {
			r.Partial = true
			r.Checks = append(r.Checks, check("zone_read", "", "temporary"))
			break
		}
		added := 0
		for _, z := range batch {
			if !ValidID(z.ID) {
				r.Partial = true
				continue
			}
			if !seen[z.ID] {
				seen[z.ID] = true
				zones = append(zones, z)
				added++
			}
		}
		if page >= env.Info.TotalPages && len(batch) < 50 || env.Info.TotalPages > 0 && page >= env.Info.TotalPages {
			r.Checks = append(r.Checks, check("zone_read", "", ""))
			break
		}
		if added == 0 {
			r.Partial = true
			r.Checks = append(r.Checks, check("zone_read", "", "temporary"))
			break
		}
	}
	finish(&r)
	return zones, r
}
func (c *Client) Validate(ctx context.Context, cred Credential, ids []string) ([]Zone, Result) {
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	zones, r := c.Discover(ctx, cred)
	selected := []Zone{}
	lookup := map[string]Zone{}
	for _, z := range zones {
		lookup[z.ID] = z
	}
	if r.Partial || len(r.Checks) < 2 || r.Checks[0].Status != "verified" || r.Checks[1].Status != "verified" {
		return selected, r
	}
	for _, id := range ids {
		z, ok := lookup[id]
		if !ok {
			r.Checks = append(r.Checks, check("zone_read", id, "denied"))
			continue
		}
		selected = append(selected, z)
		_, code := c.get(ctx, cred.Token, "/zones/"+id+"/dns_records?per_page=1")
		r.Checks = append(r.Checks, check("dns_read", id, code), check("dns_edit", id, "edit_unverifiable"))
	}
	finish(&r)
	if len(ids) == 0 {
		r.Status = "unverifiable"
	}
	return selected, r
}
func finish(r *Result) {
	r.Status = "saved_with_warning"
	edit := false
	for _, x := range r.Checks {
		if x.Code == "invalid" {
			r.Status = "invalid"
			return
		}
		if x.Status == "denied" {
			r.Status = "incomplete"
		}
	}
	if r.Status == "incomplete" {
		return
	}
	for _, x := range r.Checks {
		if x.Code == "edit_unverifiable" {
			edit = true
		} else if x.Status != "verified" {
			r.Status = "unverifiable"
			return
		}
	}
	if r.Partial || !edit {
		r.Status = "unverifiable"
	}
}

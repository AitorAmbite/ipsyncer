package cloudflare

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"time"
)

const PerPage = 50

var ErrInvalidRecord = errors.New("invalid DNS record")

type APIError struct {
	Status     int
	RetryAfter time.Time
}

func (e *APIError) Error() string { return "Cloudflare request failed" }

func parseRetryAfter(value string) time.Time {
	if seconds, err := strconv.ParseInt(value, 10, 64); err == nil {
		if seconds >= 0 && seconds <= math.MaxInt64/int64(time.Second) {
			return time.Now().Add(time.Duration(seconds) * time.Second)
		}
		return time.Time{}
	}
	date, _ := http.ParseTime(value)
	return date
}

type DNSRecord struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Type    string `json:"type"`
	Content string `json:"content"`
	Proxied *bool  `json:"proxied"`
	TTL     *int   `json:"ttl"`
}

func (r DNSRecord) valid() bool {
	ip, err := netip.ParseAddr(r.Content)
	return ValidID(r.ID) && r.Name != "" && r.Type == "A" && err == nil && ip.Is4()
}

func (c *Client) ListRecords(ctx context.Context, token, zoneID, query string, page int) ([]DNSRecord, int, error) {
	if !ValidID(zoneID) || page < 1 {
		return nil, 0, ErrInvalidRecord
	}
	values := url.Values{"type": {"A"}, "page": {strconv.Itoa(page)}, "per_page": {strconv.Itoa(PerPage)}}
	if query != "" {
		values.Set("name.contains", query)
	}
	out, upstream := c.request(ctx, http.MethodGet, token, "/zones/"+zoneID+"/dns_records?"+values.Encode(), nil)
	if upstream != nil {
		return nil, 0, upstream
	}
	var records []DNSRecord
	if json.Unmarshal(out.Result, &records) != nil || records == nil || len(records) > PerPage || out.Info.TotalPages < 0 ||
		(len(records) > 0 && out.Info.TotalPages < page) {
		return nil, 0, &APIError{}
	}
	for _, record := range records {
		if !record.valid() {
			return nil, 0, &APIError{}
		}
	}
	return records, out.Info.TotalPages, nil
}

func (c *Client) Record(ctx context.Context, token, zoneID, recordID string) (DNSRecord, error) {
	record, err := c.recordRequest(ctx, http.MethodGet, token, zoneID, recordID, nil)
	if err == nil && record.Type != "A" {
		return DNSRecord{}, ErrInvalidRecord
	}
	if err == nil && !record.valid() {
		return DNSRecord{}, &APIError{}
	}
	return record, err
}

func (c *Client) UpdateContent(ctx context.Context, token, zoneID, recordID, expectedName string, ip netip.Addr) error {
	if !ip.Is4() {
		return ErrInvalidRecord
	}
	body, err := json.Marshal(struct {
		Content string `json:"content"`
	}{Content: ip.String()})
	if err != nil {
		return err
	}
	record, err := c.recordRequest(ctx, http.MethodPatch, token, zoneID, recordID, body)
	if err == nil && (!record.valid() || record.Name != expectedName || record.Content != ip.String()) {
		return &APIError{}
	}
	return err
}

func (c *Client) recordRequest(ctx context.Context, method, token, zoneID, recordID string, body []byte) (DNSRecord, error) {
	var record DNSRecord
	if !ValidID(zoneID) || !ValidID(recordID) {
		return record, ErrInvalidRecord
	}
	out, upstream := c.request(ctx, method, token, "/zones/"+zoneID+"/dns_records/"+recordID, body)
	if upstream != nil {
		return record, upstream
	}
	if json.Unmarshal(out.Result, &record) != nil || record.ID != recordID || record.Type == "" || record.Name == "" {
		return record, &APIError{}
	}
	return record, nil
}

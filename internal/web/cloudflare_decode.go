package web

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/AitorAmbite/ipsyncer/internal/cloudflare"
	"io"
)

// Bound individual JSON strings before the decoder can allocate them. This is
// deliberately not a bound on the number of zones or total request size.
type cfReader struct {
	ctx         context.Context
	r           io.Reader
	in, escaped bool
	size        int
	number      int
}

func (r *cfReader) Read(p []byte) (int, error) {
	if e := r.ctx.Err(); e != nil {
		return 0, e
	}
	if len(p) > 1024 {
		p = p[:1024]
	}
	n, e := r.r.Read(p)
	for i, b := range p[:n] {
		if r.in {
			r.size++
			if r.size > 8192 {
				return i, errors.New("JSON string too long")
			}
			if r.escaped {
				r.escaped = false
			} else if b == '\\' {
				r.escaped = true
			} else if b == '"' {
				r.in = false
			}
		} else if b == '"' {
			r.number = 0
			r.in = true
			r.size = 0
		} else {
			if (b >= '0' && b <= '9') || b == '-' || b == '+' || b == '.' || b == 'e' || b == 'E' {
				r.number++
				if r.number > 64 {
					return i, errors.New("number too long")
				}
			} else {
				r.number = 0
			}
		}
	}
	return n, e
}
func decodeCF(ctx context.Context, body io.Reader) (cfRequest, error) {
	var req cfRequest
	bad := errors.New("invalid Cloudflare request")
	d := json.NewDecoder(&cfReader{ctx: ctx, r: body})
	d.UseNumber()
	t, e := d.Token()
	if e != nil || t != json.Delim('{') {
		return req, bad
	}
	fields := map[string]bool{}
	for d.More() {
		t, e = d.Token()
		if e != nil {
			return req, bad
		}
		name, ok := t.(string)
		if !ok || fields[name] {
			return req, bad
		}
		fields[name] = true
		switch name {
		case "token", "token_kind", "account_id":
			value, err := d.Token()
			if err != nil {
				return req, bad
			}
			v, ok := value.(string)
			if !ok {
				return req, bad
			}
			switch name {
			case "token":
				if len(v) > 1024 {
					return req, bad
				}
				req.Token = v
			case "token_kind":
				req.Kind = v
			case "account_id":
				req.Account = v
			}
		case "expected_version":
			value, err := d.Token()
			if err != nil {
				return req, bad
			}
			n, ok := value.(json.Number)
			if !ok || len(n) > 19 {
				return req, bad
			}
			v, err := n.Int64()
			if err != nil || v < 0 {
				return req, bad
			}
			req.Version = &v
		case "zone_ids":
			t, e = d.Token()
			if e != nil || t != json.Delim('[') {
				return req, bad
			}
			seen := map[string]bool{}
			for d.More() {
				if ctx.Err() != nil {
					return req, bad
				}
				v, err := d.Token()
				id, ok := v.(string)
				if err != nil || !ok || !cloudflare.ValidID(id) || seen[id] {
					return req, bad
				}
				seen[id] = true
				req.IDs = append(req.IDs, id)
			}
			_, e = d.Token()
		default:
			return req, bad
		}
		if e != nil {
			return req, bad
		}
	}
	if _, e = d.Token(); e != nil {
		return req, bad
	}
	if _, e = d.Token(); e != io.EOF {
		return req, bad
	}
	return req, nil
}

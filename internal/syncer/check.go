package syncer

import (
	"errors"
	"github.com/AitorAmbite/ipsyncer/internal/cloudflare"
	"github.com/AitorAmbite/ipsyncer/internal/store"
	"net/http"
)

var errSuperseded = errors.New("synchronization configuration changed")
var errWriteUnconfirmed = errors.New("DNS write unconfirmed")

func checkError(err error) string {
	switch {
	case errors.Is(err, errPublicIP):
		return "public_ip_unavailable"
	case errors.Is(err, store.ErrProtection):
		return "configuration_unavailable"
	case errors.Is(err, errWriteUnconfirmed):
		return "write_unconfirmed"
	case errors.Is(err, cloudflare.ErrInvalidRecord):
		return "record_unavailable"
	}
	var upstream *cloudflare.APIError
	if errors.As(err, &upstream) {
		switch upstream.Status {
		case http.StatusNotFound:
			return "record_unavailable"
		case http.StatusUnauthorized, http.StatusForbidden:
			return "cloudflare_access_denied"
		case http.StatusTooManyRequests:
			return "rate_limited"
		}
	}
	return "temporary"
}

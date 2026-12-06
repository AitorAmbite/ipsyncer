package syncer

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/netip"
	"strings"
)

var errPublicIP = errors.New("public IPv4 unavailable")

var nonPublicIPv4 = [...]netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("192.88.99.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("240.0.0.0/4"),
}

func (s *Service) publicIP(ctx context.Context) (netip.Addr, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.ipify.org", nil)
	if err != nil {
		return netip.Addr{}, errPublicIP
	}
	res, err := s.ipClient.Do(req)
	if err != nil {
		return netip.Addr{}, errPublicIP
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return netip.Addr{}, errPublicIP
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, 65))
	if err != nil || len(body) > 64 {
		return netip.Addr{}, errPublicIP
	}
	ip, err := netip.ParseAddr(strings.TrimSpace(string(body)))
	if err != nil || !ip.Is4() || !ip.IsGlobalUnicast() || ip.IsPrivate() {
		return netip.Addr{}, errPublicIP
	}
	for _, reserved := range nonPublicIPv4 {
		if reserved.Contains(ip) {
			return netip.Addr{}, errPublicIP
		}
	}
	return ip, nil
}

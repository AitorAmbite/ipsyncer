package config

import (
	"encoding/base64"
	"errors"
	"net"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
)

type Config struct {
	CloudflareKey                                  []byte
	Addr, DBPath, Origin, JWTSecret, AdminPassword string
	TrustedProxyIP, LANPort                        string
	Secure                                         bool
}

func Load(get func(string) string) (Config, error) {
	c := Config{
		Addr: get("IPSYNCER_ADDR"), DBPath: get("IPSYNCER_DB_PATH"),
		Origin: get("IPSYNCER_PUBLIC_ORIGIN"), JWTSecret: get("IPSYNCER_JWT_SECRET"),
		AdminPassword:  get("IPSYNCER_ADMIN_PASSWORD"),
		TrustedProxyIP: get("IPSYNCER_TRUSTED_PROXY_IP"),
	}
	if c.Addr == "" {
		c.Addr = "127.0.0.1:8080"
	}
	if c.DBPath == "" {
		c.DBPath = "./data/ipsyncer.db"
	}
	if err := c.configureOrigin(get("IPSYNCER_COOKIE_SECURE"), get("IPSYNCER_LAN_PORT")); err != nil {
		return Config{}, err
	}
	if len(c.JWTSecret) < 32 || strings.TrimSpace(c.JWTSecret) == "" {
		return Config{}, errors.New("IPSYNCER_JWT_SECRET requiere al menos 32 bytes aleatorios")
	}
	if raw := get("IPSYNCER_CLOUDFLARE_ENCRYPTION_KEY"); raw != "" {
		key, err := base64.StdEncoding.DecodeString(raw)
		if err != nil || len(key) != 32 || string(key) == c.JWTSecret {
			return Config{}, errors.New("IPSYNCER_CLOUDFLARE_ENCRYPTION_KEY debe ser base64 de 32 bytes y distinta de JWT")
		}
		c.CloudflareKey = key
	}
	if c.TrustedProxyIP != "" {
		ip, err := netip.ParseAddr(c.TrustedProxyIP)
		if err != nil || ip.Zone() != "" || ip.IsUnspecified() {
			return Config{}, errors.New("IPSYNCER_TRUSTED_PROXY_IP debe ser una IP de proxy exacta")
		}
	}
	return c, nil
}

func (c *Config) configureOrigin(secure, lanPort string) error {
	if lanPort != "" {
		port, err := strconv.ParseUint(lanPort, 10, 16)
		if err != nil || port == 0 || strconv.FormatUint(port, 10) != lanPort {
			return errors.New("IPSYNCER_LAN_PORT debe ser un puerto entre 1 y 65535")
		}
		if c.Origin != "" || (secure != "" && secure != "false") {
			return errors.New("en modo LAN deja IPSYNCER_PUBLIC_ORIGIN e IPSYNCER_COOKIE_SECURE vacíos")
		}
		c.LANPort = lanPort
		return nil
	}

	origin, hostname, scheme, err := normalizeOrigin(c.Origin)
	if err != nil {
		return err
	}
	c.Origin = origin
	switch secure {
	case "", "true":
		c.Secure = true
	case "false":
		if hostname != "localhost" && hostname != "127.0.0.1" && hostname != "::1" {
			return errors.New("la cookie sin Secure solo se permite en HTTP local")
		}
	default:
		return errors.New("IPSYNCER_COOKIE_SECURE debe ser true o false")
	}
	if (c.Secure && scheme != "https") || (!c.Secure && scheme != "http") {
		return errors.New("el esquema del origen no coincide con la configuración de cookie")
	}
	return nil
}

func normalizeOrigin(raw string) (origin, hostname, scheme string, err error) {
	invalid := errors.New("IPSYNCER_PUBLIC_ORIGIN debe ser un origen HTTP(S) sin ruta ni credenciales")
	u, parseErr := url.Parse(raw)
	if parseErr != nil || u.Hostname() == "" || u.User != nil ||
		(u.Scheme != "http" && u.Scheme != "https") || !strings.EqualFold(raw, u.Scheme+"://"+u.Host) {
		return "", "", "", invalid
	}
	hostname = strings.ToLower(u.Hostname())
	host := hostname
	if ip, ipErr := netip.ParseAddr(hostname); ipErr == nil && ip.Zone() == "" {
		if ip.Is4In6() {
			return "", "", "", invalid
		}
		hostname, host = ip.String(), ip.String()
		if ip.Is6() {
			host = "[" + host + "]"
		}
	} else if strings.ContainsAny(u.Host, "[]%") || numericHostSuffix(hostname) ||
		strings.ContainsFunc(hostname, func(r rune) bool { return r > 127 }) {
		return "", "", "", invalid
	}
	if port := u.Port(); port != "" {
		n, parseErr := strconv.ParseUint(port, 10, 16)
		if parseErr != nil || n == 0 {
			return "", "", "", invalid
		}
		if !(u.Scheme == "http" && n == 80 || u.Scheme == "https" && n == 443) {
			host = net.JoinHostPort(hostname, strconv.FormatUint(n, 10))
		}
	} else if strings.HasSuffix(u.Host, ":") {
		return "", "", "", invalid
	}
	return u.Scheme + "://" + host, hostname, u.Scheme, nil
}

// Browsers interpret DNS-looking names with a numeric final label as IPv4.
// Require the unambiguous dotted-decimal spelling already accepted by netip.
func numericHostSuffix(hostname string) bool {
	bare := strings.TrimSuffix(hostname, ".")
	last := bare[strings.LastIndexByte(bare, '.')+1:]
	if strings.HasPrefix(last, "0x") {
		return strings.Trim(last[2:], "0123456789abcdef") == ""
	}
	return last != "" && strings.Trim(last, "0123456789") == ""
}

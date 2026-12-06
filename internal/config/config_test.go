package config

import (
	"strings"
	"testing"
)

func TestLoadOriginAndCookiePolicy(t *testing.T) {
	for _, tc := range []struct {
		name, origin, secure, secret string
		wantError                    bool
	}{
		{"HTTPS by default", "https://panel.example", "", strings.Repeat("x", 32), false},
		{"HTTPS with port", "https://panel.example:8443", "true", strings.Repeat("x", 32), false},
		{"local HTTP", "http://localhost:8080", "false", strings.Repeat("x", 32), false},
		{"local IPv6", "http://[::1]:8080", "false", strings.Repeat("x", 32), false},
		{"external insecure cookie", "http://panel.example", "false", strings.Repeat("x", 32), true},
		{"HTTP by default", "http://localhost", "", strings.Repeat("x", 32), true},
		{"wrong scheme", "https://localhost", "false", strings.Repeat("x", 32), true},
		{"origin with path", "https://panel.example/", "", strings.Repeat("x", 32), true},
		{"origin with credentials", "https://test@panel.example", "", strings.Repeat("x", 32), true},
		{"invalid cookie setting", "https://panel.example", "maybe", strings.Repeat("x", 32), true},
		{"short key", "https://panel.example", "", strings.Repeat("x", 31), true},
		{"blank key", "https://panel.example", "", strings.Repeat(" ", 32), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			values := map[string]string{
				"IPSYNCER_PUBLIC_ORIGIN": tc.origin, "IPSYNCER_COOKIE_SECURE": tc.secure, "IPSYNCER_JWT_SECRET": tc.secret,
			}
			cfg, err := Load(func(key string) string { return values[key] })
			if (err != nil) != tc.wantError {
				t.Fatalf("unexpected validation: %v", err)
			}
			if err == nil && (cfg.Origin != tc.origin || cfg.Secure != (tc.secure != "false") ||
				cfg.Addr != "127.0.0.1:8080" || cfg.DBPath != "./data/ipsyncer.db") {
				t.Fatalf("incorrect defaults or cookie settings")
			}
		})
	}
}

func TestTrustedProxyMustBeAnExactIP(t *testing.T) {
	for _, tc := range []struct {
		ip      string
		wantErr bool
	}{
		{"", false}, {"10.20.30.40", false}, {"::1", false},
		{"10.20.30.0/24", true}, {"proxy.example", true}, {"0.0.0.0", true}, {"fe80::1%eth0", true},
	} {
		values := map[string]string{
			"IPSYNCER_PUBLIC_ORIGIN": "https://panel.example", "IPSYNCER_JWT_SECRET": strings.Repeat("x", 32),
			"IPSYNCER_TRUSTED_PROXY_IP": tc.ip,
		}
		cfg, err := Load(func(key string) string { return values[key] })
		if (err != nil) != tc.wantErr || (err == nil && cfg.TrustedProxyIP != tc.ip) {
			t.Fatalf("proxy %q: unexpected validation %v", tc.ip, err)
		}
	}
}

func TestConfiguredOriginMatchesBrowserSerialization(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"HTTPS://Panel.Example:443", "https://panel.example"},
		{"https://Panel.Example:08443", "https://panel.example:8443"},
		{"https://[2001:0DB8::0001]:443", "https://[2001:db8::1]"},
		{"https://panel.example:", ""},
		{"https://panel.example:65536", ""},
		{"https://[fe80::1%25eth0]", ""},
		{"https://[::ffff:192.0.2.1]", ""},
		{"https://[::ffff:c000:201]", ""},
		{"https://127.1", ""},
		{"https://0177.0.0.1.", ""},
		{"https://0x7f000001", ""},
		{"https://127.0.0.1:443", "https://127.0.0.1"},
	} {
		t.Run(tc.input, func(t *testing.T) {
			values := map[string]string{
				"IPSYNCER_PUBLIC_ORIGIN": tc.input, "IPSYNCER_JWT_SECRET": strings.Repeat("x", 32),
			}
			cfg, err := Load(func(key string) string { return values[key] })
			if (err != nil) != (tc.want == "") || cfg.Origin != tc.want {
				t.Fatalf("origin=%q err=%v, expected %q", cfg.Origin, err, tc.want)
			}
		})
	}
}

func TestCloudflareKeyConfiguration(t *testing.T) {
	for _, tc := range []struct {
		raw   string
		valid bool
		size  int
	}{{"", true, 0}, {"bad", false, 0}, {"eHh4eHh4eHh4eHh4eHh4eHh4eHh4eHh4eHh4eHh4eHg=", false, 0}, {"CQkJCQkJCQkJCQkJCQkJCQkJCQkJCQkJCQkJCQkJCQk=", true, 32}} {
		values := map[string]string{"IPSYNCER_PUBLIC_ORIGIN": "https://panel.example", "IPSYNCER_JWT_SECRET": strings.Repeat("x", 32), "IPSYNCER_CLOUDFLARE_ENCRYPTION_KEY": tc.raw}
		cfg, err := Load(func(k string) string { return values[k] })
		if (err == nil) != tc.valid {
			t.Fatalf("unexpected validity: %v", err)
		}
		if err == nil && len(cfg.CloudflareKey) != tc.size {
			t.Fatal("wrong key length")
		}
	}
}

func TestLANPortEnablesLocalHTTPWithoutFixedOrigin(t *testing.T) {
	for _, tc := range []struct {
		name, port, origin, secure string
		valid                      bool
	}{
		{name: "standard LAN port", port: "8080", valid: true},
		{name: "alternate LAN port", port: "19000", valid: true},
		{name: "HTTP default port", port: "80", valid: true},
		{name: "private origin without opt-in", origin: "http://192.168.10.25:8080", secure: "false"},
		{name: "fixed origin conflicts with LAN", port: "8080", origin: "https://panel.example"},
		{name: "secure cookie on LAN HTTP", port: "8080", secure: "true"},
		{name: "zero port", port: "0"},
		{name: "port overflow", port: "65536"},
		{name: "address as port", port: "192.168.0.20:8080"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			values := map[string]string{
				"IPSYNCER_LAN_PORT": tc.port, "IPSYNCER_PUBLIC_ORIGIN": tc.origin,
				"IPSYNCER_COOKIE_SECURE": tc.secure, "IPSYNCER_JWT_SECRET": strings.Repeat("x", 32),
			}
			cfg, err := Load(func(key string) string { return values[key] })
			if !tc.valid {
				if err == nil {
					t.Fatal("invalid configuration accepted")
				}
				return
			}
			if err != nil || cfg.LANPort != tc.port || cfg.Origin != "" || cfg.Secure {
				t.Fatalf("unexpected LAN config: port=%q origin=%q secure=%t err=%v", cfg.LANPort, cfg.Origin, cfg.Secure, err)
			}
		})
	}
}

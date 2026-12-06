package main

import (
	"context"
	"errors"
	"net"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunRequiresBootstrapBeforeOpeningHTTP(t *testing.T) {
	values := map[string]string{
		"IPSYNCER_PUBLIC_ORIGIN": "https://panel.example",
		"IPSYNCER_JWT_SECRET":    strings.Repeat("x", 32),
		"IPSYNCER_DB_PATH":       filepath.Join(t.TempDir(), "app.db"),
	}
	get := func(key string) string { return values[key] }
	ctx := context.Background()
	bindError := errors.New("listen error")
	attempts := 0
	listen := func(network, addr string) (net.Listener, error) {
		attempts++
		if network != "tcp" || addr != "127.0.0.1:8080" {
			t.Fatalf("unexpected listen parameters %s %s", network, addr)
		}
		return nil, bindError
	}
	if err := run(ctx, get, listen); err == nil || attempts != 0 {
		t.Fatalf("opened HTTP without initial credentials: %v", err)
	}
	values["IPSYNCER_ADMIN_PASSWORD"] = "test-password"
	if err := run(ctx, get, listen); !errors.Is(err, bindError) || attempts != 1 {
		t.Fatalf("unexpected start: %v", err)
	}
	delete(values, "IPSYNCER_ADMIN_PASSWORD")
	if err := run(ctx, get, listen); !errors.Is(err, bindError) || attempts != 2 {
		t.Fatalf("restart required initial password: %v", err)
	}
	values["IPSYNCER_DB_PATH"] = t.TempDir()
	if err := run(ctx, get, listen); err == nil || attempts != 2 {
		t.Fatalf("http opened with invalid database: %v", err)
	}
}

type shutdownListener struct {
	fail error
}

func (l shutdownListener) Accept() (net.Conn, error) { return nil, l.fail }
func (l shutdownListener) Close() error              { return nil }
func (l shutdownListener) Addr() net.Addr            { return &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)} }

func TestRunStopsWorkerWhenHTTPServeFails(t *testing.T) {
	values := map[string]string{
		"IPSYNCER_PUBLIC_ORIGIN":  "https://panel.example",
		"IPSYNCER_JWT_SECRET":     strings.Repeat("x", 32),
		"IPSYNCER_ADMIN_PASSWORD": "test-password",
		"IPSYNCER_DB_PATH":        filepath.Join(t.TempDir(), "app.db"),
	}
	serveError := errors.New("HTTP listener interrupted")
	err := run(t.Context(), func(key string) string { return values[key] }, func(_, _ string) (net.Listener, error) {
		return shutdownListener{fail: serveError}, nil
	})
	if !errors.Is(err, serveError) {
		t.Fatalf("expected listener error, got %v", err)
	}
}

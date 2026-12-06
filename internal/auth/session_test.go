package auth

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestSessionClaimsAndExpiration(t *testing.T) {
	now := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	s := NewSessions(strings.Repeat("a", 32), true, func() time.Time { return now })
	cookie, err := s.Issue(42)
	if err != nil {
		t.Fatal(err)
	}
	if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteStrictMode ||
		cookie.Path != "/" || cookie.Domain != "" || cookie.MaxAge != 0 {
		t.Fatalf("unexpected session cookie attributes")
	}
	r := httptest.NewRequest(http.MethodGet, "/dashboard", nil)
	r.AddCookie(cookie)
	if id, err := s.UserID(r); err != nil || id != 42 {
		t.Fatalf("valid session: id=%d err=%v", id, err)
	}
	now = now.Add(time.Hour - time.Second)
	if _, err := s.UserID(r); err != nil {
		t.Fatalf("one second before expiry: %v", err)
	}
	now = now.Add(time.Second)
	if _, err := s.UserID(r); err == nil {
		t.Fatal("accepted a session at expiry")
	}
	clear := s.Clear()
	if clear.Name != cookie.Name || clear.Path != cookie.Path || clear.HttpOnly != cookie.HttpOnly ||
		clear.Secure != cookie.Secure || clear.SameSite != cookie.SameSite || clear.MaxAge >= 0 || clear.Value != "" {
		t.Fatal("logout cookie does not remove original cookie")
	}
}

func TestSessionRejectsInvalidTokens(t *testing.T) {
	now := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	s := NewSessions(strings.Repeat("a", 32), true, func() time.Time { return now })
	for _, tc := range []struct {
		name string
		edit func(*jwt.RegisteredClaims)
		sign jwt.SigningMethod
		key  any
	}{
		{"issuer", func(c *jwt.RegisteredClaims) { c.Issuer = "other" }, nil, nil},
		{"audience", func(c *jwt.RegisteredClaims) { c.Audience = jwt.ClaimStrings{"other"} }, nil, nil},
		{"missing subject", func(c *jwt.RegisteredClaims) { c.Subject = "" }, nil, nil},
		{"nonpositive subject", func(c *jwt.RegisteredClaims) { c.Subject = "0" }, nil, nil},
		{"missing expiration", func(c *jwt.RegisteredClaims) { c.ExpiresAt = nil }, nil, nil},
		{"missing issued at", func(c *jwt.RegisteredClaims) { c.IssuedAt = nil }, nil, nil},
		{"extended expiration", func(c *jwt.RegisteredClaims) { c.ExpiresAt = jwt.NewNumericDate(now.Add(2 * time.Hour)) }, nil, nil},
		{"wrong signature", nil, jwt.SigningMethodHS256, []byte(strings.Repeat("b", 32))},
		{"wrong algorithm", nil, jwt.SigningMethodHS512, s.key},
		{"no signature", nil, jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType},
	} {
		t.Run(tc.name, func(t *testing.T) {
			claims := jwt.RegisteredClaims{
				Issuer: issuer, Audience: jwt.ClaimStrings{audience}, Subject: "1",
				IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour)),
			}
			method, key := tc.sign, tc.key
			if tc.edit != nil {
				tc.edit(&claims)
				method, key = jwt.SigningMethodHS256, s.key
			}
			value, err := jwt.NewWithClaims(method, claims).SignedString(key)
			if err != nil {
				t.Fatal(err)
			}
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			r.AddCookie(&http.Cookie{Name: CookieName, Value: value})
			if _, err := s.UserID(r); err == nil {
				t.Fatal("invalid token accepted")
			}
		})
	}
}

func TestLimiterConcurrencyAndWindow(t *testing.T) {
	l := NewLimiter()
	now := time.Unix(0, 0)
	out := make(chan func(bool), 12)
	for range 12 {
		go func() {
			finish, _ := l.Start("same-peer", now)
			out <- finish
		}()
	}
	var allowed int
	for range 12 {
		if finish := <-out; finish != nil {
			finish(true)
			allowed++
		}
	}
	if allowed != 5 {
		t.Fatalf("allowed %d simultaneous attempts", allowed)
	}
	if finish, delay := l.Start("same-peer", now.Add(time.Second)); finish != nil || delay != 899*time.Second {
		t.Fatalf("incorrect cooldown: %v", delay)
	}
	finish, _ := l.Start("same-peer", now.Add(15*time.Minute))
	if finish == nil {
		t.Fatal("limit did not reset")
	}
	finish(false)
	for range 6 {
		finish, _ := l.Start("other-peer", now)
		if finish == nil {
			t.Fatal("successful attempts exhausted limit")
		}
		finish(false)
	}
}

func TestCredentialsDoNotTruncate(t *testing.T) {
	password := strings.Repeat("á", 36)
	hash, err := HashPassword(password)
	if err != nil || !VerifyPassword(hash, password) || VerifyPassword(hash, password+"x") {
		t.Fatalf("incorrect bcrypt treatment at 72 bytes: %v", err)
	}
	if _, err := HashPassword(password + "x"); err == nil {
		t.Fatal("accepted a password longer than 72 bytes")
	}
	if ValidCredentials(strings.Repeat("ñ", 129), password) || ValidCredentials("  ", password) {
		t.Fatal("invalid username accepted")
	}
}

package auth

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	CookieName = "ipsyncer_session"
	issuer     = "ipsyncer"
	audience   = "ipsyncer-web"
	duration   = time.Hour
)

type Sessions struct {
	key    []byte
	secure bool
	now    func() time.Time
}

func NewSessions(secret string, secure bool, now func() time.Time) *Sessions {
	return &Sessions{key: []byte(secret), secure: secure, now: now}
}

func (s *Sessions) Issue(userID int64) (*http.Cookie, error) {
	now := s.now()
	claims := jwt.RegisteredClaims{
		Subject: strconv.FormatInt(userID, 10), Issuer: issuer, Audience: jwt.ClaimStrings{audience},
		IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(duration)),
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.key)
	if err != nil {
		return nil, err
	}
	return s.cookie(token, 0), nil
}

func (s *Sessions) UserID(r *http.Request) (int64, error) {
	cookie, err := r.Cookie(CookieName)
	if err != nil {
		return 0, err
	}
	claims := &jwt.RegisteredClaims{}
	_, err = jwt.ParseWithClaims(cookie.Value, claims, func(_ *jwt.Token) (any, error) {
		return s.key, nil
	}, jwt.WithValidMethods([]string{"HS256"}), jwt.WithIssuer(issuer), jwt.WithAudience(audience),
		jwt.WithExpirationRequired(), jwt.WithIssuedAt(), jwt.WithTimeFunc(s.now))
	if err != nil {
		return 0, err
	}
	id, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil || id < 1 || claims.IssuedAt == nil || !claims.ExpiresAt.After(claims.IssuedAt.Time) ||
		claims.ExpiresAt.Sub(claims.IssuedAt.Time) > duration {
		return 0, errors.New("sesión inválida")
	}
	return id, nil
}

func (s *Sessions) Clear() *http.Cookie {
	return s.cookie("", -1)
}

func (s *Sessions) cookie(value string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name: CookieName, Value: value, Path: "/", MaxAge: maxAge,
		HttpOnly: true, Secure: s.secure, SameSite: http.SameSiteStrictMode,
	}
}

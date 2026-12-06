package web

import (
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"net/netip"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
)

func apiError(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, gin.H{"error": gin.H{"code": code, "message": message}})
}

func securityHeaders(c *gin.Context) {
	c.Header("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; connect-src 'self'; img-src 'self'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Referrer-Policy", "same-origin")
	c.Next()
}

func noStore(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	c.Next()
}

const lanRequestOrigin = "ipsyncer.lan-origin"

func lanAccess(port string) gin.HandlerFunc {
	suffix := ":" + port
	return func(c *gin.Context) {
		peer, err := netip.ParseAddrPort(c.Request.RemoteAddr)
		if err != nil || !localIPv4(peer.Addr().Unmap()) {
			c.AbortWithStatus(http.StatusForbidden)
			return
		}
		host, hasPort := strings.CutSuffix(c.Request.Host, suffix)
		ip, err := netip.ParseAddr(host)
		// A numeric Host prevents a DNS name from being rebound to the LAN.
		if err != nil || !localIPv4(ip) || (port != "80" && !hasPort) {
			c.AbortWithStatus(http.StatusForbidden)
			return
		}
		origin := "http://" + ip.String()
		if port != "80" {
			origin += suffix
		}
		c.Set(lanRequestOrigin, origin)
		c.Next()
	}
}

func localIPv4(ip netip.Addr) bool {
	return ip.Is4() && (ip.IsPrivate() || ip.IsLoopback())
}

func jsonPost(origin string) gin.HandlerFunc { return jsonPostLimit(origin, true) }

func jsonPostLimit(origin string, limited bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		received := c.GetHeader("Origin")
		if received == "" {
			if ref, err := url.Parse(c.GetHeader("Referer")); err == nil && ref.User == nil {
				received = ref.Scheme + "://" + ref.Host
			}
		}
		expected := origin
		if expected == "" {
			expected = c.GetString(lanRequestOrigin)
		}
		if expected == "" || received != expected {
			apiError(c, http.StatusForbidden, "invalid_origin", "Origen de solicitud no permitido.")
			return
		}
		media, _, err := mime.ParseMediaType(c.GetHeader("Content-Type"))
		if err != nil || media != "application/json" {
			apiError(c, http.StatusBadRequest, "invalid_request", "Se esperaba una solicitud JSON.")
			return
		}
		if limited {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
		}
		c.Next()
	}
}

func readJSON(c *gin.Context, dst any) bool {
	decoder := json.NewDecoder(c.Request.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil || decoder.Decode(new(any)) != io.EOF {
		apiError(c, http.StatusBadRequest, "invalid_request", "Solicitud JSON no válida.")
		return false
	}
	return true
}

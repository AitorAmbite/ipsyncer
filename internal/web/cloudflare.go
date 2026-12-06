package web

import (
	"context"
	"database/sql"
	"errors"
	"github.com/AitorAmbite/ipsyncer/internal/cloudflare"
	"github.com/AitorAmbite/ipsyncer/internal/store"
	"github.com/gin-gonic/gin"
	"time"
)

type cfRequest struct {
	cloudflare.Credential
	IDs     []string `json:"zone_ids"`
	Version *int64   `json:"expected_version"`
}

func (s *server) cfPage(c *gin.Context) { c.HTML(200, "cloudflare.html", gin.H{"Title": "Cloudflare"}) }
func (s *server) cfAvailable(c *gin.Context) bool {
	if len(s.cfKey) != 32 {
		apiError(c, 503, "configuration_unavailable", "Configura la clave de cifrado de Cloudflare en el servidor.")
		return false
	}
	return true
}
func (s *server) cfError(c *gin.Context, err error) {
	if errors.Is(err, store.ErrConflict) {
		apiError(c, 409, "conflict", "La configuración cambió. Recarga antes de reintentar.")
	} else if errors.Is(err, store.ErrProtection) {
		apiError(c, 503, "configuration_unavailable", "No se pudo proteger la configuración.")
	} else {
		apiError(c, 503, "unavailable", "No se pudo consultar o guardar la configuración.")
	}
}
func (s *server) cfData(c *gin.Context) {
	if !s.cfAvailable(c) {
		return
	}
	cfg, err := store.LoadCloudflare(c.Request.Context(), s.db)
	if errors.Is(err, sql.ErrNoRows) {
		c.JSON(200, gin.H{"configured": false, "version": 0, "zones": []cloudflare.Zone{}})
		return
	}
	if err != nil {
		s.cfError(c, err)
		return
	}
	if _, err = cfg.Token(s.cfKey); err != nil {
		s.cfError(c, err)
		return
	}
	c.JSON(200, gin.H{"configured": true, "version": cfg.Version, "token_kind": cfg.Kind, "account_id": cfg.Account, "zones": cfg.Zones, "validation": cfg.Validation})
}
func (s *server) cfAcquire(c *gin.Context) bool {
	if s.cfBusy == nil {
		return true
	}
	select {
	case s.cfBusy <- struct{}{}:
		return true
	default:
		apiError(c, 429, "busy", "Una comprobación está en curso. Reintenta al terminar.")
		return false
	}
}
func (s *server) cfRelease() {
	if s.cfBusy != nil {
		<-s.cfBusy
	}
}
func (s *server) cfPost(c *gin.Context) {
	if !s.cfAcquire(c) {
		return
	}
	defer s.cfRelease()
	if !s.cfAvailable(c) {
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 28*time.Second)
	defer cancel()
	c.Request = c.Request.WithContext(ctx)
	req, decodeErr := decodeCF(ctx, c.Request.Body)
	if decodeErr != nil {
		apiError(c, 400, "invalid_request", "Solicitud JSON no válida.")
		return
	}
	if !req.Credential.Valid() {
		apiError(c, 400, "invalid_request", "Introduce un token válido y el tipo y cuenta correspondientes.")
		return
	}
	if c.FullPath() == "/api/cloudflare/zones" {
		zones, r := s.cf.Discover(ctx, req.Credential)
		c.JSON(200, gin.H{"zones": zones, "partial": r.Partial, "checks": r.Checks})
		return
	}
	if req.Version == nil || *req.Version < 0 || len(req.IDs) == 0 {
		apiError(c, 400, "invalid_request", "Selecciona al menos una zona y recarga la versión.")
		return
	}
	seen := map[string]bool{}
	for _, id := range req.IDs {
		if !cloudflare.ValidID(id) || seen[id] {
			apiError(c, 400, "invalid_request", "Zonas no válidas o repetidas.")
			return
		}
		seen[id] = true
	}
	old, err := store.LoadCloudflare(ctx, s.db)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		s.cfError(c, err)
		return
	}
	if old.Version != *req.Version {
		s.cfError(c, store.ErrConflict)
		return
	}
	if old.Version > 0 {
		if _, err = old.Token(s.cfKey); err != nil {
			s.cfError(c, err)
			return
		}
	}
	zones, r := s.cf.Validate(ctx, req.Credential, req.IDs)
	saved := false
	if r.Savable() {
		err = store.SaveCloudflare(ctx, s.db, s.cfKey, req.Credential, zones, r, *req.Version)
		if err != nil {
			s.cfError(c, err)
			return
		}
		saved = true
	}
	c.JSON(200, gin.H{"saved": saved, "validation": r})
}
func (s *server) cfRevalidate(c *gin.Context) {
	if !s.cfAcquire(c) {
		return
	}
	defer s.cfRelease()
	if !s.cfAvailable(c) {
		return
	}
	var req struct {
		Version *int64 `json:"expected_version"`
	}
	if !readJSON(c, &req) {
		return
	}
	if req.Version == nil {
		apiError(c, 400, "invalid_request", "Falta la versión.")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 28*time.Second)
	defer cancel()
	cfg, err := store.LoadCloudflare(ctx, s.db)
	if errors.Is(err, sql.ErrNoRows) {
		apiError(c, 409, "not_configured", "No hay token guardado.")
		return
	}
	if err != nil {
		s.cfError(c, err)
		return
	}
	if cfg.Version != *req.Version {
		s.cfError(c, store.ErrConflict)
		return
	}
	token, err := cfg.Token(s.cfKey)
	if err != nil {
		s.cfError(c, err)
		return
	}
	ids := []string{}
	for _, z := range cfg.Zones {
		ids = append(ids, z.ID)
	}
	_, r := s.cf.Validate(ctx, cloudflare.Credential{Token: token, Kind: cfg.Kind, Account: cfg.Account}, ids)
	r.Scope = "stored"
	r.Version = cfg.Version + 1
	if err = store.UpdateCloudflareValidation(ctx, s.db, r, cfg.Version); err != nil {
		s.cfError(c, err)
		return
	}
	c.JSON(200, gin.H{"validation": r})
}

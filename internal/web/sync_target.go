package web

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/AitorAmbite/ipsyncer/internal/cloudflare"
	"github.com/AitorAmbite/ipsyncer/internal/store"
	"github.com/AitorAmbite/ipsyncer/internal/syncer"
)

func (s *server) dnsRecords(c *gin.Context) {
	zone := c.Query("zone_id")
	query := strings.TrimSpace(c.Query("q"))
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 || !cloudflare.ValidID(zone) || len(query) > 255 {
		apiError(c, http.StatusBadRequest, "invalid_request", "La zona, la búsqueda o la página no son válidas.")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 25*time.Second)
	defer cancel()
	records, pages, err := s.sync.Records(ctx, zone, query, page)
	if err != nil {
		syncError(c, err)
		return
	}
	type dnsRow struct {
		cloudflare.DNSRecord
		ZoneID string `json:"zone_id"`
	}
	rows := make([]dnsRow, 0, len(records))
	for _, record := range records {
		rows = append(rows, dnsRow{DNSRecord: record, ZoneID: zone})
	}
	c.JSON(http.StatusOK, gin.H{"records": rows, "page": page, "total_pages": pages})
}

func (s *server) saveTarget(c *gin.Context) {
	var req struct {
		Target json.RawMessage `json:"target"`
	}
	if !readJSON(c, &req) {
		return
	}
	var fromUser *struct {
		ZoneID       string `json:"zone_id"`
		RecordID     string `json:"record_id"`
		ExpectedName string `json:"expected_name"`
	}
	decoder := json.NewDecoder(bytes.NewReader(req.Target))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&fromUser); err != nil {
		apiError(c, http.StatusBadRequest, "invalid_request", "El destino no es válido.")
		return
	}
	var target *store.Target
	if fromUser != nil {
		if !cloudflare.ValidID(fromUser.ZoneID) || !cloudflare.ValidID(fromUser.RecordID) ||
			strings.TrimSpace(fromUser.ExpectedName) == "" || len(fromUser.ExpectedName) > 255 {
			apiError(c, http.StatusBadRequest, "invalid_request", "La zona o el registro no son válidos.")
			return
		}
		target = &store.Target{ZoneID: fromUser.ZoneID, RecordID: fromUser.RecordID, Name: fromUser.ExpectedName}
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 28*time.Second)
	defer cancel()
	target, err := s.sync.SetTarget(ctx, target)
	if err != nil {
		syncError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"target": target})
}

func (s *server) syncNow(c *gin.Context) {
	var req struct {
		ZoneID   string `json:"zone_id"`
		RecordID string `json:"record_id"`
		Revision int64  `json:"target_revision"`
	}
	if !readJSON(c, &req) {
		return
	}
	if !cloudflare.ValidID(req.ZoneID) || !cloudflare.ValidID(req.RecordID) || req.Revision <= 0 {
		apiError(c, http.StatusBadRequest, "invalid_request", "El destino o su revisión no son válidos.")
		return
	}
	if err := s.sync.RequestSync(c.Request.Context(), req.ZoneID, req.RecordID, req.Revision); err != nil {
		syncError(c, err)
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"accepted": true})
}

func syncError(c *gin.Context, err error) {
	var provider *cloudflare.APIError
	switch {
	case errors.Is(err, syncer.ErrNotConfigured):
		apiError(c, http.StatusConflict, "not_configured", "Configura primero la integración de Cloudflare.")
	case errors.Is(err, syncer.ErrNoSyncTarget):
		apiError(c, http.StatusConflict, "target_required", "Elige un registro A para sincronizar.")
	case errors.Is(err, syncer.ErrZoneOutOfScope):
		apiError(c, http.StatusConflict, "zone_out_of_scope", "La zona ya no está seleccionada en Cloudflare.")
	case errors.Is(err, store.ErrConflict):
		apiError(c, http.StatusConflict, "conflict", "La configuración cambió. Recarga antes de reintentar.")
	case errors.Is(err, cloudflare.ErrInvalidRecord):
		apiError(c, http.StatusConflict, "target_unavailable", "El registro A seleccionado ya no está disponible.")
	case errors.Is(err, syncer.ErrInvalidInterval):
		apiError(c, http.StatusBadRequest, "invalid_request", "Indica un intervalo válido en minutos enteros positivos.")
	case errors.As(err, &provider):
		switch provider.Status {
		case http.StatusNotFound:
			apiError(c, http.StatusConflict, "target_unavailable", "El registro o la zona ya no están disponibles.")
		case http.StatusUnauthorized, http.StatusForbidden:
			apiError(c, http.StatusForbidden, "cloudflare_access_denied", "Cloudflare rechazó el acceso. Revisa el token y su alcance.")
		case http.StatusTooManyRequests:
			if provider.RetryAfter.After(time.Now()) {
				c.Header("Retry-After", provider.RetryAfter.UTC().Format(http.TimeFormat))
			}
			apiError(c, http.StatusTooManyRequests, "rate_limited", "Cloudflare limitó las solicitudes. Reintenta más tarde.")
		default:
			apiError(c, http.StatusServiceUnavailable, "unavailable", "No se pudo completar la consulta a Cloudflare.")
		}
	default:
		apiError(c, http.StatusServiceUnavailable, "unavailable", "No se pudo completar la operación de sincronización.")
	}
}

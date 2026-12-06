package web

import (
	"context"
	"github.com/AitorAmbite/ipsyncer/internal/cloudflare"
	"github.com/AitorAmbite/ipsyncer/internal/store"
	"github.com/gin-gonic/gin"
	"net/http"
	"strings"
	"time"
)

type targetMutation struct {
	ZoneID             string `json:"zone_id"`
	RecordID           string `json:"record_id"`
	ExpectedName       string `json:"expected_name,omitempty"`
	CollectionRevision *int64 `json:"collection_revision,omitempty"`
	TargetRevision     int64  `json:"target_revision,omitempty"`
}

func (s *server) addWatchedTarget(c *gin.Context) {
	var req targetMutation
	if !readJSON(c, &req) {
		return
	}
	if !cloudflare.ValidID(req.ZoneID) || !cloudflare.ValidID(req.RecordID) || strings.TrimSpace(req.ExpectedName) == "" || len(req.ExpectedName) > 255 || req.CollectionRevision == nil || *req.CollectionRevision < 0 || req.TargetRevision < 0 {
		apiError(c, 400, "invalid_request", "El destino o la revisión no son válidos.")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 28*time.Second)
	defer cancel()
	target, revision, err := s.sync.AddTarget(ctx, store.Target{ZoneID: req.ZoneID, RecordID: req.RecordID, Name: req.ExpectedName}, *req.CollectionRevision, req.TargetRevision)
	if err != nil {
		syncError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"target": target, "collection_revision": revision})
}
func (s *server) removeWatchedTarget(c *gin.Context) {
	var req struct {
		ZoneID         string `json:"zone_id"`
		RecordID       string `json:"record_id"`
		TargetRevision int64  `json:"target_revision"`
	}
	if !readJSON(c, &req) {
		return
	}
	if !cloudflare.ValidID(req.ZoneID) || !cloudflare.ValidID(req.RecordID) || req.TargetRevision <= 0 {
		apiError(c, 400, "invalid_request", "El destino o la revisión no son válidos.")
		return
	}
	revision, err := s.sync.RemoveTarget(c.Request.Context(), store.Target{ZoneID: req.ZoneID, RecordID: req.RecordID}, req.TargetRevision)
	if err != nil {
		syncError(c, err)
		return
	}
	c.JSON(200, gin.H{"removed": true, "collection_revision": revision})
}

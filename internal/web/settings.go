package web

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/AitorAmbite/ipsyncer/internal/store"
)

func (s *server) settingsPage(c *gin.Context) {
	c.HTML(http.StatusOK, "settings.html", gin.H{"Title": "Ajustes", "MaxInterval": store.MaxIntervalMinutes})
}

func (s *server) settingsData(c *gin.Context) {
	cfg, err := store.LoadSyncConfig(c.Request.Context(), s.db)
	if err != nil {
		syncError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"interval_minutes": cfg.IntervalMinutes})
}

func (s *server) saveSettings(c *gin.Context) {
	var req struct {
		Minutes int64 `json:"interval_minutes"`
	}
	if !readJSON(c, &req) {
		return
	}
	if err := s.sync.SetInterval(c.Request.Context(), req.Minutes); err != nil {
		syncError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"interval_minutes": req.Minutes})
}

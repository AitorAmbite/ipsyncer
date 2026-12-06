package web

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (s *server) dashboardPage(c *gin.Context) {
	c.HTML(http.StatusOK, "dashboard.html", gin.H{
		"Title":   "Registros DNS",
		"IP":      gin.H{"ID": "public-ip", "Label": "IP pública de casa", "Mono": true},
		"Watched": gin.H{"ID": "watched", "Label": "Registros vigilados"},
		"Synced":  gin.H{"ID": "synced", "Label": "Sincronizados"},
		"Pending": gin.H{"ID": "pending", "Label": "Pendientes de comprobación"},
	})
}

func (s *server) dashboardData(c *gin.Context) {
	data, err := s.load(c.Request.Context())
	if err == nil {
		err = s.loadSyncDashboard(c.Request.Context(), &data)
	}
	if err != nil {
		apiError(c, http.StatusServiceUnavailable, "unavailable", "No se pudieron consultar los registros DNS.")
		return
	}
	if data.Records == nil {
		data.Records = []Record{}
	}
	c.JSON(http.StatusOK, data)
}

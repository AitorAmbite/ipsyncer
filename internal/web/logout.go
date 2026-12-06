package web

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (s *server) logout(c *gin.Context) {
	var input *struct{}
	if !readJSON(c, &input) {
		return
	}
	if input == nil {
		apiError(c, http.StatusBadRequest, "invalid_request", "Solicitud JSON no válida.")
		return
	}
	http.SetCookie(c.Writer, s.sessions.Clear())
	c.Status(http.StatusNoContent)
}

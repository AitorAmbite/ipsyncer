package web

import (
	"database/sql"
	"errors"
	"math"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/AitorAmbite/ipsyncer/internal/auth"
	"github.com/AitorAmbite/ipsyncer/internal/store"
)

func (s *server) loginPage(c *gin.Context) {
	if ok, _ := s.signedIn(c.Request); ok {
		c.Redirect(http.StatusSeeOther, "/dashboard")
		return
	}
	c.HTML(http.StatusOK, "login.html", gin.H{"Title": "Iniciar sesión", "SessionNotice": c.Query("reason") == "session"})
}

func (s *server) login(c *gin.Context) {
	var input struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if !readJSON(c, &input) {
		return
	}
	if !auth.ValidCredentials(input.Username, input.Password) {
		apiError(c, http.StatusBadRequest, "invalid_credentials_input", "Introduce un usuario y una contraseña válidos.")
		return
	}
	finish, retry := s.limiter.Start(c.ClientIP(), s.now())
	if finish == nil {
		c.Header("Retry-After", strconv.Itoa(int(math.Ceil(retry.Seconds()))))
		apiError(c, http.StatusTooManyRequests, "too_many_attempts", "Demasiados intentos. Vuelve a intentarlo más tarde.")
		return
	}
	failed := false
	defer func() { finish(failed) }()
	user, err := store.FindUser(c.Request.Context(), s.db, input.Username)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		apiError(c, http.StatusServiceUnavailable, "unavailable", "No se pudo iniciar sesión. Inténtalo de nuevo.")
		return
	}
	if !auth.VerifyPassword(user.Hash, input.Password) {
		failed = true
		apiError(c, http.StatusUnauthorized, "invalid_credentials", "Usuario o contraseña incorrectos.")
		return
	}
	cookie, err := s.sessions.Issue(user.ID)
	if err != nil {
		apiError(c, http.StatusServiceUnavailable, "unavailable", "No se pudo iniciar sesión. Inténtalo de nuevo.")
		return
	}
	http.SetCookie(c.Writer, cookie)
	c.JSON(http.StatusOK, gin.H{"redirect": "/dashboard"})
}

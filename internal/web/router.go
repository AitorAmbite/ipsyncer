package web

import (
	"context"
	"database/sql"
	"html/template"
	"io/fs"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/AitorAmbite/ipsyncer/internal/auth"
	"github.com/AitorAmbite/ipsyncer/internal/cloudflare"
	"github.com/AitorAmbite/ipsyncer/internal/config"
	"github.com/AitorAmbite/ipsyncer/internal/store"
	assets "github.com/AitorAmbite/ipsyncer/web"
)

type server struct {
	cfBusy   chan struct{}
	cf       *cloudflare.Client
	cfKey    []byte
	db       *sql.DB
	sessions *auth.Sessions
	limiter  *auth.Limiter
	now      func() time.Time
	load     func(context.Context) (Dashboard, error)
}

func New(c config.Config, db *sql.DB) http.Handler {
	return newRouter(c, db, time.Now, emptyDashboard)
}

func newRouter(c config.Config, db *sql.DB, now func() time.Time, load func(context.Context) (Dashboard, error), clients ...*cloudflare.Client) *gin.Engine {
	s := &server{cfBusy: make(chan struct{}, 1), cf: cloudflare.New(), cfKey: c.CloudflareKey, db: db, sessions: auth.NewSessions(c.JWTSecret, c.Secure, now), limiter: auth.NewLimiter(), now: now, load: load}
	if len(clients) > 0 {
		s.cf = clients[0]
	}
	r := gin.New()
	r.Use(securityHeaders)
	// Avoid echoing raw requests or credentials on panic.
	r.Use(gin.CustomRecoveryWithWriter(nil, func(c *gin.Context, _ any) {
		c.AbortWithStatus(http.StatusInternalServerError)
	}))
	var trusted []string
	if c.TrustedProxyIP != "" {
		trusted = []string{c.TrustedProxyIP}
	}
	// Only the explicitly configured peer may supply the client address.
	r.RemoteIPHeaders = []string{"X-Forwarded-For"}
	if err := r.SetTrustedProxies(trusted); err != nil {
		panic(err)
	}
	r.SetHTMLTemplate(template.Must(template.ParseFS(assets.Files, "templates/*.html")))
	static, err := fs.Sub(assets.Files, "static")
	if err != nil {
		panic(err)
	}
	for _, name := range []string{"app.css", "login.js", "dashboard.js", "cloudflare.js"} {
		r.StaticFileFS("/static/"+name, name, http.FS(static))
	}
	r.Use(noStore)
	r.GET("/", s.home)
	r.GET("/login", s.loginPage)
	r.GET("/dashboard", s.requireSession(false), s.dashboardPage)
	r.GET("/api/dashboard", s.requireSession(true), s.dashboardData)
	r.POST("/api/login", jsonPost(c.Origin), s.login)
	r.POST("/api/logout", jsonPost(c.Origin), s.logout)
	r.GET("/settings/cloudflare", s.requireSession(false), s.cfPage)
	r.GET("/api/cloudflare", s.requireSession(true), s.cfData)
	r.POST("/api/cloudflare/zones", s.requireSession(true), jsonPost(c.Origin), s.cfPost)
	r.POST("/api/cloudflare/configure", s.requireSession(true), jsonPostLimit(c.Origin, false), s.cfPost)
	r.POST("/api/cloudflare/revalidate", s.requireSession(true), jsonPost(c.Origin), s.cfRevalidate)
	return r
}

func (s *server) signedIn(r *http.Request) (bool, error) {
	return s.sessions.Check(r, func(ctx context.Context, id int64) (bool, error) {
		return store.UserExists(ctx, s.db, id)
	})
}

func (s *server) requireSession(api bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		ok, err := s.signedIn(c.Request)
		switch {
		case err != nil && api:
			apiError(c, http.StatusServiceUnavailable, "unavailable", "No se pudo consultar la sesión.")
		case err != nil:
			c.AbortWithStatus(http.StatusServiceUnavailable)
		case !ok && api:
			apiError(c, http.StatusUnauthorized, "unauthorized", "Inicia sesión para continuar.")
		case !ok:
			c.Abort()
			c.Redirect(http.StatusSeeOther, "/login?reason=session")
		default:
			c.Next()
		}
	}
}

func (s *server) home(c *gin.Context) {
	if ok, _ := s.signedIn(c.Request); ok {
		c.Redirect(http.StatusSeeOther, "/dashboard")
		return
	}
	c.Redirect(http.StatusSeeOther, "/login")
}

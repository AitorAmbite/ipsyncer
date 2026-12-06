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
	"github.com/AitorAmbite/ipsyncer/internal/syncer"
	assets "github.com/AitorAmbite/ipsyncer/web"
)

type server struct {
	cfBusy   chan struct{}
	cf       *cloudflare.Client
	cfKey    []byte
	sync     *syncer.Service
	db       *sql.DB
	sessions *auth.Sessions
	limiter  *auth.Limiter
	now      func() time.Time
	load     func(context.Context) (Dashboard, error)
}

func New(c config.Config, db *sql.DB, client *cloudflare.Client, sync *syncer.Service) http.Handler {
	return routes(c, db, time.Now, emptyDashboard, client, sync)
}

func newRouter(c config.Config, db *sql.DB, now func() time.Time, load func(context.Context) (Dashboard, error), clients ...*cloudflare.Client) *gin.Engine {
	client := cloudflare.New()
	if len(clients) > 0 {
		client = clients[0]
	}
	return routes(c, db, now, load, client, syncer.New(db, client, c.CloudflareKey))
}

func routes(c config.Config, db *sql.DB, now func() time.Time, load func(context.Context) (Dashboard, error), client *cloudflare.Client, sync *syncer.Service) *gin.Engine {
	s := &server{
		cfBusy: make(chan struct{}, 1), cf: client, cfKey: c.CloudflareKey, sync: sync, db: db,
		sessions: auth.NewSessions(c.JWTSecret, c.Secure, now), limiter: auth.NewLimiter(), now: now, load: load,
	}
	r := gin.New()
	r.Use(securityHeaders)
	// Avoid echoing raw requests or credentials on panic.
	r.Use(gin.CustomRecoveryWithWriter(nil, func(c *gin.Context, _ any) {
		c.AbortWithStatus(http.StatusInternalServerError)
	}))
	if c.LANPort != "" {
		r.Use(lanAccess(c.LANPort))
	}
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
	for _, name := range []string{"app.css", "login.js", "panel.js", "dashboard.js", "cloudflare.js", "settings.js"} {
		r.StaticFileFS("/static/"+name, name, http.FS(static))
	}
	r.Use(noStore)
	r.GET("/", s.home)
	r.GET("/login", s.loginPage)
	r.GET("/dashboard", s.requireSession(false), s.dashboardPage)
	r.GET("/api/dashboard", s.requireSession(true), s.dashboardData)
	r.GET("/api/dashboard/records", s.requireSession(true), s.dnsRecords)
	r.POST("/api/dashboard/target", s.requireSession(true), jsonPost(c.Origin), func(c *gin.Context) {
		apiError(c, http.StatusGone, "endpoint_retired", "Recarga el panel para gestionar destinos individualmente.")
	})
	r.POST("/api/dashboard/targets/add", s.requireSession(true), jsonPost(c.Origin), s.addWatchedTarget)
	r.POST("/api/dashboard/targets/remove", s.requireSession(true), jsonPost(c.Origin), s.removeWatchedTarget)
	r.POST("/api/dashboard/sync", s.requireSession(true), jsonPost(c.Origin), s.syncNow)
	r.GET("/settings", s.requireSession(false), s.settingsPage)
	r.GET("/api/settings", s.requireSession(true), s.settingsData)
	r.POST("/api/settings", s.requireSession(true), jsonPost(c.Origin), s.saveSettings)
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

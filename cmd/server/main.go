// @title           Golang Svelte Scaffold API
// @version         1.0
// @description     REST API for the golang-svelte-scaffold backend. Authentication is
// @description     outsourced to Aware (ADR 005); protected routes ride the First-Party
// @description     Session cookie, so there is no Bearer scheme.
// @host            localhost:8080
// @BasePath        /api/v1

package main

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/bmatei/libgo/awareauth"
	"github.com/bmatei/libgo/db"
	"github.com/bmatei/libgo/observability"
	"github.com/bmatei/libgo/observability/logs"
	"github.com/bmatei/libgo/observability/metrics"
	"github.com/bmatei/libgo/server"
	"github.com/ilyakaznacheev/cleanenv"
	"github.com/julienschmidt/httprouter"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/rs/zerolog/log"
	httpSwagger "github.com/swaggo/http-swagger/v2"

	_ "golang-svelte-scaffold/docs"
	"golang-svelte-scaffold/pkg/hello"
	"golang-svelte-scaffold/pkg/profile"
)

type Config struct {
	Database db.Config        `yaml:"database"`
	LogLevel string           `env:"LOG_LEVEL" env-default:"trace"`
	Http     server.Config    `yaml:"http"`
	Aware    awareauth.Config `yaml:"aware"`
}

func newConfig(path string) *Config {
	var cfg Config
	if err := cleanenv.ReadConfig(path, &cfg); err != nil {
		log.Error().Err(err).Str("path", path).Str("event", "config.read").Msg("Failed to read config")
		return nil
	}
	return &cfg
}

func main() {
	cfgPath := ".env"
	if len(os.Args) > 1 {
		cfgPath = os.Args[1]
	}

	cfg := newConfig(cfgPath)
	if cfg == nil {
		os.Exit(1)
	}

	log.Info().Any("config", cfg).Msg("Using config")

	dbPool, err := db.NewPostgresPool(cfg.Database.URL)
	if err != nil {
		log.Error().Err(err).Msg("Failed to connect to postgres")
		os.Exit(1)
	}

	if err = db.RunPostgresMigrations(context.Background(), dbPool); err != nil {
		log.Error().Err(err).Msg("Failed to run migrations")
		return
	}

	awareService := awareauth.New(cfg.Aware)

	profileService := profile.New(profile.NewStore(dbPool))

	router := httprouter.New()

	public := observability.ObservableEndpoint

	session := func(metricsPath string, h httprouter.Handle) httprouter.Handle {
		return logs.LogRequest(metrics.PrometheusMiddleware(
			metricsPath, awareauth.RequireSession(awareService, h),
		))
	}

	router.Handler(http.MethodGet, "/swagger/*filepath", httpSwagger.Handler(
		httpSwagger.URL("/swagger/doc.json"),
	))

	router.GET("/api/v1/health", server.Health())

	router.GET("/login", public("/login", awareauth.Login(awareService)))
	router.GET("/callback", public("/callback", awareauth.Callback(awareService, profileService)))
	router.POST("/refresh", public("/refresh", awareauth.Refresh(awareService)))
	router.GET("/api/me", public("/api/me", awareauth.Me(awareService)))
	router.GET("/logout", public("/logout", awareauth.Logout(awareService)))

	router.GET("/api/sessions", session("/api/sessions", awareauth.Sessions(awareService)))
	router.DELETE("/api/sessions/:familyId", session("/api/sessions/family", awareauth.RevokeSession(awareService)))
	router.DELETE("/api/sessions", session("/api/sessions", awareauth.RevokeOtherSessions(awareService)))

	router.GET("/api/account", session("/api/account", awareauth.Account(awareService)))
	router.PUT("/api/account", session("/api/account", awareauth.SetAccount(awareService)))
	router.PUT("/api/account/password", session("/api/account/password", awareauth.ChangePassword(awareService)))
	router.DELETE("/api/account", session("/api/account", awareauth.DeleteAccount(awareService, profileService)))

	router.GET("/api/v1/hello", session("/api/v1/hello", hello.Hello()))
	router.GET("/api/v1/profile", session("/api/v1/profile", profile.Get(profileService)))

	router.GET("/metrics", server.FromStdlib(promhttp.Handler()))

	frontendPath := "./frontend/build"
	fileServer := http.FileServer(http.Dir(frontendPath))
	router.ServeFiles("/static/*filepath", http.Dir(frontendPath+"/static"))

	router.NotFound = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := filepath.Join(frontendPath, filepath.Clean(r.URL.Path))
		info, statErr := os.Stat(path)

		if statErr == nil && !info.IsDir() {
			fileServer.ServeHTTP(w, r)
			return
		}

		if strings.Contains(r.URL.Path, ".") {
			http.NotFound(w, r)
			return
		}

		http.ServeFile(w, r, frontendPath+"/app.html")
	})

	log.Info().Msg("Starting")
	server.RunServer(&cfg.Http, router)
}

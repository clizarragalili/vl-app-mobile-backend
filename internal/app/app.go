package app

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"github.com/viajeslili/vlapp/internal/common/database"
	"github.com/viajeslili/vlapp/internal/common/email"
	"github.com/viajeslili/vlapp/internal/common/middleware"
	"github.com/viajeslili/vlapp/internal/common/module"
	"github.com/viajeslili/vlapp/internal/common/redis"
	"github.com/viajeslili/vlapp/internal/common/session"
	"github.com/viajeslili/vlapp/internal/common/storage"
	"github.com/viajeslili/vlapp/internal/config"
	"github.com/viajeslili/vlapp/internal/modules/auth"
	"github.com/viajeslili/vlapp/internal/modules/booking"
	"github.com/viajeslili/vlapp/internal/modules/catalog"
	"github.com/viajeslili/vlapp/internal/modules/health"
	"github.com/viajeslili/vlapp/internal/modules/packages"
	"github.com/viajeslili/vlapp/internal/modules/payment"
	"github.com/viajeslili/vlapp/internal/modules/user"
	"github.com/viajeslili/vlapp/internal/modules/userprofile"
)

// App es el módulo raíz (equivalente a AppModule en NestJS).
type App struct {
	cfg      *config.Config
	db       *database.Pool
	redis    *redis.Client
	engine   *gin.Engine
	modules  []module.Module
}

func New(cfg *config.Config) (*App, error) {
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	db, err := database.New(cfg)
	if err != nil {
		return nil, fmt.Errorf("inicializar base de datos: %w", err)
	}
	slog.Info("conectado a PostgreSQL", "dsn", cfg.RedactedDSN())

	if err := db.Migrate(context.Background()); err != nil {
		db.Close()
		return nil, fmt.Errorf("ejecutar migraciones: %w", err)
	}

	redisClient, err := redis.New(cfg)
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("inicializar Redis: %w", err)
	}
	if redisClient.Enabled() {
		slog.Info("conectado a Redis", "addr", redisClient.Addr())
	} else {
		slog.Info("Redis deshabilitado")
	}

	engine := gin.New()
	engine.Use(middleware.Recovery())
	engine.Use(middleware.Logger())

	if cfg.Metrics.Enabled {
		engine.Use(middleware.Prometheus())
	}

	app := &App{
		cfg:    cfg,
		db:     db,
		redis:  redisClient,
		engine: engine,
	}

	sessionStore := session.NewStore(redisClient, cfg.Session)
	emailSender := email.NewSender(cfg.Email)
	emailVerification := email.NewVerification(redisClient, emailSender, cfg.Email)

	objectStore, err := storage.NewStore(cfg.Storage)
	if err != nil {
		db.Close()
		redisClient.Close()
		return nil, fmt.Errorf("inicializar almacenamiento: %w", err)
	}

	app.modules = []module.Module{
		health.NewModule(db, redisClient),
		catalog.NewModule(db),
		auth.NewModule(db, sessionStore, cfg.Session),
		user.NewModule(db, sessionStore, emailVerification),
		userprofile.NewModule(db),
		packages.NewModule(db, objectStore),
		booking.NewModule(db),
		payment.NewModule(db),
	}

	app.registerGlobalRoutes()
	app.registerModules()

	return app, nil
}

func (a *App) registerGlobalRoutes() {
	a.engine.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"name":    a.cfg.AppName,
			"version": "1.0.0",
			"docs":    "/swagger/index.html",
		})
	})

	if a.cfg.Metrics.Enabled {
		a.engine.GET("/metrics", gin.WrapH(promhttp.Handler()))
	}

	a.engine.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
}

func (a *App) registerModules() {
	api := a.engine.Group("")
	for _, mod := range a.modules {
		mod.RegisterRoutes(api)
		slog.Info("módulo registrado", "name", mod.Name())
	}
}

func (a *App) Run() error {
	addr := fmt.Sprintf(":%d", a.cfg.AppPort)
	slog.Info("servidor iniciado", "addr", addr, "env", a.cfg.AppEnv)
	return a.engine.Run(addr)
}

func (a *App) Shutdown() {
	if a.redis != nil {
		a.redis.Close()
	}
	a.db.Close()
	slog.Info("aplicación detenida")
}

package main

import (
	"log/slog"
	"os"

	"github.com/viajeslili/vlapp/internal/app"
	"github.com/viajeslili/vlapp/internal/config"

	_ "github.com/viajeslili/vlapp/docs"
)

// @title           VLApp API
// @version         1.0
// @description     API backend con Go + Gin, PostgreSQL, Prometheus y Swagger.
// @termsOfService  http://swagger.io/terms/

// @contact.name   Viajes Lili
// @contact.email  dev@viajeslili.com

// @license.name  MIT
// @license.url   https://opensource.org/licenses/MIT

// @host      localhost:8080
// @BasePath  /api/v1

// @schemes   http https
func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	cfg, err := config.Load()
	if err != nil {
		slog.Error("error cargando configuración", "error", err)
		os.Exit(1)
	}

	application, err := app.New(cfg)
	if err != nil {
		slog.Error("error iniciando aplicación", "error", err)
		os.Exit(1)
	}
	defer application.Shutdown()

	if err := application.Run(); err != nil {
		slog.Error("error ejecutando servidor", "error", err)
		os.Exit(1)
	}
}

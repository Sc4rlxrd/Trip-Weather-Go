package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/auth"
	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/client/openmeteo"
	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/config"
	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/handler"
	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/repository"
	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/service"
)

func main() {
	if err := run(); err != nil {
		slog.Error("encerrando com erro", "err", err)
		os.Exit(1)
	}
}

func run() error {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	gin.SetMode(gin.ReleaseMode)

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(cfg.DBPath), 0o750); err != nil {
		return err
	}
	db, err := repository.Open(cfg.DBPath)
	if err != nil {
		return err
	}
	defer db.Close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := repository.Migrate(ctx, db); err != nil {
		return err
	}

	// Composition root
	weather := openmeteo.New(&http.Client{Timeout: 10 * time.Second},
		openmeteo.DefaultGeocodingURL, openmeteo.DefaultForecastURL)
	tokens := auth.NewTokenService(cfg.JWTSecret, cfg.JWTTTL)
	authSvc := service.NewAuthService(repository.NewUserRepo(db), tokens)
	tripSvc := service.NewTripService(repository.NewTripRepo(db), weather, service.DefaultMaxTripsPerUser)

	if cfg.AdminEmail != "" {
		created, err := authSvc.EnsureAdmin(ctx, cfg.AdminEmail, cfg.AdminPassword)
		if err != nil {
			return err
		}
		slog.Info("admin bootstrap", "created", created)
	}

	router := handler.NewRouter(handler.Deps{
		Auth:   handler.NewAuthHandler(authSvc),
		Trips:  handler.NewTripHandler(tripSvc),
		Admin:  handler.NewAdminHandler(tripSvc),
		Tokens: tokens,
	})

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	errCh := make(chan error, 1)
	go func() {
		slog.Info("servidor iniciado", "addr", srv.Addr)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

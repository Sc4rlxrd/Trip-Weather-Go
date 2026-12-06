package main

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/auth"
	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/client/openmeteo"
	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/client/telegram"
	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/config"
	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/handler"
	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/healthcheck"
	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/repository"
	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/scheduler"
	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/service"
)

const (
	forecastWorkers       = 3 // respeita o rate limit do Open-Meteo e poupa a VM de 1 GB
	notificationQueueSize = 64
)

func main() {

	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		os.Exit(healthcheck.Run("PORT", "8080"))
	}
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
	tripRepo := repository.NewTripRepo(db)
	tokens := auth.NewTokenService(cfg.JWTSecret, cfg.JWTTTL)
	authSvc := service.NewAuthService(repository.NewUserRepo(db), tokens)

	var notifier service.Notifier = service.NopNotifier{}
	var dispatcher *service.Dispatcher
	if cfg.TelegramEnabled {
		tg := telegram.New(&http.Client{Timeout: 10 * time.Second},
			telegram.DefaultBaseURL, cfg.TelegramBotToken, cfg.TelegramChatID)
		dispatcher = service.NewDispatcher(tg, notificationQueueSize)
		notifier = dispatcher
	}

	tripSvc := service.NewTripService(tripRepo, weather, service.DefaultMaxTripsPerUser).WithNotifier(notifier)
	pages, err := handler.NewPageHandler(authSvc, tripSvc, handler.PageOptions{
		CookieSecure: cfg.CookieSecure,
		CookieTTL:    cfg.JWTTTL,
	})
	if err != nil {
		return err
	}
	updater := service.NewForecastUpdater(tripRepo, weather, notifier, forecastWorkers)

	if cfg.AdminEmail != "" {
		created, err := authSvc.EnsureAdmin(ctx, cfg.AdminEmail, cfg.AdminPassword)
		if err != nil {
			return err
		}
		slog.Info("admin bootstrap", "created", created)
	}

	// Goroutines de fundo. Este defer roda ANTES do db.Close (LIFO), então os workers
	// terminam antes de o banco fechar.
	workCtx, stopWork := context.WithCancel(ctx)
	var wg sync.WaitGroup
	defer func() { stopWork(); wg.Wait() }()

	if dispatcher != nil {
		wg.Add(1)
		go func() { defer wg.Done(); dispatcher.Run(workCtx) }()
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		scheduler.Run(workCtx, "forecast-update", cfg.ForecastInterval, func(ctx context.Context) {
			start := time.Now()
			sum, err := updater.UpdateAll(ctx)
			if err != nil && ctx.Err() == nil {
				slog.Error("forecast update failed", "err", err)
				return
			}
			slog.Info("forecast update finished",
				"checked", sum.Checked, "updated", sum.Updated,
				"notified", sum.Notified, "failed", sum.Failed,
				"duration_ms", time.Since(start).Milliseconds())
		})
	}()

	router := handler.NewRouter(handler.Deps{
		Auth:   handler.NewAuthHandler(authSvc),
		Trips:  handler.NewTripHandler(tripSvc),
		Admin:  handler.NewAdminHandler(tripSvc),
		Pages:  pages,
		Tokens: tokens,
	})

	srv := &http.Server{
		Addr:              net.JoinHostPort(cfg.Host, cfg.Port),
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

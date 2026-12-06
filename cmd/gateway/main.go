package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/auth"
	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/config"
	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/gateway"
	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/healthcheck"
)

const (
	loginAttemptsPerMinute = 5
	apiRequestsPerSecond   = 10
	apiBurst               = 30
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

	cfg, err := config.LoadGateway()
	if err != nil {
		return err
	}

	// O gateway só valida tokens; o TTL pertence a quem os emite.
	tokens := auth.NewTokenService(cfg.JWTSecret, 0)

	handler := gateway.NewHandler(gateway.Options{
		Upstream:    cfg.UpstreamURL,
		Tokens:      tokens,
		AuthLimiter: gateway.NewLimiter(loginAttemptsPerMinute/60.0, loginAttemptsPerMinute),
		APILimiter:  gateway.NewLimiter(apiRequestsPerSecond, apiBurst),
		Transport:   gateway.DefaultTransport(),
	})

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	errCh := make(chan error, 1)
	go func() {
		slog.Info("gateway iniciado", "addr", srv.Addr, "upstream", cfg.UpstreamURL.Host)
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

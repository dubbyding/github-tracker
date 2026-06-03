// Command server starts the github-tracker HTTP API.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/xuno/github-tracker/backend/internal/config"
	"github.com/xuno/github-tracker/backend/internal/health"
	"github.com/xuno/github-tracker/backend/internal/queue"
	"github.com/xuno/github-tracker/backend/internal/store"
)

// version is overridable at build time: -ldflags "-X main.version=1.0.0".
var version = "dev"

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("config load failed", "err", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	st, err := store.New(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("store init failed", "err", err)
		os.Exit(1)
	}
	defer st.Close()

	q, err := queue.New(ctx, cfg.RedisURL)
	if err != nil {
		logger.Error("queue init failed", "err", err)
		os.Exit(1)
	}
	defer func() { _ = q.Close() }()

	mux := http.NewServeMux()
	mux.Handle("GET /healthz", health.Handler(version))
	mux.Handle("GET /readyz", health.Readiness(map[string]health.CheckFunc{
		"db":    st.Ping,
		"redis": q.Ping,
	}))

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		logger.Info("server starting", "addr", cfg.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server failed", "err", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", "err", err)
	}
	logger.Info("server stopped")
}

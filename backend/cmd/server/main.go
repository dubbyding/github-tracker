// Command server starts the github-tracker HTTP API.
package main

import (
	"context"
	"errors"
	"fmt"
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
	if err := run(logger); err != nil {
		logger.Error("server exited with error", "err", err)
		os.Exit(1)
	}
}

// run owns the full server lifecycle and returns an error instead of calling
// os.Exit, so every deferred cleanup (store/queue close, signal stop) runs.
func run(logger *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("config load: %w", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	st, err := store.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("store init: %w", err)
	}
	defer st.Close()

	q, err := queue.New(ctx, cfg.RedisURL)
	if err != nil {
		return fmt.Errorf("queue init: %w", err)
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

	serveErr := make(chan error, 1)
	go func() {
		logger.Info("server starting", "addr", cfg.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serveErr <- err
			return
		}
		serveErr <- nil
	}()

	select {
	case err := <-serveErr:
		return fmt.Errorf("listen and serve: %w", err)
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("graceful shutdown: %w", err)
	}
	logger.Info("server stopped")
	return nil
}

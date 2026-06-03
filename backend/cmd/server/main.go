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

	"github.com/xuno/github-tracker/backend/internal/auth"
	"github.com/xuno/github-tracker/backend/internal/config"
	"github.com/xuno/github-tracker/backend/internal/githubauth"
	"github.com/xuno/github-tracker/backend/internal/health"
	"github.com/xuno/github-tracker/backend/internal/queue"
	"github.com/xuno/github-tracker/backend/internal/session"
	"github.com/xuno/github-tracker/backend/internal/store"
	"github.com/xuno/github-tracker/backend/internal/tenancy"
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

	users := tenancy.New(st.Pool)
	sessions := session.NewStore(q.Client, 7*24*time.Hour)

	var provider githubauth.Provider
	if cfg.OAuthConfigured() {
		provider = githubauth.New(cfg.GitHubClientID, cfg.GitHubClientSecret, cfg.OAuthRedirectURL)
	} else {
		logger.Warn("GitHub OAuth not configured; /auth/github/* return 503 until GITHUB_CLIENT_ID/SECRET are set")
	}
	authH := &auth.Handler{
		Provider:      provider,
		Sessions:      sessions,
		Users:         users,
		FrontendURL:   cfg.FrontendURL,
		SecureCookies: cfg.SecureCookies,
	}

	mux := http.NewServeMux()
	mux.Handle("GET /healthz", health.Handler(version))
	mux.Handle("GET /readyz", health.Readiness(map[string]health.CheckFunc{
		"db":    st.Ping,
		"redis": q.Ping,
	}))
	mux.HandleFunc("GET /auth/github/login", authH.Login)
	mux.HandleFunc("GET /auth/github/callback", authH.Callback)
	mux.HandleFunc("POST /auth/logout", authH.Logout)
	mux.Handle("GET /api/me", authH.RequireUser(http.HandlerFunc(authH.Me)))
	mux.Handle("POST /api/tenants", authH.RequireUser(http.HandlerFunc(authH.CreateTenant)))

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           withSecurityHeaders(withCORS(cfg.FrontendURL, mux)),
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

// withSecurityHeaders adds baseline hardening headers to every response.
func withSecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		next.ServeHTTP(w, r)
	})
}

// withCORS allows the configured frontend origin to call the API with cookies.
func withCORS(frontend string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if origin := r.Header.Get("Origin"); origin != "" && origin == frontend {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			w.Header().Add("Vary", "Origin")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

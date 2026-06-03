// Package config loads and validates process configuration from the environment.
package config

import (
	"fmt"
	"os"
)

// Config holds all runtime configuration for the server.
type Config struct {
	Addr               string
	DatabaseURL        string
	RedisURL           string
	GitHubClientID     string
	GitHubClientSecret string
	OAuthRedirectURL   string
	FrontendURL        string
	SecureCookies      bool
}

// Load reads configuration from the environment, applying defaults and
// validating required values.
func Load() (Config, error) {
	c := Config{
		Addr:        envOr("ADDR", ":8080"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		RedisURL:    os.Getenv("REDIS_URL"),
	}
	if c.DatabaseURL == "" {
		return Config{}, fmt.Errorf("config: DATABASE_URL is required")
	}
	if c.RedisURL == "" {
		return Config{}, fmt.Errorf("config: REDIS_URL is required")
	}
	c.GitHubClientID = os.Getenv("GITHUB_CLIENT_ID")
	c.GitHubClientSecret = os.Getenv("GITHUB_CLIENT_SECRET")
	c.OAuthRedirectURL = envOr("OAUTH_REDIRECT_URL", "http://localhost:8080/auth/github/callback")
	c.FrontendURL = envOr("FRONTEND_URL", "http://localhost:5173")
	c.SecureCookies = os.Getenv("COOKIE_SECURE") == "true"
	return c, nil
}

// OAuthConfigured reports whether GitHub OAuth credentials are present.
func (c Config) OAuthConfigured() bool {
	return c.GitHubClientID != "" && c.GitHubClientSecret != ""
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

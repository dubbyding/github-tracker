// Package auth provides GitHub-OAuth sign-in HTTP handlers and session middleware.
package auth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"time"

	"github.com/xuno/github-tracker/backend/internal/githubauth"
	"github.com/xuno/github-tracker/backend/internal/tenancy"
)

const (
	sessionCookie = "ght_session"
	stateCookie   = "ght_oauth_state"
	sessionMaxAge = 7 * 24 * time.Hour
)

// sessionStore is the subset of *session.Store the auth handler needs.
type sessionStore interface {
	Create(ctx context.Context, userID string) (string, error)
	UserID(ctx context.Context, id string) (string, error)
	Delete(ctx context.Context, id string) error
}

// userRepo is the subset of *tenancy.Repo the auth handler needs.
type userRepo interface {
	UpsertUser(ctx context.Context, gh tenancy.GitHubIdentity) (tenancy.User, error)
	GetUser(ctx context.Context, id string) (tenancy.User, error)
	CreateTenant(ctx context.Context, name, ownerUserID string) (tenancy.Tenant, error)
	MembershipsForUser(ctx context.Context, userID string) ([]tenancy.Membership, error)
}

// Handler serves auth + tenancy endpoints.
type Handler struct {
	Provider      githubauth.Provider // may be nil when OAuth is not configured
	Sessions      sessionStore
	Users         userRepo
	FrontendURL   string
	SecureCookies bool
}

func (h *Handler) setCookie(w http.ResponseWriter, name, value string, maxAge time.Duration) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/",
		HttpOnly: true,
		Secure:   h.SecureCookies,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(maxAge.Seconds()),
	})
}

func (h *Handler) clearCookie(w http.ResponseWriter, name string) {
	http.SetCookie(w, &http.Cookie{
		Name: name, Value: "", Path: "/", HttpOnly: true,
		Secure: h.SecureCookies, SameSite: http.SameSiteLaxMode, MaxAge: -1,
	})
}

func randomToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

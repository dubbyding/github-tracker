package auth

import (
	"crypto/subtle"
	"log/slog"
	"net/http"
	"time"
)

// Login starts the OAuth flow: set a CSRF state cookie, redirect to GitHub.
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	if h.Provider == nil {
		http.Error(w, "oauth not configured", http.StatusServiceUnavailable)
		return
	}
	state, err := randomToken()
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	h.setCookie(w, stateCookie, state, 10*time.Minute)
	http.Redirect(w, r, h.Provider.AuthCodeURL(state), http.StatusFound)
}

// Callback completes the OAuth flow: verify state, exchange code, upsert user,
// create a session, set the session cookie, redirect to the frontend.
func (h *Handler) Callback(w http.ResponseWriter, r *http.Request) {
	if h.Provider == nil {
		http.Error(w, "oauth not configured", http.StatusServiceUnavailable)
		return
	}
	state := r.URL.Query().Get("state")
	c, err := r.Cookie(stateCookie)
	if err != nil || c.Value == "" || subtle.ConstantTimeCompare([]byte(c.Value), []byte(state)) != 1 {
		http.Error(w, "invalid oauth state", http.StatusBadRequest)
		return
	}
	h.clearCookie(w, stateCookie)

	code := r.URL.Query().Get("code")
	if code == "" {
		http.Error(w, "missing code", http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	identity, err := h.Provider.Exchange(ctx, code)
	if err != nil {
		slog.Error("oauth exchange failed", "err", err)
		http.Error(w, "oauth exchange failed", http.StatusBadGateway)
		return
	}
	user, err := h.Users.UpsertUser(ctx, identity)
	if err != nil {
		slog.Error("upsert user failed", "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	sid, err := h.Sessions.Create(ctx, user.ID)
	if err != nil {
		slog.Error("session create failed", "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	h.setCookie(w, sessionCookie, sid, sessionMaxAge)
	http.Redirect(w, r, h.FrontendURL, http.StatusFound)
}

// Logout deletes the session and clears the cookie.
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(sessionCookie); err == nil && c.Value != "" {
		_ = h.Sessions.Delete(r.Context(), c.Value)
	}
	h.clearCookie(w, sessionCookie)
	w.WriteHeader(http.StatusNoContent)
}

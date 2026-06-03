package auth

import (
	"context"
	"net/http"

	"github.com/xuno/github-tracker/backend/internal/tenancy"
)

type ctxKey int

const userCtxKey ctxKey = 0

// RequireUser authenticates via the session cookie and injects the user into the
// request context. Responds 401 when no valid session is present.
func (h *Handler) RequireUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(sessionCookie)
		if err != nil || c.Value == "" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		uid, err := h.Sessions.UserID(r.Context(), c.Value)
		if err != nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		user, err := h.Users.GetUser(r.Context(), uid)
		if err != nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		ctx := context.WithValue(r.Context(), userCtxKey, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// UserFromContext returns the authenticated user set by RequireUser.
func UserFromContext(ctx context.Context) (tenancy.User, bool) {
	u, ok := ctx.Value(userCtxKey).(tenancy.User)
	return u, ok
}

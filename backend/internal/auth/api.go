package auth

import (
	"encoding/json"
	"net/http"
	"strings"
)

const (
	maxBodyBytes     = 1 << 20 // 1 MB cap on request bodies
	maxTenantNameLen = 100
)

type meTenant struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Role string `json:"role"`
}

type meResponse struct {
	ID      string     `json:"id"`
	Login   string     `json:"login"`
	Name    string     `json:"name"`
	Email   string     `json:"email"`
	Avatar  string     `json:"avatarUrl"`
	Tenants []meTenant `json:"tenants"`
}

// Me returns the authenticated user and their tenants. Requires RequireUser.
func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	user, ok := UserFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	ms, err := h.Users.MembershipsForUser(r.Context(), user.ID)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	resp := meResponse{
		ID: user.ID, Login: user.Login, Name: user.Name, Email: user.Email, Avatar: user.AvatarURL,
		Tenants: make([]meTenant, 0, len(ms)),
	}
	for _, m := range ms {
		resp.Tenants = append(resp.Tenants, meTenant{ID: m.TenantID, Name: m.Tenant.Name, Role: string(m.Role)})
	}
	writeJSON(w, http.StatusOK, resp)
}

// CreateTenant creates a tenant owned by the authenticated user. Requires RequireUser.
func (h *Handler) CreateTenant(w http.ResponseWriter, r *http.Request) {
	user, ok := UserFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	var body struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	name := strings.TrimSpace(body.Name)
	if name == "" {
		http.Error(w, "name is required", http.StatusBadRequest)
		return
	}
	if len(name) > maxTenantNameLen {
		http.Error(w, "name too long", http.StatusBadRequest)
		return
	}
	t, err := h.Users.CreateTenant(r.Context(), name, user.ID)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusCreated, meTenant{ID: t.ID, Name: t.Name, Role: "owner"})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

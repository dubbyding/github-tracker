package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRequireUserRejectsNoCookie(t *testing.T) {
	h, _, _ := newTestHandler()
	called := false
	next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true })
	rec := httptest.NewRecorder()
	h.RequireUser(next).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/me", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", rec.Code)
	}
	if called {
		t.Error("next handler should not run")
	}
}

func TestMeReturnsUser(t *testing.T) {
	h, sessions, users := newTestHandler()
	u, _ := users.UpsertUser(context.Background(), tenancyIdentity())
	sid, _ := sessions.Create(context.Background(), u.ID)

	req := httptest.NewRequest(http.MethodGet, "/api/me", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: sid})
	rec := httptest.NewRecorder()
	h.RequireUser(http.HandlerFunc(h.Me)).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var got meResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got.Login != "octocat" {
		t.Errorf("login = %q, want octocat", got.Login)
	}
}

func TestCreateTenant(t *testing.T) {
	h, sessions, users := newTestHandler()
	u, _ := users.UpsertUser(context.Background(), tenancyIdentity())
	sid, _ := sessions.Create(context.Background(), u.ID)

	req := httptest.NewRequest(http.MethodPost, "/api/tenants", strings.NewReader(`{"name":"Acme"}`))
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: sid})
	rec := httptest.NewRecorder()
	h.RequireUser(http.HandlerFunc(h.CreateTenant)).ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201", rec.Code)
	}
	var got meTenant
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got.Name != "Acme" || got.Role != "owner" {
		t.Errorf("unexpected tenant: %+v", got)
	}
}

func TestCreateTenantEmptyName(t *testing.T) {
	h, sessions, users := newTestHandler()
	u, _ := users.UpsertUser(context.Background(), tenancyIdentity())
	sid, _ := sessions.Create(context.Background(), u.ID)
	req := httptest.NewRequest(http.MethodPost, "/api/tenants", strings.NewReader(`{"name":"  "}`))
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: sid})
	rec := httptest.NewRecorder()
	h.RequireUser(http.HandlerFunc(h.CreateTenant)).ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
}

func TestCreateTenantNameTooLong(t *testing.T) {
	h, sessions, users := newTestHandler()
	u, _ := users.UpsertUser(context.Background(), tenancyIdentity())
	sid, _ := sessions.Create(context.Background(), u.ID)
	body := `{"name":"` + strings.Repeat("a", 101) + `"}`
	req := httptest.NewRequest(http.MethodPost, "/api/tenants", strings.NewReader(body))
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: sid})
	rec := httptest.NewRecorder()
	h.RequireUser(http.HandlerFunc(h.CreateTenant)).ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
}

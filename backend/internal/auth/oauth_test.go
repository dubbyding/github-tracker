package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/xuno/github-tracker/backend/internal/tenancy"
)

// --- fakes ---

type fakeProvider struct {
	identity tenancy.GitHubIdentity
	err      error
}

func (f fakeProvider) AuthCodeURL(state string) string {
	return "https://github.test/auth?state=" + state
}
func (f fakeProvider) Exchange(context.Context, string) (tenancy.GitHubIdentity, error) {
	return f.identity, f.err
}

type fakeSessions struct{ byID map[string]string }

func newFakeSessions() *fakeSessions { return &fakeSessions{byID: map[string]string{}} }
func (s *fakeSessions) Create(_ context.Context, userID string) (string, error) {
	id := "sid-" + userID
	s.byID[id] = userID
	return id, nil
}
func (s *fakeSessions) UserID(_ context.Context, id string) (string, error) {
	uid, ok := s.byID[id]
	if !ok {
		return "", errors.New("not found")
	}
	return uid, nil
}
func (s *fakeSessions) Delete(_ context.Context, id string) error { delete(s.byID, id); return nil }

type fakeUsers struct{ users map[string]tenancy.User }

func newFakeUsers() *fakeUsers { return &fakeUsers{users: map[string]tenancy.User{}} }
func (u *fakeUsers) UpsertUser(_ context.Context, gh tenancy.GitHubIdentity) (tenancy.User, error) {
	usr := tenancy.User{ID: "u-" + gh.Login, GitHubUserID: gh.ID, Login: gh.Login, Name: gh.Name, Email: gh.Email}
	u.users[usr.ID] = usr
	return usr, nil
}
func (u *fakeUsers) GetUser(_ context.Context, id string) (tenancy.User, error) {
	usr, ok := u.users[id]
	if !ok {
		return tenancy.User{}, tenancy.ErrUserNotFound
	}
	return usr, nil
}
func (u *fakeUsers) CreateTenant(_ context.Context, name, owner string) (tenancy.Tenant, error) {
	return tenancy.Tenant{ID: "t-" + name, Name: name}, nil
}
func (u *fakeUsers) MembershipsForUser(_ context.Context, userID string) ([]tenancy.Membership, error) {
	return nil, nil
}

func newTestHandler() (*Handler, *fakeSessions, *fakeUsers) {
	s := newFakeSessions()
	u := newFakeUsers()
	h := &Handler{
		Provider:    fakeProvider{identity: tenancy.GitHubIdentity{ID: 1, Login: "octocat", Email: "o@x.com"}},
		Sessions:    s,
		Users:       u,
		FrontendURL: "http://frontend.test/",
	}
	return h, s, u
}

func tenancyIdentity() tenancy.GitHubIdentity {
	return tenancy.GitHubIdentity{ID: 1, Login: "octocat", Name: "Octo", Email: "o@x.com"}
}

// --- tests ---

func TestLoginSetsStateAndRedirects(t *testing.T) {
	h, _, _ := newTestHandler()
	rec := httptest.NewRecorder()
	h.Login(rec, httptest.NewRequest(http.MethodGet, "/auth/github/login", nil))

	if rec.Code != http.StatusFound {
		t.Fatalf("status = %d, want 302", rec.Code)
	}
	var state string
	for _, c := range rec.Result().Cookies() {
		if c.Name == stateCookie {
			state = c.Value
		}
	}
	if state == "" {
		t.Fatal("state cookie not set")
	}
	if loc := rec.Header().Get("Location"); loc == "" || !strings.Contains(loc, state) {
		t.Errorf("redirect %q does not carry state %q", loc, state)
	}
}

func TestCallbackHappyPath(t *testing.T) {
	h, sessions, users := newTestHandler()
	req := httptest.NewRequest(http.MethodGet, "/auth/github/callback?code=abc&state=st", nil)
	req.AddCookie(&http.Cookie{Name: stateCookie, Value: "st"})
	rec := httptest.NewRecorder()

	h.Callback(rec, req)

	if rec.Code != http.StatusFound {
		t.Fatalf("status = %d, want 302", rec.Code)
	}
	if loc := rec.Header().Get("Location"); loc != "http://frontend.test/" {
		t.Errorf("redirect = %q, want frontend", loc)
	}
	var sid string
	for _, c := range rec.Result().Cookies() {
		if c.Name == sessionCookie {
			sid = c.Value
		}
	}
	if sid == "" {
		t.Fatal("session cookie not set")
	}
	if _, err := sessions.UserID(context.Background(), sid); err != nil {
		t.Errorf("session not stored: %v", err)
	}
	if len(users.users) != 1 {
		t.Errorf("user not upserted: %d", len(users.users))
	}
}

func TestCallbackBadState(t *testing.T) {
	h, _, _ := newTestHandler()
	req := httptest.NewRequest(http.MethodGet, "/auth/github/callback?code=abc&state=mismatch", nil)
	req.AddCookie(&http.Cookie{Name: stateCookie, Value: "real"})
	rec := httptest.NewRecorder()
	h.Callback(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
}

func TestLogoutClearsSession(t *testing.T) {
	h, sessions, _ := newTestHandler()
	sid, _ := sessions.Create(context.Background(), "u-1")
	req := httptest.NewRequest(http.MethodPost, "/auth/logout", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: sid})
	rec := httptest.NewRecorder()
	h.Logout(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Errorf("status = %d, want 204", rec.Code)
	}
	if _, err := sessions.UserID(context.Background(), sid); err == nil {
		t.Error("session not deleted")
	}
}

package githubauth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAuthCodeURL(t *testing.T) {
	p := New("cid", "secret", "http://localhost:8080/cb")
	got := p.AuthCodeURL("xyz-state")
	for _, want := range []string{"client_id=cid", "state=xyz-state", "response_type=code", "redirect_uri="} {
		if !strings.Contains(got, want) {
			t.Errorf("AuthCodeURL missing %q in %q", want, got)
		}
	}
}

func TestExchange(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/login/oauth/access_token", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "tok", "token_type": "bearer"})
	})
	mux.HandleFunc("/user", func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer tok" {
			t.Errorf("Authorization = %q, want Bearer tok", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id": 7, "login": "octocat", "name": "Octo", "email": "octo@example.com", "avatar_url": "http://a/x",
		})
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	p := New("cid", "secret", "http://localhost:8080/cb",
		WithEndpoint(srv.URL+"/login/oauth/authorize", srv.URL+"/login/oauth/access_token", srv.URL))

	id, err := p.Exchange(context.Background(), "the-code")
	if err != nil {
		t.Fatalf("Exchange: %v", err)
	}
	if id.ID != 7 || id.Login != "octocat" || id.Email != "octo@example.com" {
		t.Errorf("unexpected identity: %+v", id)
	}
}

func TestExchangeFetchesEmailWhenMissing(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/login/oauth/access_token", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "tok", "token_type": "bearer"})
	})
	mux.HandleFunc("/user", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"id": 8, "login": "noemail", "email": ""})
	})
	mux.HandleFunc("/user/emails", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode([]map[string]any{
			{"email": "secondary@x.com", "primary": false, "verified": true},
			{"email": "primary@x.com", "primary": true, "verified": true},
		})
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	p := New("cid", "secret", "http://localhost:8080/cb",
		WithEndpoint(srv.URL+"/auth", srv.URL+"/login/oauth/access_token", srv.URL))

	id, err := p.Exchange(context.Background(), "c")
	if err != nil {
		t.Fatalf("Exchange: %v", err)
	}
	if id.Email != "primary@x.com" {
		t.Errorf("Email = %q, want primary@x.com", id.Email)
	}
}

func TestExchangeTokenError(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/login/oauth/access_token", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	p := New("cid", "secret", "http://localhost:8080/cb",
		WithEndpoint(srv.URL+"/auth", srv.URL+"/login/oauth/access_token", srv.URL))

	if _, err := p.Exchange(context.Background(), "c"); err == nil {
		t.Fatal("expected error on failed token exchange, got nil")
	}
}

func TestExchangeUserAPIError(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/login/oauth/access_token", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "tok", "token_type": "bearer"})
	})
	mux.HandleFunc("/user", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	p := New("cid", "secret", "http://localhost:8080/cb",
		WithEndpoint(srv.URL+"/auth", srv.URL+"/login/oauth/access_token", srv.URL))

	if _, err := p.Exchange(context.Background(), "c"); err == nil {
		t.Fatal("expected error when /user returns non-200, got nil")
	}
}

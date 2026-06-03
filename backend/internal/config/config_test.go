package config

import "testing"

func TestLoad(t *testing.T) {
	tests := []struct {
		name         string
		env          map[string]string
		wantErr      bool
		wantAddr     string
		wantDB       string
		wantRedis    string
		wantRedirect string
		wantFrontend string
		wantClientID string
		wantSecure   bool
	}{
		{
			name:         "all set",
			env:          map[string]string{"DATABASE_URL": "postgres://x", "REDIS_URL": "redis://y", "ADDR": ":9000", "GITHUB_CLIENT_ID": "cid", "GITHUB_CLIENT_SECRET": "sec", "OAUTH_REDIRECT_URL": "http://x/cb", "FRONTEND_URL": "http://fe", "COOKIE_SECURE": "true"},
			wantAddr:     ":9000",
			wantDB:       "postgres://x",
			wantRedis:    "redis://y",
			wantRedirect: "http://x/cb",
			wantFrontend: "http://fe",
			wantClientID: "cid",
			wantSecure:   true,
		},
		{
			name:         "default addr",
			env:          map[string]string{"DATABASE_URL": "postgres://x", "REDIS_URL": "redis://y"},
			wantAddr:     ":8080",
			wantDB:       "postgres://x",
			wantRedis:    "redis://y",
			wantRedirect: "http://localhost:8080/auth/github/callback",
			wantFrontend: "http://localhost:5173",
			wantClientID: "",
			wantSecure:   false,
		},
		{
			name:    "missing database url",
			env:     map[string]string{"REDIS_URL": "redis://y"},
			wantErr: true,
		},
		{
			name:    "missing redis url",
			env:     map[string]string{"DATABASE_URL": "postgres://x"},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("DATABASE_URL", "")
			t.Setenv("REDIS_URL", "")
			t.Setenv("ADDR", "")
			t.Setenv("GITHUB_CLIENT_ID", "")
			t.Setenv("GITHUB_CLIENT_SECRET", "")
			t.Setenv("OAUTH_REDIRECT_URL", "")
			t.Setenv("FRONTEND_URL", "")
			t.Setenv("COOKIE_SECURE", "")
			for k, v := range tt.env {
				t.Setenv(k, v)
			}
			got, err := Load()
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.Addr != tt.wantAddr {
				t.Errorf("Addr = %q, want %q", got.Addr, tt.wantAddr)
			}
			if got.DatabaseURL != tt.wantDB {
				t.Errorf("DatabaseURL = %q, want %q", got.DatabaseURL, tt.wantDB)
			}
			if got.RedisURL != tt.wantRedis {
				t.Errorf("RedisURL = %q, want %q", got.RedisURL, tt.wantRedis)
			}
			if got.OAuthRedirectURL != tt.wantRedirect {
				t.Errorf("OAuthRedirectURL = %q, want %q", got.OAuthRedirectURL, tt.wantRedirect)
			}
			if got.FrontendURL != tt.wantFrontend {
				t.Errorf("FrontendURL = %q, want %q", got.FrontendURL, tt.wantFrontend)
			}
			if got.GitHubClientID != tt.wantClientID {
				t.Errorf("GitHubClientID = %q, want %q", got.GitHubClientID, tt.wantClientID)
			}
			if got.SecureCookies != tt.wantSecure {
				t.Errorf("SecureCookies = %v, want %v", got.SecureCookies, tt.wantSecure)
			}
		})
	}
}

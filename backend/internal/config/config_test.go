package config

import "testing"

func TestLoad(t *testing.T) {
	tests := []struct {
		name      string
		env       map[string]string
		wantErr   bool
		wantAddr  string
		wantDB    string
		wantRedis string
	}{
		{
			name:      "all set",
			env:       map[string]string{"DATABASE_URL": "postgres://x", "REDIS_URL": "redis://y", "ADDR": ":9000"},
			wantAddr:  ":9000",
			wantDB:    "postgres://x",
			wantRedis: "redis://y",
		},
		{
			name:      "default addr",
			env:       map[string]string{"DATABASE_URL": "postgres://x", "REDIS_URL": "redis://y"},
			wantAddr:  ":8080",
			wantDB:    "postgres://x",
			wantRedis: "redis://y",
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
		})
	}
}

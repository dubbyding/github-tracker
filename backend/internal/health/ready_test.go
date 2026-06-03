package health

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestReadiness(t *testing.T) {
	tests := []struct {
		name        string
		checks      map[string]CheckFunc
		wantStatus  int
		wantStatusF string
		wantBody    map[string]string
	}{
		{
			name: "all ok",
			checks: map[string]CheckFunc{
				"db":    func(context.Context) error { return nil },
				"redis": func(context.Context) error { return nil },
			},
			wantStatus:  http.StatusOK,
			wantStatusF: "ok",
			wantBody:    map[string]string{"db": "ok", "redis": "ok"},
		},
		{
			name: "one failing",
			checks: map[string]CheckFunc{
				"db":    func(context.Context) error { return nil },
				"redis": func(context.Context) error { return errors.New("down") },
			},
			wantStatus:  http.StatusServiceUnavailable,
			wantStatusF: "degraded",
			wantBody:    map[string]string{"db": "ok", "redis": "down"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
			Readiness(tt.checks).ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			var body struct {
				Status string            `json:"status"`
				Checks map[string]string `json:"checks"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode body: %v", err)
			}
			if body.Status != tt.wantStatusF {
				t.Errorf("status field = %q, want %q", body.Status, tt.wantStatusF)
			}
			for k, want := range tt.wantBody {
				if body.Checks[k] != want {
					t.Errorf("checks[%q] = %q, want %q", k, body.Checks[k], want)
				}
			}
		})
	}
}

package health

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

// CheckFunc reports whether a dependency is healthy.
type CheckFunc func(context.Context) error

// Readiness returns a handler that runs every check and reports per-dependency
// status. It responds 200 only when all checks pass, otherwise 503.
func Readiness(checks map[string]CheckFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()

		results := make(map[string]string, len(checks))
		ok := true
		for name, check := range checks {
			if err := check(ctx); err != nil {
				results[name] = err.Error()
				ok = false
			} else {
				results[name] = "ok"
			}
		}

		status := "ok"
		code := http.StatusOK
		if !ok {
			status = "degraded"
			code = http.StatusServiceUnavailable
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status": status,
			"checks": results,
		})
	})
}

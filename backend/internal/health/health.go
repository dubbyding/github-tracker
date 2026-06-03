// Package health provides service health reporting.
package health

import (
	"encoding/json"
	"net/http"
)

// Status is the health payload returned to clients.
type Status struct {
	Status  string `json:"status"`
	Version string `json:"version"`
}

// Handler returns an http.Handler that reports service health.
func Handler(version string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(Status{Status: "ok", Version: version})
	}
}

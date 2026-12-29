// Package controllers contains HTTP handlers, grouped by request rather than by table.
// A handler parses the request, calls one or more services and returns the response.
package controllers

import (
	"encoding/json"
	"net/http"

	"github.com/Roll1Tavern/campaign/internal/services"
)

// GetHealth handles GET /health.
func GetHealth(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(services.CheckHealth())
}

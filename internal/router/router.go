// Package router registers every HTTP route and wires repositories, services and controllers.
package router

import (
	"net/http"

	"github.com/Roll1Tavern/campaign/internal/controllers"
)

// New returns the application's HTTP handler with all routes registered.
func New() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", controllers.GetHealth)
	return mux
}

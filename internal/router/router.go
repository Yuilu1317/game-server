package router

import (
	"game-server/internal/handler"
	"net/http"
)

// New creates an HTTP router and registers all service routes.
func New() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", handler.HealthHandler)
	mux.HandleFunc("GET /version", handler.VersionHandler)

	return mux
}

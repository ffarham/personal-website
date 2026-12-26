package routes

import (
	"net/http"

	"github.com/ffarham/personal-website/internal/handlers"
)

// SetRoutes initialises server routing.
func SetupRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /{$}", handlers.HomeHandler)

	mux.HandleFunc("GET /healthz", handlers.HealthHandler)

	mux.HandleFunc("GET /api/v1/content", handlers.ContentHandler)

	mux.HandleFunc("GET /api/v1/search", handlers.SearchHandler)
}

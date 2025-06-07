package routes

import (
	"net/http"

	"github.com/ffarham/personal-website/internal/handlers"
)

// SetRoutes initialises server routing.
func SetRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /{$}", handlers.HomeHandler)

	mux.HandleFunc("GET /api/v1/content", handlers.ContentHandler)

	mux.HandleFunc("GET /api/v1/search", handlers.SearchHandler)
}

package handlers

import "net/http"

// HealthHandler reports that the server is up. Used by Docker's healthcheck
// and the post-deploy smoke test.
func HealthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

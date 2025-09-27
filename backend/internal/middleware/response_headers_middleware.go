package middleware

import "net/http"

const ORIGIN_PERSONAL_WEBSITE = "https://farhamahmad.com"

// setResponseHeaders sets the response headers.
func setResponseHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "https://farhamahmad.com")
		w.Header().Set("Access-Control-Allow-Methods", "GET")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Accept")

		next.ServeHTTP(w, r)
	})
}

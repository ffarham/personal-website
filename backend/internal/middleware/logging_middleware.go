package middleware

import (
	"log"
	"net/http"
	"time"

	"github.com/ffarham/personal-website/internal/models"
)

// loggingMiddleware logs request details including method, URI, status code, remote address,
// and duration.
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		rw := &models.MyResponseWriter{
			ResponseWriter: w,
			StatusCode:     http.StatusOK,
		}

		next.ServeHTTP(rw, r)

		duration := time.Since(start)
		log.Printf(
			"[%s] %s %d %s %v",
			r.Method,
			r.RequestURI,
			rw.StatusCode,
			r.RemoteAddr,
			duration,
		)
	})
}

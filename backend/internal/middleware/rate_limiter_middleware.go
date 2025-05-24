package middleware

import (
	"log"
	"net/http"
	"time"

	"golang.org/x/time/rate"
)

const (
	RATE_LIMITER_MIN_TIME_INTERVAL = 100 * time.Millisecond
	RATE_LIMITER_BURST_SIZE        = 37
)

// rateLimitMiddleware throttles requests based on the configured limiter.
func rateLimitMiddleware(next http.Handler) http.Handler {
	limiter := rate.NewLimiter(
		rate.Every(RATE_LIMITER_MIN_TIME_INTERVAL),
		RATE_LIMITER_BURST_SIZE,
	)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !limiter.Allow() {
			log.Printf("Too many requests from %s", r.RemoteAddr)
			http.Error(w, "Too many requests", http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}

package middleware

import (
	"net/http"
)

// ApplyMiddlewares applies the middlewares to the received request.
func ApplyMiddlewares(handler http.Handler) http.Handler {
	return chain(handler,
		loggingMiddleware,
		setResponseHeaders,
		requestSizeMiddleware,
		rateLimitMiddleware,
	)
}

// chain applies the given middlewares to the request in the given order.
func chain(next http.Handler, middlewares ...func(http.Handler) http.Handler) http.Handler {
	for _, middleware := range middlewares {
		next = middleware(next)
	}
	return next
}

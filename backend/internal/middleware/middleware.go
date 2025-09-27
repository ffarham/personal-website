package middleware

import (
	"net/http"
)

func ApplyMiddlewares(handler http.Handler) http.Handler {
	return chain(handler,
		loggingMiddleware,
		setResponseHeaders,
		requestSizeMiddleware,
		rateLimitMiddleware,
	)
}

func chain(next http.Handler, middlewares ...func(http.Handler) http.Handler) http.Handler {
	for _, middleware := range middlewares {
		next = middleware(next)
	}
	return next
}

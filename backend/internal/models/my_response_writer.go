package models

import "net/http"

type MyResponseWriter struct {
	http.ResponseWriter
	StatusCode int
}

func (rw *MyResponseWriter) WriteHeader(code int) {
	rw.StatusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

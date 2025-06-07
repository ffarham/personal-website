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

func (rw *MyResponseWriter) Flush() {
	if flusher, ok := rw.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

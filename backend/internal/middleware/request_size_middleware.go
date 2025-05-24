package middleware

import (
	"log"
	"net/http"
)

const (
	MAX_NUM_HEADERS  = 100
	MAX_SIZE_HEADERS = 8 * 1024 // 8 KB
	MAX_SIZE_PAYLOAD = 0 * 1024 // 0 KB
)

// requestSizeMiddleware ensures the request does not exceed the maximum size.
func requestSizeMiddleware(next http.Handler) http.Handler {
	next = requestHeaderSizeMiddleware(next)
	return requestPayloadSizeMiddleware(next)
}

// requestHeaderSizeMiddleware ensures the header does not exceed the maximum size.
func requestHeaderSizeMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		numOfHeaders := len(r.Header)
		if numOfHeaders > MAX_NUM_HEADERS {
			log.Printf(
				"received too many headers %d when allowed %d",
				numOfHeaders, MAX_NUM_HEADERS,
			)
			http.Error(w, "request contains too many headers", http.StatusBadRequest)
			return
		}

		headerSize := 0
		for key, values := range r.Header {
			headerSize += len(key)
			for _, value := range values {
				headerSize += len(value)
			}
			if headerSize > MAX_SIZE_HEADERS {
				log.Printf(
					"received a suspiciously large header (max size allowed is %d bytes)",
					MAX_SIZE_HEADERS,
				)
				http.Error(w, "request contains a suspiciousl large header", http.StatusBadRequest)
				return
			}
		}

		next.ServeHTTP(w, r)
	})
}

// requestBodySizeLimitMiddleware ensures the request payload does not exceed the maximum size.
// The limit is enforced when reading the payload.
func requestPayloadSizeMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, MAX_SIZE_PAYLOAD)
		next.ServeHTTP(w, r)
	})
}

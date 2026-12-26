package middleware

import (
	"net/http"

	"github.com/ffarham/personal-website/internal/config"
)

const ORIGIN_PERSONAL_WEBSITE = "https://farhamahmad.com"

var appConfig = config.MyAppConfig

func setResponseHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if appConfig.RTE == config.RTE_PROD {
			w.Header().Set("Access-Control-Allow-Origin", "https://farhamahmad.com")
		} else {
			w.Header().Set("Access-Control-Allow-Origin", "*")
		}
		w.Header().Set("Access-Control-Allow-Methods", "GET")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Accept")

		next.ServeHTTP(w, r)
	})
}

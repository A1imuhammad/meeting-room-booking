package middleware

import (
	"net/http"
	"strings"
)

func TrimPathSpaces() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r.URL.Path = strings.TrimSpace(r.URL.Path)
			if r.URL.RawPath != "" {
				r.URL.RawPath = strings.TrimSpace(r.URL.RawPath)
			}
			next.ServeHTTP(w, r)
		})
	}
}

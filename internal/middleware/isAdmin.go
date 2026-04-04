package middleware

import (
	"fmt"
	"net/http"
	"strings"
)

func RequireRole(role string) func(http.Handler) http.Handler {
	requiredRole := strings.ToLower(strings.TrimSpace(role))

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userRole := strings.ToLower(strings.TrimSpace(fmt.Sprint(r.Context().Value(RoleCtxKey))))
			if userRole == "" || userRole == "<nil>" || userRole != requiredRole {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

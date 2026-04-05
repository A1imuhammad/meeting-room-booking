package middleware

import (
	"encoding/json"
	"fmt"
	"meeting-room-booking/internal/http/dto"
	"net/http"
	"strings"
)

func RequireRole(role string) func(http.Handler) http.Handler {
	requiredRole := strings.ToLower(strings.TrimSpace(role))

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userRole := strings.ToLower(strings.TrimSpace(fmt.Sprint(r.Context().Value(RoleCtxKey))))
			if userRole == "" || userRole == "<nil>" || userRole != requiredRole {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusForbidden)
				_ = json.NewEncoder(w).Encode(dto.NewErrorResponse("FORBIDDEN", "forbidden"))
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

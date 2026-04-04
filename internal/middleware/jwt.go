package middleware

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"meeting-room-booking/internal/domain/models"
	jwthelper "meeting-room-booking/internal/jwt"

	"github.com/golang-jwt/jwt/v5"
)

type ctxKey string

const (
	UserIDCtxKey ctxKey = "user_id"
	RoleCtxKey   ctxKey = "role"
	EmailCtxKey  ctxKey = "email"
)

const (
	AdminID = "00000000-0000-0000-0000-000000000001"
	UserID  = "00000000-0000-0000-0000-000000000002"
)

type tokenResponse struct {
	Token string `json:"token"`
}

type dummyLoginRequest struct {
	Role string `json:"role"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func JWTAuth(secret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tokenString := extractToken(r.Header.Get("Authorization"))
			if tokenString == "" {
				writeJSON(w, http.StatusUnauthorized, errorResponse{Error: "missing bearer token"})
				return
			}

			claims := jwt.MapClaims{}
			token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (any, error) {
				if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, jwt.ErrSignatureInvalid
				}
				return []byte(secret), nil
			})
			if err != nil || !token.Valid {
				writeJSON(w, http.StatusUnauthorized, errorResponse{Error: "invalid token"})
				return
			}

			role := strings.ToLower(strings.TrimSpace(fmt.Sprint(claims["role"])))
			if role == "" || role == "<nil>" {
				writeJSON(w, http.StatusUnauthorized, errorResponse{Error: "invalid token claims"})
				return
			}

			userID := strings.TrimSpace(fmt.Sprint(claims["user_id"]))
			email := strings.TrimSpace(fmt.Sprint(claims["email"]))

			ctx := context.WithValue(r.Context(), UserIDCtxKey, userID)
			ctx = context.WithValue(ctx, RoleCtxKey, role)
			ctx = context.WithValue(ctx, EmailCtxKey, email)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func extractToken(authHeader string) string {
	authHeader = strings.TrimSpace(authHeader)
	if authHeader == "" {
		return ""
	}

	parts := strings.Fields(authHeader)
	if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
		return parts[1]
	}
	if len(parts) == 1 {
		return parts[0]
	}

	return ""
}

func DummyLogin(secret string, ttl time.Duration) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req dummyLoginRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid request body"})
			return
		}

		role := strings.ToLower(strings.TrimSpace(req.Role))
		var user models.User
		switch role {
		case "admin":
			user = models.User{ID: AdminID, Role: "admin", Email: "admin@dummy.local"}
		case "user":
			user = models.User{ID: UserID, Role: "user", Email: "user@dummy.local"}
		default:
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: "role must be admin or user"})
			return
		}

		token, err := jwthelper.NewToken(user, ttl, secret)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "internal server error"})
			return
		}

		writeJSON(w, http.StatusOK, tokenResponse{Token: token})
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

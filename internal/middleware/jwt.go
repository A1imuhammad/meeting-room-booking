package middleware

import (
	"context"
	"encoding/json"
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
			tokenString := strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
			if tokenString == "" {
				writeJSON(w, http.StatusUnauthorized, errorResponse{Error: "missing bearer token"})
				return
			}

			token, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
				if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, jwt.ErrSignatureInvalid
				}
				return []byte(secret), nil
			})
			if err != nil || !token.Valid {
				writeJSON(w, http.StatusUnauthorized, errorResponse{Error: "invalid token"})
				return
			}

			claims, ok := token.Claims.(jwt.MapClaims)
			if !ok {
				writeJSON(w, http.StatusUnauthorized, errorResponse{Error: "invalid token claims"})
				return
			}

			ctx := context.WithValue(r.Context(), UserIDCtxKey, claims["user_id"])
			ctx = context.WithValue(ctx, RoleCtxKey, claims["role"])
			ctx = context.WithValue(ctx, EmailCtxKey, claims["email"])

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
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
			user = models.User{ID: 1, Role: "admin", Email: "admin@dummy.local"}
		case "user":
			user = models.User{ID: 2, Role: "user", Email: "user@dummy.local"}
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

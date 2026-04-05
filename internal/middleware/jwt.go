package middleware

import (
	"context"
	"encoding/json"
	"fmt"
	"meeting-room-booking/internal/http/dto"
	"net/http"
	"strings"
	"time"

	"meeting-room-booking/internal/domain/models"
	jwthelper "meeting-room-booking/internal/jwt"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgxpool"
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

func JWTAuth(secret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tokenString := extractToken(r.Header.Get("Authorization"))
			if tokenString == "" {
				writeJSON(w, http.StatusUnauthorized, dto.NewErrorResponse("UNAUTHORIZED", "missing bearer token"))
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
				writeJSON(w, http.StatusUnauthorized, dto.NewErrorResponse("UNAUTHORIZED", "invalid token"))
				return
			}

			role := strings.ToLower(strings.TrimSpace(fmt.Sprint(claims["role"])))
			if role == "" || role == "<nil>" {
				writeJSON(w, http.StatusUnauthorized, dto.NewErrorResponse("UNAUTHORIZED", "invalid token claims"))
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

// DummyLogin godoc
// @Summary Get test JWT by role
// @Tags Auth
// @Accept json
// @Produce json
// @Param body body dto.DummyLoginRequest true "Dummy login request"
// @Success 200 {object} dto.TokenResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /dummyLogin [post]
func DummyLogin(secret string, ttl time.Duration, pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req dto.DummyLoginRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, dto.NewErrorResponse("INVALID_REQUEST", "invalid request"))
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
			writeJSON(w, http.StatusBadRequest, dto.NewErrorResponse("INVALID_REQUEST", "invalid request"))
			return
		}

		if err := ensureUser(r.Context(), pool, user); err != nil {
			writeJSON(w, http.StatusInternalServerError, dto.NewErrorResponse("INTERNAL_ERROR", "internal server error"))
			return
		}

		token, err := jwthelper.NewToken(user, ttl, secret)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, dto.NewErrorResponse("INTERNAL_ERROR", "internal server error"))
			return
		}

		writeJSON(w, http.StatusOK, dto.TokenResponse{Token: token})
	}
}

func ensureUser(ctx context.Context, pool *pgxpool.Pool, user models.User) error {
	if pool == nil {
		return fmt.Errorf("nil db pool")
	}

	const query = `
		INSERT INTO users (id, email, role)
		VALUES ($1, $2, $3)
		ON CONFLICT (id) DO UPDATE
		SET email = EXCLUDED.email,
		    role = EXCLUDED.role
	`

	_, err := pool.Exec(ctx, query, user.ID, user.Email, user.Role)
	return err
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

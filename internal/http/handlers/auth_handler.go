package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"meeting-room-booking/internal/domain/models"
	"meeting-room-booking/internal/http/dto"
	"net/http"
	"time"

	authservice "meeting-room-booking/internal/services/auth"
)

type AuthService interface {
	Register(ctx context.Context, email, password, role string) (models.User, error)
	Login(ctx context.Context, email, password string) (string, error)
}

func Register(s AuthService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req dto.RegisterRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeAPIError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request")
			return
		}

		user, err := s.Register(r.Context(), req.Email, req.Password, req.Role)
		if err != nil {
			switch {
			case errors.Is(err, authservice.ErrInvalidRequest):
				writeAPIError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request")
			case errors.Is(err, authservice.ErrEmailAlreadyUsed):
				writeAPIError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request")
			default:
				writeAPIError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
			}
			return
		}

		resp := dto.RegisterResponse{
			User: dto.UserResponse{
				ID:        user.ID,
				Email:     user.Email,
				Role:      user.Role,
				CreatedAt: user.CreatedAt.Format(time.RFC3339),
			},
		}
		writeJSON(w, http.StatusCreated, resp)
	}
}

func Login(s AuthService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req dto.LoginRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeAPIError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request")
			return
		}

		token, err := s.Login(r.Context(), req.Email, req.Password)
		if err != nil {
			switch {
			case errors.Is(err, authservice.ErrInvalidRequest):
				writeAPIError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request")
			case errors.Is(err, authservice.ErrInvalidCredential):
				writeAPIError(w, http.StatusUnauthorized, "UNAUTHORIZED", "invalid email or password")
			default:
				writeAPIError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
			}
			return
		}

		writeJSON(w, http.StatusOK, dto.TokenResponse{Token: token})
	}
}

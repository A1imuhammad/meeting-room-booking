package services

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"meeting-room-booking/internal/domain/models"
	jwthelper "meeting-room-booking/internal/jwt"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidRequest    = errors.New("invalid request")
	ErrEmailAlreadyUsed  = errors.New("email already used")
	ErrInvalidCredential = errors.New("invalid email or password")
)

type UserRepo interface {
	Create(ctx context.Context, user models.User) (models.User, error)
	GetByEmail(ctx context.Context, email string) (models.User, error)
}

type AuthService struct {
	repo      UserRepo
	log       *slog.Logger
	jwtSecret string
	jwtTTL    time.Duration
}

func NewAuthService(repo UserRepo, log *slog.Logger, jwtSecret string, jwtTTL time.Duration) *AuthService {
	return &AuthService{
		repo:      repo,
		log:       log,
		jwtSecret: jwtSecret,
		jwtTTL:    jwtTTL,
	}
}

func (s *AuthService) Register(ctx context.Context, email, password, role string) (models.User, error) {
	const op = "services.AuthService.Register"

	email = normalizeEmail(email)
	password = strings.TrimSpace(password)
	role = strings.ToLower(strings.TrimSpace(role))

	log := s.log.With(slog.String("op", op), slog.String("email", email))
	log.Info("registering user")

	if !isValidEmail(email) || len(password) < 6 || !isValidRole(role) {
		log.Error("failed to register user", slog.String("err", "invalid email, password or role"))
		return models.User{}, ErrInvalidRequest
	}

	passHash, err := hashPassword(password)
	if err != nil {
		log.Error("failed to register user", slog.String("err", err.Error()))
		return models.User{}, fmt.Errorf("%s: %w", op, err)
	}

	user := models.User{
		ID:       uuid.NewString(),
		Email:    email,
		Role:     role,
		PassHash: passHash,
	}

	user, err = s.repo.Create(ctx, user)
	if err != nil {
		if err.Error() == "email already exists" {
			log.Error("failed to register user", slog.String("err", err.Error()))
			return models.User{}, ErrEmailAlreadyUsed
		}
		log.Error("failed to register user", slog.String("err", err.Error()))
		return models.User{}, fmt.Errorf("%s: %w", op, err)
	}

	log.Info("user registered", slog.String("userID", user.ID))
	return user, nil
}

func (s *AuthService) Login(ctx context.Context, email, password string) (string, error) {
	const op = "services.AuthService.Login"

	email = normalizeEmail(email)
	password = strings.TrimSpace(password)

	log := s.log.With(slog.String("op", op), slog.String("email", email))
	log.Info("logging in user")

	if !isValidEmail(email) || password == "" {
		log.Error("failed to login user", slog.String("err", "invalid email or password"))
		return "", ErrInvalidRequest
	}

	user, err := s.repo.GetByEmail(ctx, email)
	if err != nil {
		log.Error("failed to login user", slog.String("err", err.Error()))
		return "", ErrInvalidCredential
	}

	if !checkPassword(password, user.PassHash) {
		log.Error("failed to login user", slog.String("err", "invalid password"))
		return "", ErrInvalidCredential
	}

	token, err := jwthelper.NewToken(user, s.jwtTTL, s.jwtSecret)
	if err != nil {
		log.Error("failed to generate token", slog.String("err", err.Error()))
		return "", fmt.Errorf("%s: %w", op, err)
	}

	log.Info("user logged in", slog.String("userID", user.ID))
	return token, nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func isValidEmail(email string) bool {
	if email == "" {
		return false
	}
	if !strings.Contains(email, "@") {
		return false
	}
	parts := strings.Split(email, "@")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return false
	}
	return true
}

func isValidRole(role string) bool {
	return role == "admin" || role == "user"
}

func hashPassword(password string) ([]byte, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}

	hash := sha256.Sum256(append(salt, []byte(password)...))
	res := "sha256$" + base64.RawStdEncoding.EncodeToString(salt) + "$" + base64.RawStdEncoding.EncodeToString(hash[:])
	return []byte(res), nil
}

func checkPassword(password string, stored []byte) bool {
	parts := strings.Split(string(stored), "$")
	if len(parts) != 3 || parts[0] != "sha256" {
		return false
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[1])
	if err != nil {
		return false
	}

	expectedHash, err := base64.RawStdEncoding.DecodeString(parts[2])
	if err != nil {
		return false
	}

	actualHash := sha256.Sum256(append(salt, []byte(password)...))
	if len(expectedHash) != len(actualHash) {
		return false
	}

	return subtle.ConstantTimeCompare(expectedHash, actualHash[:]) == 1
}

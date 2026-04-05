package services

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"meeting-room-booking/internal/domain/models"
	"testing"
	"time"
)

type authUserRepoMock struct {
	createFn     func(ctx context.Context, user models.User) (models.User, error)
	getByEmailFn func(ctx context.Context, email string) (models.User, error)
}

func (m authUserRepoMock) Create(ctx context.Context, user models.User) (models.User, error) {
	return m.createFn(ctx, user)
}

func (m authUserRepoMock) GetByEmail(ctx context.Context, email string) (models.User, error) {
	return m.getByEmailFn(ctx, email)
}

func authTestLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestAuthServiceRegisterValidation(t *testing.T) {
	svc := NewAuthService(authUserRepoMock{
		createFn: func(ctx context.Context, user models.User) (models.User, error) { return user, nil },
		getByEmailFn: func(ctx context.Context, email string) (models.User, error) {
			return models.User{}, nil
		},
	}, authTestLogger(), "secret", time.Hour)

	_, err := svc.Register(context.Background(), "bad-email", "12345", "admin")
	if err == nil {
		t.Fatalf("expected validation error")
	}

	_, err = svc.Register(context.Background(), "user@example.com", "123456", "bad-role")
	if err == nil {
		t.Fatalf("expected role validation error")
	}
}

func TestAuthServiceRegisterAndLoginSuccess(t *testing.T) {
	var stored models.User
	svc := NewAuthService(authUserRepoMock{
		createFn: func(ctx context.Context, user models.User) (models.User, error) {
			user.CreatedAt = time.Now().UTC()
			stored = user
			return user, nil
		},
		getByEmailFn: func(ctx context.Context, email string) (models.User, error) {
			return stored, nil
		},
	}, authTestLogger(), "secret", time.Hour)

	user, err := svc.Register(context.Background(), "user@example.com", "123456", "admin")
	if err != nil {
		t.Fatalf("unexpected register error: %v", err)
	}
	if user.Role != "admin" {
		t.Fatalf("expected admin role")
	}

	token, err := svc.Login(context.Background(), "user@example.com", "123456")
	if err != nil {
		t.Fatalf("unexpected login error: %v", err)
	}
	if token == "" {
		t.Fatalf("expected non-empty token")
	}
}

func TestAuthServiceLoginInvalidCredentials(t *testing.T) {
	svc := NewAuthService(authUserRepoMock{
		createFn: func(ctx context.Context, user models.User) (models.User, error) { return user, nil },
		getByEmailFn: func(ctx context.Context, email string) (models.User, error) {
			return models.User{}, errors.New("not found")
		},
	}, authTestLogger(), "secret", time.Hour)

	_, err := svc.Login(context.Background(), "user@example.com", "123456")
	if err == nil {
		t.Fatalf("expected invalid credential error")
	}
}

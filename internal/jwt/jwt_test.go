package jwt

import (
	"meeting-room-booking/internal/domain/models"
	"testing"
	"time"
)

func TestNewToken(t *testing.T) {
	token, err := NewToken(models.User{
		ID:    "u1",
		Email: "user@example.com",
		Role:  "user",
	}, time.Hour, "secret")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if token == "" {
		t.Fatalf("expected non-empty token")
	}
}

package conference

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrUnavailable = errors.New("conference service unavailable")
	ErrBadResponse = errors.New("conference service returned invalid response")
)

type ctxKey string

const (
	mockModeCtxKey      ctxKey = "conference_mock_mode"
	failAfterLinkCtxKey ctxKey = "conference_fail_after_link"
)

func WithMockMode(ctx context.Context, mode string) context.Context {
	return context.WithValue(ctx, mockModeCtxKey, strings.ToLower(strings.TrimSpace(mode)))
}

func WithFailAfterLink(ctx context.Context, fail bool) context.Context {
	return context.WithValue(ctx, failAfterLinkCtxKey, fail)
}

func FailAfterLinkFromContext(ctx context.Context) bool {
	v, ok := ctx.Value(failAfterLinkCtxKey).(bool)
	return ok && v
}

type Service interface {
	CreateLink(ctx context.Context, userID, slotID string) (string, error)
}

type MockService struct{}

func NewMockService() *MockService {
	return &MockService{}
}

func (m *MockService) CreateLink(ctx context.Context, userID, slotID string) (string, error) {
	mode, _ := ctx.Value(mockModeCtxKey).(string)
	switch mode {
	case "unavailable":
		return "", ErrUnavailable
	case "bad_response":
		return "", ErrBadResponse
	case "timeout":
		select {
		case <-time.After(2 * time.Second):
			return "", ErrUnavailable
		case <-ctx.Done():
			return "", ErrUnavailable
		}
	}

	return fmt.Sprintf("https://conference.mock/%s", uuid.NewString()), nil
}

package conference

import (
	"context"
	"testing"
)

func TestMockServiceModes(t *testing.T) {
	svc := NewMockService()

	_, err := svc.CreateLink(WithMockMode(context.Background(), "unavailable"), "u1", "s1")
	if err == nil {
		t.Fatalf("expected unavailable error")
	}

	_, err = svc.CreateLink(WithMockMode(context.Background(), "bad_response"), "u1", "s1")
	if err == nil {
		t.Fatalf("expected bad response error")
	}

	link, err := svc.CreateLink(context.Background(), "u1", "s1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if link == "" {
		t.Fatalf("expected link")
	}
}

func TestFailAfterLinkFlag(t *testing.T) {
	ctx := WithFailAfterLink(context.Background(), true)
	if !FailAfterLinkFromContext(ctx) {
		t.Fatalf("expected fail-after-link=true")
	}
}

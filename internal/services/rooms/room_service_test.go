package services

import (
	"context"
	"io"
	"log/slog"
	"meeting-room-booking/internal/domain/models"
	"testing"
)

type roomRepoMock struct {
	createFn func(ctx context.Context, room models.Room) (models.Room, error)
	listFn   func(ctx context.Context) ([]models.Room, error)
}

func (m roomRepoMock) ListRooms(ctx context.Context) ([]models.Room, error) {
	return m.listFn(ctx)
}

func (m roomRepoMock) CreateRoom(ctx context.Context, room models.Room) (models.Room, error) {
	return m.createFn(ctx, room)
}

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestRoomServiceCreateRoomValidation(t *testing.T) {
	service := NewRoomService(roomRepoMock{
		createFn: func(ctx context.Context, room models.Room) (models.Room, error) { return room, nil },
		listFn:   func(ctx context.Context) ([]models.Room, error) { return nil, nil },
	}, testLogger())

	_, err := service.CreateRoom(context.Background(), "", nil, intPtr(2))
	if err == nil {
		t.Fatalf("expected error for empty room name")
	}

	_, err = service.CreateRoom(context.Background(), "A", nil, intPtr(0))
	if err == nil {
		t.Fatalf("expected error for non-positive capacity")
	}
}

func TestRoomServiceCreateRoomSuccess(t *testing.T) {
	service := NewRoomService(roomRepoMock{
		createFn: func(ctx context.Context, room models.Room) (models.Room, error) {
			if room.ID == "" {
				t.Fatalf("expected generated room ID")
			}
			return room, nil
		},
		listFn: func(ctx context.Context) ([]models.Room, error) { return nil, nil },
	}, testLogger())

	room, err := service.CreateRoom(context.Background(), "Room A", nil, intPtr(10))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if room.Name != "Room A" {
		t.Fatalf("unexpected room name: %s", room.Name)
	}
}

func intPtr(v int) *int { return &v }

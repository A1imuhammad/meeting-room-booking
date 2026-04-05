package services

import (
	"context"
	"io"
	"log/slog"
	"meeting-room-booking/internal/domain/models"
	"testing"
	"time"
)

type slotRepoMock struct {
	createBatchFn    func(ctx context.Context, slots []models.Slot) error
	getSlotsByDateFn func(ctx context.Context, roomID string, date time.Time) ([]models.Slot, error)
	getAvailFn       func(ctx context.Context, roomID string, date time.Time) ([]models.Slot, error)
}

func (m slotRepoMock) CreateBatch(ctx context.Context, slots []models.Slot) error {
	return m.createBatchFn(ctx, slots)
}

func (m slotRepoMock) GetSlotsByDate(ctx context.Context, roomID string, date time.Time) ([]models.Slot, error) {
	return m.getSlotsByDateFn(ctx, roomID, date)
}

func (m slotRepoMock) GetAvailableSlots(ctx context.Context, roomID string, date time.Time) ([]models.Slot, error) {
	return m.getAvailFn(ctx, roomID, date)
}

type slotScheduleRepoMock struct {
	schedule *models.Schedule
}

func (m slotScheduleRepoMock) GetByRoomID(ctx context.Context, roomID string) (*models.Schedule, error) {
	return m.schedule, nil
}

type slotRoomRepoMock struct {
	exists bool
}

func (m slotRoomRepoMock) RoomExists(ctx context.Context, roomID string) (bool, error) {
	return m.exists, nil
}

func slotTestLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestSlotServiceRoomNotFound(t *testing.T) {
	svc := NewSlotService(slotRepoMock{}, slotScheduleRepoMock{}, slotRoomRepoMock{exists: false}, slotTestLogger())
	_, err := svc.GetAvailableSlots(context.Background(), "room-1", time.Now().UTC())
	if err == nil {
		t.Fatalf("expected room not found error")
	}
}

func TestSlotServiceGeneratesSlotsWhenMissing(t *testing.T) {
	generated := false
	targetDate := time.Now().UTC().Add(24 * time.Hour)
	weekday := int(targetDate.Weekday())
	if weekday == 0 {
		weekday = 7
	}

	svc := NewSlotService(slotRepoMock{
		createBatchFn: func(ctx context.Context, slots []models.Slot) error {
			generated = len(slots) > 0
			return nil
		},
		getSlotsByDateFn: func(ctx context.Context, roomID string, date time.Time) ([]models.Slot, error) {
			return nil, nil
		},
		getAvailFn: func(ctx context.Context, roomID string, date time.Time) ([]models.Slot, error) {
			return []models.Slot{{ID: "slot-1", RoomID: roomID}}, nil
		},
	}, slotScheduleRepoMock{
		schedule: &models.Schedule{
			RoomID:     "room-1",
			DaysOfWeek: []int{weekday},
			StartTime:  parseClockTime("09:00"),
			EndTime:    parseClockTime("10:00"),
		},
	}, slotRoomRepoMock{exists: true}, slotTestLogger())

	slots, err := svc.GetAvailableSlots(context.Background(), "room-1", targetDate)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !generated {
		t.Fatalf("expected slots to be generated")
	}
	if len(slots) == 0 {
		t.Fatalf("expected available slots")
	}
}

func parseClockTime(v string) time.Time {
	t, _ := time.Parse("15:04", v)
	return t
}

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

type scheduleRepoMock struct {
	createFn func(ctx context.Context, schedule models.Schedule) (models.Schedule, error)
}

func (m scheduleRepoMock) CreateSchedule(ctx context.Context, schedule models.Schedule) (models.Schedule, error) {
	return m.createFn(ctx, schedule)
}

type scheduleRoomRepoMock struct {
	exists bool
}

func (m scheduleRoomRepoMock) RoomExists(ctx context.Context, roomID string) (bool, error) {
	return m.exists, nil
}

func scheduleTestLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestScheduleServiceCreateScheduleRoomNotFound(t *testing.T) {
	svc := NewScheduleService(scheduleRepoMock{
		createFn: func(ctx context.Context, schedule models.Schedule) (models.Schedule, error) {
			return schedule, nil
		},
	}, scheduleRoomRepoMock{exists: false}, scheduleTestLogger())

	_, err := svc.CreateSchedule(context.Background(), "room-1", []int{1}, parseClock("09:00"), parseClock("10:00"))
	if err == nil {
		t.Fatalf("expected room not found error")
	}
}

func TestScheduleServiceCreateScheduleValidation(t *testing.T) {
	svc := NewScheduleService(scheduleRepoMock{
		createFn: func(ctx context.Context, schedule models.Schedule) (models.Schedule, error) {
			return schedule, nil
		},
	}, scheduleRoomRepoMock{exists: true}, scheduleTestLogger())

	_, err := svc.CreateSchedule(context.Background(), "room-1", []int{8}, parseClock("09:00"), parseClock("10:00"))
	if err == nil {
		t.Fatalf("expected validation error")
	}
}

func TestScheduleServiceCreateScheduleAlreadyExists(t *testing.T) {
	svc := NewScheduleService(scheduleRepoMock{
		createFn: func(ctx context.Context, schedule models.Schedule) (models.Schedule, error) {
			return models.Schedule{}, errors.New("schedule exists")
		},
	}, scheduleRoomRepoMock{exists: true}, scheduleTestLogger())

	_, err := svc.CreateSchedule(context.Background(), "room-1", []int{1}, parseClock("09:00"), parseClock("10:00"))
	if err == nil {
		t.Fatalf("expected schedule exists error")
	}
}

func TestScheduleServiceCreateScheduleSuccess(t *testing.T) {
	svc := NewScheduleService(scheduleRepoMock{
		createFn: func(ctx context.Context, schedule models.Schedule) (models.Schedule, error) {
			return schedule, nil
		},
	}, scheduleRoomRepoMock{exists: true}, scheduleTestLogger())

	schedule, err := svc.CreateSchedule(context.Background(), "room-1", []int{1, 2}, parseClock("09:00"), parseClock("10:00"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if schedule.ID == "" {
		t.Fatalf("expected generated schedule ID")
	}
}

func parseClock(v string) time.Time {
	t, _ := time.Parse("15:04", v)
	return t
}

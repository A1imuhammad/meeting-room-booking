package services

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"meeting-room-booking/internal/domain/models"
	"time"

	"github.com/google/uuid"
)

type ScheduleRepo interface {
	CreateSchedule(ctx context.Context, schedule models.Schedule) (models.Schedule, error)
}

type RoomRepo interface {
	RoomExists(ctx context.Context, roomID string) (bool, error)
}

type ScheduleService struct {
	ScheduleRepo ScheduleRepo
	RoomRepo     RoomRepo
	log          *slog.Logger
}

var (
	ErrScheduleRoomDoesNotExist           = errors.New("room does not exist")
	ErrScheduleAlreadyExists              = errors.New("schedule exists")
	ErrScheduleRoomIDRequired             = errors.New("room ID is required")
	ErrScheduleDaysOfWeekRequired         = errors.New("days of week is required")
	ErrScheduleStartTimeRequired          = errors.New("start time is required")
	ErrScheduleEndTimeRequired            = errors.New("end time is required")
	ErrScheduleStartTimeMustBeBeforeEnd   = errors.New("start time must be less than end time")
	ErrScheduleDurationMustBeAtLeast30Min = errors.New("end time must be at least 30 minutes after start time")
	ErrScheduleDaysOfWeekRange            = errors.New("days of week must be between 1 and 7")
)

func NewScheduleService(scheduleRepo ScheduleRepo, roomRepo RoomRepo, log *slog.Logger) *ScheduleService {
	return &ScheduleService{
		ScheduleRepo: scheduleRepo,
		RoomRepo:     roomRepo,
		log:          log,
	}
}

func (s *ScheduleService) CreateSchedule(
	ctx context.Context,
	roomID string,
	daysOfWeek []int,
	startTime time.Time,
	endTime time.Time,
) (models.Schedule, error) {
	const op = "services.ScheduleService.CreateSchedule"

	log := s.log.With(slog.String("op", op))

	log.Info("creating schedule", slog.String("roomID", roomID))

	isRoomExists, err := s.RoomRepo.RoomExists(ctx, roomID)
	if err != nil {
		log.Error("failed to check room existence", slog.String("err", err.Error()))
		return models.Schedule{}, fmt.Errorf("%s: %w", op, err)
	}
	if !isRoomExists {
		log.Error("failed to create schedule", slog.String("err", "room does not exist"))
		return models.Schedule{}, fmt.Errorf("%s: %w", op, ErrScheduleRoomDoesNotExist)
	}

	err = validateSchedule(log, op, roomID, daysOfWeek, startTime, endTime)
	if err != nil {
		log.Error("failed to create schedule", slog.String("err", err.Error()))
		return models.Schedule{}, fmt.Errorf("%s: %w", op, err)
	}

	schedule := models.Schedule{
		ID:         uuid.NewString(),
		RoomID:     roomID,
		DaysOfWeek: daysOfWeek,
		StartTime:  startTime,
		EndTime:    endTime,
	}

	createdSchedule, err := s.ScheduleRepo.CreateSchedule(ctx, schedule)
	if err != nil {
		if err.Error() == "schedule exists" {
			log.Error("failed to create schedule", slog.String("err", err.Error()))
			return models.Schedule{}, fmt.Errorf("%s: %w", op, ErrScheduleAlreadyExists)
		}
		log.Error("failed to create schedule", slog.String("err", err.Error()))
		return models.Schedule{}, fmt.Errorf("%s: %w", op, err)
	}

	log.Info("schedule created", slog.String("scheduleID", createdSchedule.ID))

	return createdSchedule, nil
}

func validateSchedule(log *slog.Logger, op string, roomID string, daysOfWeek []int, startTime time.Time, endTime time.Time) error {
	if roomID == "" {
		return ErrScheduleRoomIDRequired
	}
	if len(daysOfWeek) == 0 || len(daysOfWeek) > 7 {
		log.Error("failed to create schedule", slog.String("err", "days of week is required"))
		return fmt.Errorf("%s: %w", op, ErrScheduleDaysOfWeekRequired)
	}
	if startTime.IsZero() {
		log.Error("failed to create schedule", slog.String("err", "start time is required"))
		return fmt.Errorf("%s: %w", op, ErrScheduleStartTimeRequired)
	}
	if endTime.IsZero() {
		log.Error("failed to create schedule", slog.String("err", "end time is required"))
		return fmt.Errorf("%s: %w", op, ErrScheduleEndTimeRequired)
	}

	if !startTime.Before(endTime) {
		log.Error("failed to create schedule", slog.String("err", "start time must be less than end time"))
		return fmt.Errorf("%s: %w", op, ErrScheduleStartTimeMustBeBeforeEnd)
	}
	if endTime.Sub(startTime) < 30*time.Minute {
		log.Error("failed to create schedule", slog.String("err", "end time must be at least 30 minutes after start time"))
		return fmt.Errorf("%s: %w", op, ErrScheduleDurationMustBeAtLeast30Min)
	}

	for _, d := range daysOfWeek {
		if d < 1 || d > 7 {
			log.Error("failed to create schedule", slog.String("err", "days of week must be between 1 and 7"))
			return fmt.Errorf("%s: %w", op, ErrScheduleDaysOfWeekRange)
		}
	}

	return nil
}

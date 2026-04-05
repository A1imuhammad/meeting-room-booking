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

type SlotRepo interface {
	CreateBatch(ctx context.Context, slots []models.Slot) error
	GetSlotsByDate(ctx context.Context, roomID string, date time.Time) ([]models.Slot, error)
	GetAvailableSlots(ctx context.Context, roomID string, date time.Time) ([]models.Slot, error)
}

type ScheduleRepo interface {
	GetByRoomID(ctx context.Context, roomID string) (*models.Schedule, error)
}

type RoomRepo interface {
	RoomExists(ctx context.Context, roomID string) (bool, error)
}

type SlotService struct {
	slotRepo     SlotRepo
	scheduleRepo ScheduleRepo
	roomRepo     RoomRepo
	log          *slog.Logger
}

var (
	ErrRoomDoesNotExist = errors.New("room does not exist")
)

func NewSlotService(slotRepo SlotRepo, scheduleRepo ScheduleRepo, roomRepo RoomRepo, log *slog.Logger) *SlotService {
	return &SlotService{
		slotRepo:     slotRepo,
		scheduleRepo: scheduleRepo,
		roomRepo:     roomRepo,
		log:          log,
	}
}

func (s *SlotService) GetAvailableSlots(ctx context.Context, roomID string, date time.Time) ([]models.Slot, error) {
	const op = "services.SlotService.GetAvailableSlots"

	log := s.log.With(slog.String("op", op), slog.String("roomID", roomID))

	exists, err := s.roomRepo.RoomExists(ctx, roomID)
	if err != nil {
		log.Error("failed to check room existence", slog.String("err", err.Error()))
		return nil, err
	}
	if !exists {
		log.Error("failed to get available slots", slog.String("err", "room does not exist"))
		return nil, fmt.Errorf("%s: %w", op, ErrRoomDoesNotExist)
	}

	slots, err := s.slotRepo.GetSlotsByDate(ctx, roomID, date)
	if err != nil {
		log.Error("failed to get available slots", slog.String("err", err.Error()))
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if len(slots) == 0 {
		log.Info("no slots for date, generating", slog.String("date", date.String()))

		schedule, err := s.scheduleRepo.GetByRoomID(ctx, roomID)
		if err != nil {
			return nil, err
		}

		if schedule == nil {
			return []models.Slot{}, nil
		}

		err = s.generateSlotsForDate(ctx, *schedule, date)
		if err != nil {
			return nil, err
		}
	}

	res, err := s.slotRepo.GetAvailableSlots(ctx, roomID, date)
	if err != nil {
		log.Error("failed to get available slots", slog.String("err", err.Error()))
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	log.Info("available slots", slog.Int("count", len(res)))

	return res, nil
}

func (s *SlotService) generateSlotsForDate(ctx context.Context, schedule models.Schedule, date time.Time) error {
	weekday := int(date.Weekday())
	if weekday == 0 {
		weekday = 7
	}

	if !contains(schedule.DaysOfWeek, weekday) {
		return nil
	}

	start := combine(date, schedule.StartTime)
	end := combine(date, schedule.EndTime)

	var slots []models.Slot

	current := start

	for {
		slotEnd := current.Add(30 * time.Minute)

		if slotEnd.After(end) {
			break
		}

		slots = append(slots, models.Slot{
			ID:        uuid.NewString(),
			RoomID:    schedule.RoomID,
			StartTime: current,
			EndTime:   slotEnd,
		})

		current = slotEnd
	}

	return s.slotRepo.CreateBatch(ctx, slots)
}

func contains(days []int, target int) bool {
	for _, d := range days {
		if d == target {
			return true
		}
	}
	return false
}

func combine(date time.Time, t time.Time) time.Time {
	return time.Date(
		date.Year(),
		date.Month(),
		date.Day(),
		t.Hour(),
		t.Minute(),
		0,
		0,
		time.UTC,
	)
}

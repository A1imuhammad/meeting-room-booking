package services

import (
	"context"
	"log/slog"
	"meeting-room-booking/internal/domain/models"
	"time"

	"github.com/google/uuid"
)

type SlotRepo interface {
	CreateBatch(ctx context.Context, slots []models.Slot) error
}

type SlotService struct {
	repo SlotRepo
	log  *slog.Logger
}

func NewSlotService(repo SlotRepo, log *slog.Logger) *SlotService {
	return &SlotService{
		repo: repo,
		log:  log,
	}
}

func (s *SlotService) GenerateSlots(ctx context.Context, schedule models.Schedule) error {
	const op = "services.SlotService.GenerateSlots"

	log := s.log.With(slog.String("op", op), slog.String("room_id", schedule.RoomID))
	log.Info("generating slots")

	var slots []models.Slot

	now := time.Now().UTC()

	for i := 0; i < 7; i++ {
		date := now.AddDate(0, 0, i)

		weekday := int(date.Weekday())
		if weekday == 0 {
			weekday = 7 // Sunday → 7
		}

		if !contains(schedule.DaysOfWeek, weekday) {
			continue
		}

		start := combine(date, schedule.StartTime)
		end := combine(date, schedule.EndTime)

		current := start

		for {
			slotEnd := current.Add(30 * time.Minute)

			// ❗ не выходим за границу schedule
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
	}

	if len(slots) == 0 {
		log.Warn("no slots generated")
		return nil
	}

	err := s.repo.CreateBatch(ctx, slots)
	if err != nil {
		log.Error("failed to save slots", slog.String("err", err.Error()))
		return err
	}

	log.Info("slots generated successfully", slog.Int("count", len(slots)))

	return nil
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
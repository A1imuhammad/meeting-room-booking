package services

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"meeting-room-booking/internal/domain/models"

	"github.com/google/uuid"
)

type RoomRepo interface {
	ListRooms(ctx context.Context) ([]models.Room, error)
	CreateRoom(ctx context.Context, room models.Room) (models.Room, error)
}

type RoomService struct {
	log      *slog.Logger
	RoomRepo RoomRepo
}

var (
	ErrNameRequired           = errors.New("name is required")
	ErrCapacityMustBePositive = errors.New("capacity must be greater than 0")
	ErrRoomIDEmpty            = errors.New("room ID is empty")
)

func NewRoomService(roomRepo RoomRepo, log *slog.Logger) *RoomService {
	return &RoomService{
		RoomRepo: roomRepo,
		log:      log,
	}
}

func (r *RoomService) ListRooms(ctx context.Context) ([]models.Room, error) {
	const op = "services.RoomService.ListRooms"

	log := r.log.With(slog.String("op", op))

	log.Info("listing rooms")

	rooms, err := r.RoomRepo.ListRooms(ctx)
	if err != nil {
		log.Error("failed to list rooms", slog.String("err", err.Error()))
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	log.Info("rooms listed", slog.Int("count", len(rooms)))

	return rooms, nil
}

func (r *RoomService) CreateRoom(
	ctx context.Context,
	name string,
	description *string,
	capacity *int,
) (models.Room, error) {
	const op = "services.RoomService.CreateRoom"

	log := r.log.With(slog.String("op", op))

	log.Info("creating room", slog.String("name", name))

	if name == "" {
		log.Error("failed to create room", slog.String("err", "name is required"))
		return models.Room{}, fmt.Errorf("%s: %w", op, ErrNameRequired)
	}

	if capacity == nil || *capacity <= 0 {
		log.Error("failed to create room",
			slog.String("err", "capacity must be greater than 0"),
		)
		return models.Room{}, fmt.Errorf("%s: %w", op, ErrCapacityMustBePositive)
	}

	room := models.Room{
		ID:          uuid.NewString(),
		Name:        name,
		Description: description,
		Capacity:    capacity,
	}

	res, err := r.RoomRepo.CreateRoom(ctx, room)
	if err != nil {
		log.Error("failed to create room", slog.String("err", err.Error()))
		return models.Room{}, fmt.Errorf("%s: %w", op, err)
	}
	if res.ID == "" {
		log.Error("failed to create room", slog.String("err", "room ID is empty"))
		return models.Room{}, fmt.Errorf("%s: %w", op, ErrRoomIDEmpty)
	}

	log.Info("room created", slog.String("id", res.ID))

	return res, nil
}

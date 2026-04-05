package roomrepo

import (
	"context"
	"fmt"
	"meeting-room-booking/internal/domain/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

type RoomRepo struct {
	pool *pgxpool.Pool
}

func NewRoomRepo(pool *pgxpool.Pool) *RoomRepo {
	return &RoomRepo{
		pool: pool,
	}
}

func (r *RoomRepo) CreateRoom(ctx context.Context, room models.Room) (models.Room, error) {
	query := `
        INSERT INTO rooms (id, name, description, capacity)
        VALUES ($1, $2, $3, $4)
        RETURNING created_at
    `

	err := r.pool.QueryRow(ctx, query,
		room.ID,
		room.Name,
		room.Description,
		room.Capacity,
	).Scan(&room.CreatedAt)
	if err != nil {
		return models.Room{}, err
	}

	return room, nil
}

func (r *RoomRepo) ListRooms(ctx context.Context) ([]models.Room, error) {
	query := `
        SELECT id, name, description, capacity, created_at
        FROM rooms
        ORDER BY created_at DESC
    `

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rooms []models.Room

	for rows.Next() {
		var room models.Room

		err := rows.Scan(
			&room.ID,
			&room.Name,
			&room.Description,
			&room.Capacity,
			&room.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		rooms = append(rooms, room)
	}

	return rooms, nil
}

func (r *RoomRepo) RoomExists(ctx context.Context, roomID string) (bool, error) {
	const op = "repository.RoomRepo.RoomExists"

	query := `
        SELECT EXISTS (
            SELECT 1
            FROM rooms
            WHERE id = $1
        )
    `

	var exists bool

	err := r.pool.QueryRow(ctx, query, roomID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("%s: %w", op, err)
	}

	return exists, nil
}

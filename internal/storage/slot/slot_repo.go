package slot

import (
	"context"
	"fmt"
	"meeting-room-booking/internal/domain/models"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type SlotRepo struct {
	pool *pgxpool.Pool
}

func NewSlotRepo(pool *pgxpool.Pool) *SlotRepo {
	return &SlotRepo{
		pool: pool,
	}
}

func (r *SlotRepo) CreateBatch(ctx context.Context, slots []models.Slot) error {
	const op = "repository.SlotRepo.CreateBatch"

	if len(slots) == 0 {
		return nil
	}

	baseQuery := `
		INSERT INTO slots (id, room_id, start_time, end_time)
		VALUES %s
		ON CONFLICT (room_id, start_time) DO NOTHING
	`

	args := make([]any, 0, len(slots)*4)
	valueStrings := make([]string, 0, len(slots))

	for i, slot := range slots {
		base := i * 4

		valueStrings = append(valueStrings,
			fmt.Sprintf("($%d, $%d, $%d, $%d)",
				base+1, base+2, base+3, base+4),
		)

		args = append(args,
			slot.ID,
			slot.RoomID,
			slot.StartTime,
			slot.EndTime,
		)
	}

	query := fmt.Sprintf(baseQuery, join(valueStrings, ", "))

	_, err := r.pool.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *SlotRepo) GetSlotsByDate(ctx context.Context, roomID string, date time.Time) ([]models.Slot, error) {
	const op = "slot.GetSlotsByDate"
	dayStart := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	dayEnd := dayStart.Add(24 * time.Hour)

	query := `
		SELECT id, room_id, start_time, end_time
		FROM slots
		WHERE room_id = $1
		AND start_time >= $2
		AND start_time < $3
		ORDER BY start_time
	`

	rows, err := r.pool.Query(ctx, query, roomID, dayStart, dayEnd)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var slots []models.Slot

	for rows.Next() {
		var s models.Slot
		if err := rows.Scan(&s.ID, &s.RoomID, &s.StartTime, &s.EndTime); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		slots = append(slots, s)
	}

	return slots, nil
}

func (r *SlotRepo) GetAvailableSlots(ctx context.Context, roomID string, date time.Time) ([]models.Slot, error) {
	const op = "slot.GetAvailableSlots"
	dayStart := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	dayEnd := dayStart.Add(24 * time.Hour)

	query := `
		SELECT s.id, s.room_id, s.start_time, s.end_time
		FROM slots s
		LEFT JOIN bookings b 
			ON s.id = b.slot_id AND b.status = 'active'
		WHERE s.room_id = $1
		AND s.start_time >= $2
		AND s.start_time < $3
		AND b.id IS NULL
		ORDER BY s.start_time
	`

	rows, err := r.pool.Query(ctx, query, roomID, dayStart, dayEnd)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var slots []models.Slot

	for rows.Next() {
		var s models.Slot
		if err := rows.Scan(&s.ID, &s.RoomID, &s.StartTime, &s.EndTime); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		slots = append(slots, s)
	}

	return slots, nil
}

func (r *SlotRepo) GetByID(ctx context.Context, id string) (models.Slot, error) {
	const op = "slot.GetSlotByID"

	query := `
		SELECT id, room_id, start_time, end_time
		FROM slots
		WHERE id = $1
	`

	var slot models.Slot
	if err := r.pool.QueryRow(ctx, query, id).Scan(&slot.ID, &slot.RoomID, &slot.StartTime, &slot.EndTime); err != nil {
		return models.Slot{}, fmt.Errorf("%s: %w", op, err)
	}

	return slot, nil
}

func join(parts []string, sep string) string {
	if len(parts) == 0 {
		return ""
	}

	result := parts[0]
	for i := 1; i < len(parts); i++ {
		result += sep + parts[i]
	}
	return result
}

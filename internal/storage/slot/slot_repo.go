package slot

import (
	"context"
	"fmt"
	"meeting-room-booking/internal/domain/models"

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

	query := `
		INSERT INTO slots (id, room_id, start_time, end_time)
		VALUES 
	`

	args := make([]any, 0, len(slots)*4)
	valueStrings := make([]string, 0, len(slots))

	for i, slot := range slots {
		// ($1, $2, $3, $4), ($5, $6, $7, $8) ...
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

	query += join(valueStrings, ", ")

	_, err := r.pool.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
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
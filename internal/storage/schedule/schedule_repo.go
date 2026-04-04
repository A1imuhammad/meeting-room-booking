package schedulerepo

import (
	"context"
	"fmt"
	"meeting-room-booking/internal/domain/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ScheduleRepo struct {
	pool *pgxpool.Pool
}

func NewScheduleRepo(pool *pgxpool.Pool) *ScheduleRepo {
	return &ScheduleRepo{
		pool: pool,
	}
}

func (s *ScheduleRepo) CreateSchedule(ctx context.Context, schedule models.Schedule) (models.Schedule, error) {
	const op = "schedulerepo.CreateSchedule"

	query := `
		INSERT INTO schedules (id, room_id, days_of_week, start_time, end_time)
		VALUES ($1, $2, $3, $4, $5)
	`

	_, err := s.pool.Exec(ctx, query,
		schedule.ID,
		schedule.RoomID,
		schedule.DaysOfWeek,
		schedule.StartTime,
		schedule.EndTime,
	)
	if err != nil {
		return models.Schedule{}, fmt.Errorf("%s: %w", op, err)
	}

	return schedule, nil
}

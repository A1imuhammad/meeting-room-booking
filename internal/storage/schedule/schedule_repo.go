package schedulerepo

import (
	"context"
	"errors"
	"fmt"
	"meeting-room-booking/internal/domain/models"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrScheduleExists = errors.New("schedule exists")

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
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return models.Schedule{}, ErrScheduleExists
		}
		return models.Schedule{}, fmt.Errorf("%s: %w", op, err)
	}

	return schedule, nil
}

func (s *ScheduleRepo) GetByRoomID(ctx context.Context, roomID string) (*models.Schedule, error) {
	const op = "schedulerepo.GetByRoomID"

	query := `
		SELECT id, room_id, days_of_week, start_time, end_time
		FROM schedules
		WHERE room_id = $1
	`

	var schedule models.Schedule

	err := s.pool.QueryRow(ctx, query, roomID).
		Scan(
			&schedule.ID,
			&schedule.RoomID,
			&schedule.DaysOfWeek,
			&schedule.StartTime,
			&schedule.EndTime,
		)

	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &schedule, nil
}

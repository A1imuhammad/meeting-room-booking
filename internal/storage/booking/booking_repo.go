package bookingrepo

import (
	"context"
	"errors"
	"fmt"
	"meeting-room-booking/internal/domain/models"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type BookingRepo struct {
	pool *pgxpool.Pool
}

func NewBookingRepo(pool *pgxpool.Pool) *BookingRepo {
	return &BookingRepo{pool: pool}
}

var (
	ErrSlotAlreadyBooked = errors.New("slot already booked")
	ErrBookingNotFound   = errors.New("booking not found")
	ErrBookingForbidden  = errors.New("forbidden booking cancel")
)

func (r *BookingRepo) Create(ctx context.Context, booking models.Booking) (models.Booking, error) {
	const op = "repository.BookingRepo.Create"

	query := `
		INSERT INTO bookings (id, user_id, slot_id, status, conference_link)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING created_at
	`

	err := r.pool.QueryRow(ctx, query,
		booking.ID,
		booking.UserID,
		booking.SlotID,
		booking.Status,
		booking.ConferenceLink,
	).Scan(&booking.CreatedAt)
	if err != nil {
		if strings.Contains(err.Error(), "unique_active_booking_per_slot") {
			return models.Booking{}, ErrSlotAlreadyBooked
		}
		return models.Booking{}, fmt.Errorf("%s: %w", op, err)
	}

	return booking, nil
}

func (r *BookingRepo) IsSlotAvailable(ctx context.Context, slotID string) (bool, error) {
	const op = "repository.BookingRepo.IsSlotAvailable"

	query := `
		SELECT NOT EXISTS (
			SELECT 1
			FROM bookings
			WHERE slot_id = $1
			  AND status = 'active'
		)
	`

	var isAvailable bool
	if err := r.pool.QueryRow(ctx, query, slotID).Scan(&isAvailable); err != nil {
		return false, fmt.Errorf("%s: %w", op, err)
	}

	return isAvailable, nil
}

func (r *BookingRepo) Cancel(ctx context.Context, bookingID string, userID string) (models.Booking, error) {
	const op = "repository.BookingRepo.Cancel"

	query := `
		UPDATE bookings
		SET status = 'cancelled'
		WHERE id = $1 AND user_id = $2
		RETURNING id, user_id, slot_id, status, conference_link, created_at
	`

	var b models.Booking

	err := r.pool.QueryRow(ctx, query, bookingID, userID).
		Scan(&b.ID, &b.UserID, &b.SlotID, &b.Status, &b.ConferenceLink, &b.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			exists, existsErr := r.bookingExists(ctx, bookingID)
			if existsErr != nil {
				return models.Booking{}, fmt.Errorf("%s: %w", op, existsErr)
			}
			if exists {
				return models.Booking{}, ErrBookingForbidden
			}
			return models.Booking{}, ErrBookingNotFound
		}
		return models.Booking{}, fmt.Errorf("%s: %w", op, err)
	}

	return b, nil
}

func (r *BookingRepo) bookingExists(ctx context.Context, bookingID string) (bool, error) {
	const op = "repository.BookingRepo.bookingExists"

	query := `
		SELECT EXISTS (
			SELECT 1
			FROM bookings
			WHERE id = $1
		)
	`

	var exists bool
	if err := r.pool.QueryRow(ctx, query, bookingID).Scan(&exists); err != nil {
		return false, fmt.Errorf("%s: %w", op, err)
	}

	return exists, nil
}

func (r *BookingRepo) GetMy(ctx context.Context, userID string) ([]models.Booking, error) {
	query := `
		SELECT b.id, b.user_id, b.slot_id, b.status, b.conference_link, b.created_at
		FROM bookings b
		JOIN slots s ON b.slot_id = s.id
		WHERE b.user_id = $1
		AND s.start_time >= NOW()
		ORDER BY s.start_time
	`

	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []models.Booking

	for rows.Next() {
		var b models.Booking
		if err := rows.Scan(&b.ID, &b.UserID, &b.SlotID, &b.Status, &b.ConferenceLink, &b.CreatedAt); err != nil {
			return nil, err
		}
		res = append(res, b)
	}

	return res, nil
}

func (r *BookingRepo) List(ctx context.Context, limit, offset int) ([]models.Booking, int, error) {
	var total int

	err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM bookings`).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := `
		SELECT id, user_id, slot_id, status, conference_link, created_at
		FROM bookings
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var res []models.Booking

	for rows.Next() {
		var b models.Booking
		if err := rows.Scan(&b.ID, &b.UserID, &b.SlotID, &b.Status, &b.ConferenceLink, &b.CreatedAt); err != nil {
			return nil, 0, err
		}
		res = append(res, b)
	}

	return res, total, nil
}

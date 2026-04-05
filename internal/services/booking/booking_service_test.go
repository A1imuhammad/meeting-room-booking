package services

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"meeting-room-booking/internal/domain/models"
	"testing"
	"time"
)

type bookingRepoMock struct {
	createFn      func(ctx context.Context, booking models.Booking) (models.Booking, error)
	isAvailableFn func(ctx context.Context, slotID string) (bool, error)
	cancelFn      func(ctx context.Context, bookingID string, userID string) (models.Booking, error)
	getMyFn       func(ctx context.Context, userID string) ([]models.Booking, error)
	listFn        func(ctx context.Context, limit, offset int) ([]models.Booking, int, error)
}

func (m bookingRepoMock) Create(ctx context.Context, booking models.Booking) (models.Booking, error) {
	return m.createFn(ctx, booking)
}
func (m bookingRepoMock) IsSlotAvailable(ctx context.Context, slotID string) (bool, error) {
	return m.isAvailableFn(ctx, slotID)
}
func (m bookingRepoMock) Cancel(ctx context.Context, bookingID string, userID string) (models.Booking, error) {
	return m.cancelFn(ctx, bookingID, userID)
}
func (m bookingRepoMock) GetMy(ctx context.Context, userID string) ([]models.Booking, error) {
	return m.getMyFn(ctx, userID)
}
func (m bookingRepoMock) List(ctx context.Context, limit, offset int) ([]models.Booking, int, error) {
	return m.listFn(ctx, limit, offset)
}

type bookingSlotRepoMock struct {
	getByIDFn func(ctx context.Context, slotID string) (models.Slot, error)
}

func (m bookingSlotRepoMock) GetByID(ctx context.Context, slotID string) (models.Slot, error) {
	return m.getByIDFn(ctx, slotID)
}

func bookingTestLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestBookingServiceCreateValidation(t *testing.T) {
	svc := NewBookingService(bookingRepoMock{
		createFn: func(ctx context.Context, booking models.Booking) (models.Booking, error) {
			return booking, nil
		},
		isAvailableFn: func(ctx context.Context, slotID string) (bool, error) { return true, nil },
		cancelFn: func(ctx context.Context, bookingID string, userID string) (models.Booking, error) {
			return models.Booking{}, nil
		},
		getMyFn: func(ctx context.Context, userID string) ([]models.Booking, error) { return nil, nil },
		listFn:  func(ctx context.Context, limit, offset int) ([]models.Booking, int, error) { return nil, 0, nil },
	}, bookingSlotRepoMock{
		getByIDFn: func(ctx context.Context, slotID string) (models.Slot, error) {
			return models.Slot{ID: slotID, StartTime: time.Now().UTC().Add(-time.Hour)}, nil
		},
	}, nil, bookingTestLogger())

	_, err := svc.Create(context.Background(), "u1", "s1", false)
	if err == nil {
		t.Fatalf("expected invalid request for past slot")
	}
}

func TestBookingServiceCreateSlotAlreadyBooked(t *testing.T) {
	svc := NewBookingService(bookingRepoMock{
		createFn: func(ctx context.Context, booking models.Booking) (models.Booking, error) {
			return booking, nil
		},
		isAvailableFn: func(ctx context.Context, slotID string) (bool, error) { return false, nil },
		cancelFn: func(ctx context.Context, bookingID string, userID string) (models.Booking, error) {
			return models.Booking{}, nil
		},
		getMyFn: func(ctx context.Context, userID string) ([]models.Booking, error) { return nil, nil },
		listFn:  func(ctx context.Context, limit, offset int) ([]models.Booking, int, error) { return nil, 0, nil },
	}, bookingSlotRepoMock{
		getByIDFn: func(ctx context.Context, slotID string) (models.Slot, error) {
			return models.Slot{ID: slotID, StartTime: time.Now().UTC().Add(time.Hour)}, nil
		},
	}, nil, bookingTestLogger())

	_, err := svc.Create(context.Background(), "u1", "s1", false)
	if err == nil {
		t.Fatalf("expected slot already booked error")
	}
}

func TestBookingServiceCreateSuccess(t *testing.T) {
	svc := NewBookingService(bookingRepoMock{
		createFn: func(ctx context.Context, booking models.Booking) (models.Booking, error) {
			booking.CreatedAt = time.Now().UTC()
			return booking, nil
		},
		isAvailableFn: func(ctx context.Context, slotID string) (bool, error) { return true, nil },
		cancelFn: func(ctx context.Context, bookingID string, userID string) (models.Booking, error) {
			return models.Booking{}, nil
		},
		getMyFn: func(ctx context.Context, userID string) ([]models.Booking, error) { return nil, nil },
		listFn:  func(ctx context.Context, limit, offset int) ([]models.Booking, int, error) { return nil, 0, nil },
	}, bookingSlotRepoMock{
		getByIDFn: func(ctx context.Context, slotID string) (models.Slot, error) {
			return models.Slot{ID: slotID, StartTime: time.Now().UTC().Add(time.Hour)}, nil
		},
	}, nil, bookingTestLogger())

	booking, err := svc.Create(context.Background(), "u1", "s1", false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if booking.ID == "" {
		t.Fatalf("expected booking ID")
	}
}

func TestBookingServiceCancelMapsNotFound(t *testing.T) {
	svc := NewBookingService(bookingRepoMock{
		createFn:      func(ctx context.Context, booking models.Booking) (models.Booking, error) { return booking, nil },
		isAvailableFn: func(ctx context.Context, slotID string) (bool, error) { return true, nil },
		cancelFn: func(ctx context.Context, bookingID string, userID string) (models.Booking, error) {
			return models.Booking{}, errors.New("booking not found")
		},
		getMyFn: func(ctx context.Context, userID string) ([]models.Booking, error) { return nil, nil },
		listFn:  func(ctx context.Context, limit, offset int) ([]models.Booking, int, error) { return nil, 0, nil },
	}, bookingSlotRepoMock{
		getByIDFn: func(ctx context.Context, slotID string) (models.Slot, error) {
			return models.Slot{}, nil
		},
	}, nil, bookingTestLogger())

	_, err := svc.Cancel(context.Background(), "b1", "u1")
	if err == nil {
		t.Fatalf("expected error")
	}
}

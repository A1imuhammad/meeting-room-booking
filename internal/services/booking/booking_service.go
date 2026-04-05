package services

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"meeting-room-booking/internal/domain/models"
	conference "meeting-room-booking/internal/services/conference"
	"time"

	"github.com/google/uuid"
)

var (
	ErrSlotNotFound                 = errors.New("slot not found")
	ErrInvalidRequest               = errors.New("invalid request")
	ErrSlotAlreadyBooked2           = errors.New("slot already booked")
	ErrBookingNotFound              = errors.New("booking not found")
	ErrBookingForbidden             = errors.New("forbidden booking cancel")
	ErrConferenceServiceUnavailable = errors.New("conference service unavailable")
	ErrConferenceBadResponse        = errors.New("conference service bad response")
	ErrBookingFailedAfterLink       = errors.New("booking failed after conference link creation")
)

type BookingRepo interface {
	Create(ctx context.Context, booking models.Booking) (models.Booking, error)
	IsSlotAvailable(ctx context.Context, slotID string) (bool, error)
	Cancel(ctx context.Context, bookingID string, userID string) (models.Booking, error)
	GetMy(ctx context.Context, userID string) ([]models.Booking, error)
	List(ctx context.Context, limit, offset int) ([]models.Booking, int, error)
}

type SlotRepo interface {
	GetByID(ctx context.Context, slotID string) (models.Slot, error)
}

type BookingService struct {
	repo       BookingRepo
	slotRepo   SlotRepo
	conference conference.Service
	log        *slog.Logger
}

func NewBookingService(repo BookingRepo, slotRepo SlotRepo, conferenceService conference.Service, log *slog.Logger) *BookingService {
	return &BookingService{
		repo:       repo,
		slotRepo:   slotRepo,
		conference: conferenceService,
		log:        log,
	}
}

func (s *BookingService) Create(ctx context.Context, userID, slotID string, withLink bool) (models.Booking, error) {
	const op = "services.BookingService.Create"

	log := s.log.With(slog.String("op", op), slog.String("userID", userID), slog.String("slotID", slotID))

	log.Info("creating booking")

	slot, err := s.slotRepo.GetByID(ctx, slotID)
	if err != nil {
		log.Error("failed to create booking", slog.String("err", err.Error()))
		return models.Booking{}, ErrSlotNotFound
	}

	if slot.StartTime.Before(time.Now().UTC()) {
		log.Error("failed to create booking", slog.String("err", "slot is in the past"))
		return models.Booking{}, ErrInvalidRequest
	}

	isAvailable, err := s.repo.IsSlotAvailable(ctx, slotID)
	if err != nil {
		log.Error("failed to check slot availability", slog.String("err", err.Error()))
		return models.Booking{}, err
	}
	if !isAvailable {
		log.Error("failed to create booking", slog.String("err", "slot already booked"))
		return models.Booking{}, ErrSlotAlreadyBooked2
	}

	conferenceLink := ""
	if withLink {
		if s.conference == nil {
			log.Error("conference service is not configured")
			return models.Booking{}, ErrConferenceServiceUnavailable
		}

		link, confErr := s.conference.CreateLink(ctx, userID, slotID)
		if confErr != nil {
			if errors.Is(confErr, conference.ErrUnavailable) {
				log.Error("conference service unavailable", slog.String("err", confErr.Error()))
				return models.Booking{}, ErrConferenceServiceUnavailable
			}
			if errors.Is(confErr, conference.ErrBadResponse) {
				log.Error("conference service bad response", slog.String("err", confErr.Error()))
				return models.Booking{}, ErrConferenceBadResponse
			}
			log.Error("conference service failed", slog.String("err", confErr.Error()))
			return models.Booking{}, ErrConferenceServiceUnavailable
		}
		conferenceLink = link

		if conference.FailAfterLinkFromContext(ctx) {
			log.Error("simulated failure after conference link creation")
			return models.Booking{}, ErrBookingFailedAfterLink
		}
	}

	booking := models.Booking{
		ID:             uuid.NewString(),
		UserID:         userID,
		SlotID:         slotID,
		Status:         "active",
		ConferenceLink: conferenceLink,
	}

	res, err := s.repo.Create(ctx, booking)
	if err != nil {
		if errors.Is(err, ErrSlotAlreadyBooked2) || err.Error() == "slot already booked" {
			log.Error("failed to create booking", slog.String("err", err.Error()))
			return models.Booking{}, ErrSlotAlreadyBooked2
		}
		log.Error("failed to create booking", slog.String("err", err.Error()))
		return models.Booking{}, err
	}
	log.Info("booking created", slog.String("bookingID", res.ID))

	return res, nil
}

func (s *BookingService) Cancel(ctx context.Context, bookingID, userID string) (models.Booking, error) {
	const op = "services.BookingService.Cancel"

	log := s.log.With(slog.String("op", op), slog.String("bookingID", bookingID), slog.String("userID", userID))

	log.Info("cancelling booking")

	res, err := s.repo.Cancel(ctx, bookingID, userID)
	if err != nil {
		if err.Error() == "booking not found" {
			log.Error("failed to cancel booking", slog.String("err", err.Error()))
			return models.Booking{}, ErrBookingNotFound
		}
		if err.Error() == "forbidden booking cancel" {
			log.Error("failed to cancel booking", slog.String("err", err.Error()))
			return models.Booking{}, ErrBookingForbidden
		}
		log.Error("failed to cancel booking", slog.String("err", err.Error()))
		return models.Booking{}, fmt.Errorf("%s: %w", op, err)
	}

	log.Info("booking cancelled", slog.String("bookingID", res.ID))
	return res, nil
}

func (s *BookingService) My(ctx context.Context, userID string) ([]models.Booking, error) {
	const op = "services.BookingService.My"

	log := s.log.With(slog.String("op", op), slog.String("userID", userID))

	log.Info("getting my bookings")
	res, err := s.repo.GetMy(ctx, userID)
	if err != nil {
		log.Error("failed to get my bookings", slog.String("err", err.Error()))
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	log.Info("my bookings", slog.Int("count", len(res)))
	return res, nil
}

func (s *BookingService) List(ctx context.Context, page, pageSize int) ([]models.Booking, int, error) {
	const op = "services.BookingService.List"

	log := s.log.With(slog.String("op", op), slog.Int("page", page), slog.Int("pageSize", pageSize))

	log.Info("listing bookings")

	if page < 1 {
		page = 1
	}

	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}

	offset := (page - 1) * pageSize

	bookings, total, err := s.repo.List(ctx, pageSize, offset)
	if err != nil {
		log.Error("failed to list bookings", slog.String("err", err.Error()))
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	log.Info("bookings listed", slog.Int("count", len(bookings)), slog.Int("total", total))

	return bookings, total, nil
}

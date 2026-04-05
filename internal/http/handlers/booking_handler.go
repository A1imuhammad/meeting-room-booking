package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"meeting-room-booking/internal/http/dto"
	"net/http"
	"strconv"
	"time"

	"meeting-room-booking/internal/domain/models"
	"meeting-room-booking/internal/middleware"
	bookingservice "meeting-room-booking/internal/services/booking"
	conference "meeting-room-booking/internal/services/conference"

	"github.com/go-chi/chi/v5"
)

type BookingService interface {
	Create(ctx context.Context, userID, slotID string, withLink bool) (models.Booking, error)
	Cancel(ctx context.Context, bookingID, userID string) (models.Booking, error)
	My(ctx context.Context, userID string) ([]models.Booking, error)
	List(ctx context.Context, page, pageSize int) ([]models.Booking, int, error)
}

// CreateBooking godoc
// @Summary Create booking
// @Tags Bookings
// @Accept json
// @Produce json
// @Param body body dto.CreateBookingRequest true "Create booking request"
// @Success 201 {object} dto.BookingSingleResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 409 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /bookings/create [post]
func CreateBooking(s BookingService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := r.Context().Value(middleware.UserIDCtxKey).(string)
		ctx := conference.WithMockMode(r.Context(), r.Header.Get("X-Conference-Mock-Mode"))
		if r.Header.Get("X-Conference-Fail-After-Link") == "true" {
			ctx = conference.WithFailAfterLink(ctx, true)
		}

		var req dto.CreateBookingRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeAPIError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request")
			return
		}
		if err := validateCreateBookingRequest(req); err != nil {
			writeAPIError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request")
			return
		}

		booking, err := s.Create(ctx, userID, req.SlotID, req.CreateConferenceLink)
		if err != nil {
			status := http.StatusBadRequest
			switch {
			case errors.Is(err, bookingservice.ErrSlotNotFound):
				status = http.StatusNotFound
				writeAPIError(w, status, "SLOT_NOT_FOUND", "slot not found")
			case errors.Is(err, bookingservice.ErrSlotAlreadyBooked2):
				status = http.StatusConflict
				writeAPIError(w, status, "SLOT_ALREADY_BOOKED", "slot is already booked")
			case errors.Is(err, bookingservice.ErrInvalidRequest):
				status = http.StatusBadRequest
				writeAPIError(w, status, "INVALID_REQUEST", "invalid request")
			case errors.Is(err, bookingservice.ErrBookingNotFound):
				status = http.StatusNotFound
				writeAPIError(w, status, "BOOKING_NOT_FOUND", "booking not found")
			case errors.Is(err, bookingservice.ErrBookingForbidden):
				status = http.StatusForbidden
				writeAPIError(w, status, "FORBIDDEN", "cannot cancel another user's booking")
			case errors.Is(err, bookingservice.ErrConferenceServiceUnavailable):
				status = http.StatusInternalServerError
				writeAPIError(w, status, "INTERNAL_ERROR", "internal server error")
			case errors.Is(err, bookingservice.ErrConferenceBadResponse):
				status = http.StatusInternalServerError
				writeAPIError(w, status, "INTERNAL_ERROR", "internal server error")
			case errors.Is(err, bookingservice.ErrBookingFailedAfterLink):
				status = http.StatusInternalServerError
				writeAPIError(w, status, "INTERNAL_ERROR", "internal server error")
			default:
				writeAPIError(w, status, "INVALID_REQUEST", "invalid request")
			}
			return
		}

		writeJSON(w, http.StatusCreated, dto.BookingSingleResponse{
			Booking: mapBookingToDTO(booking),
		})
	}
}

// CancelBooking godoc
// @Summary Cancel booking
// @Tags Bookings
// @Produce json
// @Param bookingId path string true "Booking ID"
// @Success 200 {object} dto.BookingSingleResponse
// @Failure 403 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /bookings/{bookingId}/cancel [post]
func CancelBooking(s BookingService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := r.Context().Value(middleware.UserIDCtxKey).(string)
		req := dto.CancelBookingRequest{
			BookingID: chi.URLParam(r, "bookingId"),
		}

		booking, err := s.Cancel(r.Context(), req.BookingID, userID)
		if err != nil {
			switch {
			case errors.Is(err, bookingservice.ErrBookingForbidden):
				writeAPIError(w, http.StatusForbidden, "FORBIDDEN", "cannot cancel another user's booking")
			case errors.Is(err, bookingservice.ErrBookingNotFound):
				writeAPIError(w, http.StatusNotFound, "BOOKING_NOT_FOUND", "booking not found")
			default:
				writeAPIError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
			}
			return
		}

		writeJSON(w, http.StatusOK, dto.BookingSingleResponse{
			Booking: mapBookingToDTO(booking),
		})
	}
}

// MyBookings godoc
// @Summary List my bookings
// @Tags Bookings
// @Produce json
// @Success 200 {object} dto.BookingListResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /bookings/my [get]
func MyBookings(s BookingService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := r.Context().Value(middleware.UserIDCtxKey).(string)

		res, err := s.My(r.Context(), userID)
		if err != nil {
			writeAPIError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
			return
		}

		items := make([]dto.BookingResponse, 0, len(res))
		items = mapBookingsToDTO(res)

		writeJSON(w, http.StatusOK, dto.BookingListResponse{Bookings: items})
	}
}

// ListBookings godoc
// @Summary List all bookings
// @Tags Bookings
// @Produce json
// @Param page query int false "Page number"
// @Param pageSize query int false "Page size"
// @Success 200 {object} dto.BookingListWithPaginationResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /bookings/list [get]
func ListBookings(s BookingService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		pageSize, _ := strconv.Atoi(r.URL.Query().Get("pageSize"))
		req := dto.BookingListRequest{
			Page:     page,
			PageSize: pageSize,
		}

		if req.Page == 0 {
			req.Page = 1
		}
		if req.PageSize == 0 {
			req.PageSize = 20
		}

		res, total, err := s.List(r.Context(), req.Page, req.PageSize)
		if err != nil {
			writeAPIError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
			return
		}

		items := make([]dto.BookingResponse, 0, len(res))
		items = mapBookingsToDTO(res)

		writeJSON(w, http.StatusOK, dto.BookingListWithPaginationResponse{
			Bookings: items,
			Pagination: dto.PaginationResponse{
				Page:     req.Page,
				PageSize: req.PageSize,
				Total:    total,
			},
		})
	}
}

func mapBookingToDTO(booking models.Booking) dto.BookingResponse {
	return dto.BookingResponse{
		ID:             booking.ID,
		SlotID:         booking.SlotID,
		UserID:         booking.UserID,
		Status:         booking.Status,
		ConferenceLink: booking.ConferenceLink,
		CreatedAt:      booking.CreatedAt.Format(time.RFC3339),
	}
}

func mapBookingsToDTO(bookings []models.Booking) []dto.BookingResponse {
	items := make([]dto.BookingResponse, 0, len(bookings))
	for _, booking := range bookings {
		items = append(items, mapBookingToDTO(booking))
	}
	return items
}

func validateCreateBookingRequest(req dto.CreateBookingRequest) error {
	if req.SlotID == "" {
		return ErrInvalidHandlerRequest
	}
	return nil
}

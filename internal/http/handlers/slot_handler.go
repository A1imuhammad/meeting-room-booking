package handlers

import (
	"context"
	"meeting-room-booking/internal/domain/models"
	"meeting-room-booking/internal/http/dto"
	slotservice "meeting-room-booking/internal/services/slots"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
)

type SlotService interface {
	GetAvailableSlots(ctx context.Context, roomID string, date time.Time) ([]models.Slot, error)
}

// ListSlots godoc
// @Summary List available slots
// @Tags Slots
// @Produce json
// @Param roomId path string true "Room ID"
// @Param date query string true "Date in YYYY-MM-DD"
// @Success 200 {object} dto.SlotsListResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /rooms/{roomId}/slots/list [get]
func ListSlots(slotService SlotService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		roomID := chi.URLParam(r, "roomId")
		req := dto.SlotsListRequest{
			Date: r.URL.Query().Get("date"),
		}

		date, err := validateAndParseSlotsListRequest(req)
		if err != nil {
			writeAPIError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request")
			return
		}

		slots, err := slotService.GetAvailableSlots(r.Context(), roomID, date)
		if err != nil {
			if errorsIsAny(err, slotservice.ErrRoomDoesNotExist) {
				writeAPIError(w, http.StatusNotFound, "ROOM_NOT_FOUND", "room not found")
				return
			}
			writeAPIError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
			return
		}

		items := make([]dto.SlotResponse, 0, len(slots))
		for _, slot := range slots {
			items = append(items, dto.SlotResponse{
				ID:        slot.ID,
				RoomID:    slot.RoomID,
				StartTime: slot.StartTime.Format(time.RFC3339),
				EndTime:   slot.EndTime.Format(time.RFC3339),
			})
		}

		writeJSON(w, http.StatusOK, dto.SlotsListResponse{Slots: items})
	}
}

func validateAndParseSlotsListRequest(req dto.SlotsListRequest) (time.Time, error) {
	if req.Date == "" {
		return time.Time{}, ErrInvalidHandlerRequest
	}

	date, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		return time.Time{}, ErrInvalidHandlerRequest
	}

	return date, nil
}

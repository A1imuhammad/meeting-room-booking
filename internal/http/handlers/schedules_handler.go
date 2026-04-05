package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"meeting-room-booking/internal/domain/models"
	"meeting-room-booking/internal/http/dto"
	scheduleservice "meeting-room-booking/internal/services/schedules"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
)

type ScheduleService interface {
	CreateSchedule(ctx context.Context, roomID string, daysOfWeek []int, startTime time.Time, endTime time.Time) (models.Schedule, error)
}

var (
	ErrEmptyTime         = errors.New("empty time")
	ErrInvalidTimeFormat = errors.New("invalid time format")
)

// CreateSchedule godoc
// @Summary Create room schedule
// @Tags Schedules
// @Accept json
// @Produce json
// @Param roomId path string true "Room ID"
// @Param body body dto.ScheduleRequest true "Schedule request"
// @Success 201 {object} dto.CreateScheduleResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 409 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /rooms/{roomId}/schedule/create [post]
func CreateSchedule(scheduleService ScheduleService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		roomID := chi.URLParam(r, "roomId")

		var req dto.ScheduleRequest

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeAPIError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request")
			return
		}
		if err := validateCreateScheduleRequest(req); err != nil {
			writeAPIError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request")
			return
		}

		startTime, err := parseRequestTime(req.StartTime)
		if err != nil {
			writeAPIError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request")
			return
		}

		endTime, err := parseRequestTime(req.EndTime)
		if err != nil {
			writeAPIError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request")
			return
		}

		schedule, err := scheduleService.CreateSchedule(r.Context(), roomID, req.DaysOfWeek, startTime, endTime)
		if err != nil {
			switch {
			case errors.Is(err, scheduleservice.ErrScheduleRoomDoesNotExist):
				writeAPIError(w, http.StatusNotFound, "ROOM_NOT_FOUND", "room not found")
			case errors.Is(err, scheduleservice.ErrScheduleAlreadyExists):
				writeAPIError(w, http.StatusConflict, "SCHEDULE_EXISTS", "schedule for this room already exists and cannot be changed")
			case errorsIsAny(err,
				scheduleservice.ErrScheduleRoomIDRequired,
				scheduleservice.ErrScheduleDaysOfWeekRequired,
				scheduleservice.ErrScheduleStartTimeRequired,
				scheduleservice.ErrScheduleEndTimeRequired,
				scheduleservice.ErrScheduleStartTimeMustBeBeforeEnd,
				scheduleservice.ErrScheduleDurationMustBeAtLeast30Min,
				scheduleservice.ErrScheduleDaysOfWeekRange,
			):
				writeAPIError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request")
			default:
				writeAPIError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
			}
			return
		}

		resp := dto.CreateScheduleResponse{
			Schedule: dto.ScheduleResponse{
				ID:         schedule.ID,
				RoomID:     schedule.RoomID,
				DaysOfWeek: schedule.DaysOfWeek,
				StartTime:  schedule.StartTime.Format("15:04"),
				EndTime:    schedule.EndTime.Format("15:04"),
			},
		}
		writeJSON(w, http.StatusCreated, resp)
	}
}

func parseRequestTime(raw string) (time.Time, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}, ErrEmptyTime
	}

	layouts := []string{
		"15:04",
		"15:04:05",
		time.RFC3339,
	}

	for _, layout := range layouts {
		t, err := time.Parse(layout, raw)
		if err == nil {
			return t, nil
		}
	}

	return time.Time{}, ErrInvalidTimeFormat
}

func validateCreateScheduleRequest(req dto.ScheduleRequest) error {
	if len(req.DaysOfWeek) == 0 || req.StartTime == "" || req.EndTime == "" {
		return ErrInvalidHandlerRequest
	}
	return nil
}

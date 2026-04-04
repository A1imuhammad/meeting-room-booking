package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"meeting-room-booking/internal/domain/models"
	"meeting-room-booking/internal/http/dto"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
)

type ScheduleService interface {
	CreateSchedule(ctx context.Context, roomID string, daysOfWeek []int, startTime time.Time, endTime time.Time) (models.Schedule, error)
}

type createScheduleResponse struct {
	Schedule dto.ScheduleResponse `json:"schedule"`
}


func CreateSchedule(scheduleService ScheduleService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		roomID := chi.URLParam(r, "roomId")

		var req dto.ScheduleRequest

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}

		startTime, err := parseRequestTime(req.StartTime)
		if err != nil {
			http.Error(w, "invalid startTime format, expected HH:MM or HH:MM:SS", http.StatusBadRequest)
			return
		}

		endTime, err := parseRequestTime(req.EndTime)
		if err != nil {
			http.Error(w, "invalid endTime format, expected HH:MM or HH:MM:SS", http.StatusBadRequest)
			return
		}

		schedule, err := scheduleService.CreateSchedule(r.Context(), roomID, req.DaysOfWeek, startTime, endTime)
		if err != nil {
			http.Error(w, "failed to create schedule", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		resp := createScheduleResponse{
			Schedule: dto.ScheduleResponse{
				ID:         schedule.ID,
				RoomID:     schedule.RoomID,
				DaysOfWeek: schedule.DaysOfWeek,
				StartTime:  schedule.StartTime.Format("15:04"),
				EndTime:    schedule.EndTime.Format("15:04"),
			},
		}
		json.NewEncoder(w).Encode(resp)
	}
}

func parseRequestTime(raw string) (time.Time, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}, errors.New("empty time")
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

	return time.Time{}, errors.New("invalid time format")
}

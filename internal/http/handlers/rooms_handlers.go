package handlers

import (
	"context"
	"encoding/json"
	"meeting-room-booking/internal/domain/models"
	"meeting-room-booking/internal/http/dto"
	"net/http"
)

type RoomService interface {
	ListRooms(ctx context.Context) ([]models.Room, error)
	CreateRoom(ctx context.Context, name string, description *string, capacity *int) (models.Room, error)
}

func CreateRoom(roomService RoomService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		var req dto.RoomRequest

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}


		room, err := roomService.CreateRoom(r.Context(), req.Name, req.Description, req.Capacity)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(room)
	}
}

func ListRooms(roomService RoomService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rooms, err := roomService.ListRooms(r.Context())
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(rooms)
	}
}

package handlers

import (
	"context"
	"encoding/json"
	"meeting-room-booking/internal/domain/models"
	"meeting-room-booking/internal/http/dto"
	roomservice "meeting-room-booking/internal/services/rooms"
	"net/http"
	"time"
)

type RoomService interface {
	ListRooms(ctx context.Context) ([]models.Room, error)
	CreateRoom(ctx context.Context, name string, description *string, capacity *int) (models.Room, error)
}

func CreateRoom(roomService RoomService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req dto.RoomRequest

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeAPIError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request")
			return
		}

		room, err := roomService.CreateRoom(r.Context(), req.Name, req.Description, req.Capacity)
		if err != nil {
			switch {
			case errorsIsAny(err, roomservice.ErrNameRequired, roomservice.ErrCapacityMustBePositive):
				writeAPIError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request")
			default:
				writeAPIError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
			}
			return
		}

		writeJSON(w, http.StatusCreated, dto.CreateRoomResponse{
			Room: mapRoomToDTO(room),
		})
	}
}

func ListRooms(roomService RoomService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rooms, err := roomService.ListRooms(r.Context())
		if err != nil {
			writeAPIError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
			return
		}

		items := make([]dto.RoomResponse, 0, len(rooms))
		for _, room := range rooms {
			items = append(items, mapRoomToDTO(room))
		}

		writeJSON(w, http.StatusOK, dto.RoomsListResponse{Rooms: items})
	}
}

func mapRoomToDTO(room models.Room) dto.RoomResponse {
	return dto.RoomResponse{
		ID:          room.ID,
		Name:        room.Name,
		Description: room.Description,
		Capacity:    room.Capacity,
		CreatedAt:   room.CreatedAt.Format(time.RFC3339),
	}
}

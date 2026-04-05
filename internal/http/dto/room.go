package dto

type RoomRequest struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Capacity    *int    `json:"capacity"`
}

type RoomResponse struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Capacity    *int    `json:"capacity"`
	CreatedAt   string  `json:"createdAt"`
}

type CreateRoomResponse struct {
	Room RoomResponse `json:"room"`
}

type RoomsListResponse struct {
	Rooms []RoomResponse `json:"rooms"`
}

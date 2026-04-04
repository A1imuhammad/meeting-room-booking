package dto

type RoomRequest struct {
	Name        string `json:"name"`
	Description *string `json:"description"`
	Capacity    *int    `json:"capacity"`
}

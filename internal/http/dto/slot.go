package dto

type SlotsListRequest struct {
	Date string `json:"date"`
}

type SlotResponse struct {
	ID        string `json:"id"`
	RoomID    string `json:"roomId"`
	StartTime string `json:"start"`
	EndTime   string `json:"end"`
}

type SlotsListResponse struct {
	Slots []SlotResponse `json:"slots"`
}

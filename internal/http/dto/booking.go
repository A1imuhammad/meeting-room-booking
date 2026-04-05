package dto

type CreateBookingRequest struct {
	SlotID               string `json:"slotId"`
	CreateConferenceLink bool   `json:"createConferenceLink"`
}

type CancelBookingRequest struct {
	BookingID string `json:"bookingId"`
}

type BookingListRequest struct {
	Page     int `json:"page"`
	PageSize int `json:"pageSize"`
}

type BookingResponse struct {
	ID             string `json:"id"`
	SlotID         string `json:"slotId"`
	UserID         string `json:"userId"`
	Status         string `json:"status"`
	ConferenceLink string `json:"conferenceLink"`
	CreatedAt      string `json:"createdAt"`
}

type BookingSingleResponse struct {
	Booking BookingResponse `json:"booking"`
}

type BookingListResponse struct {
	Bookings []BookingResponse `json:"bookings"`
}

type BookingListWithPaginationResponse struct {
	Bookings   []BookingResponse  `json:"bookings"`
	Pagination PaginationResponse `json:"pagination"`
}

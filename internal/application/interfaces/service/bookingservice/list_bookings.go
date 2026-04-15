package bookingservice

import "time"

type ListBookingsRequest struct {
	Page     int `json:"page"`
	PageSize int `json:"pageSize"`
}

type ListBookingsResponse struct {
	Bookings   []BookingResponse `json:"bookings"`
	Pagination PaginationInfo    `json:"pagination"`
}

type BookingResponse struct {
	ID             string    `json:"id"`
	SlotID         string    `json:"slotId"`
	UserID         string    `json:"userId"`
	Status         string    `json:"status"`
	ConferenceLink string    `json:"conferenceLink"`
	CreatedAt      time.Time `json:"createdAt"`
}

type PaginationInfo struct {
	Page     int `json:"page"`
	PageSize int `json:"pageSize"`
	Total    int `json:"total"`
}

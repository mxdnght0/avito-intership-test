package bookingservice

import "time"

type ListUserBookingsRequest struct {
	UserID string `json:"userId"`
}

type UserBookingResponse struct {
	ID             string    `json:"id"`
	SlotID         string    `json:"slotId"`
	UserID         string    `json:"userId"`
	Status         string    `json:"status"`
	ConferenceLink string    `json:"conferenceLink"`
	CreatedAt      time.Time `json:"createdAt"`
}

type ListUserBookingsResponse struct {
	Bookings []UserBookingResponse `json:"bookings"`
}

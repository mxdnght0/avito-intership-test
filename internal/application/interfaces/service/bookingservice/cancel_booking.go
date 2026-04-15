package bookingservice

import "time"

type CancelBookingRequest struct {
	UserID    string `json:"userId"`
	BookingID string `json:"bookingId"`
}

type CancelBookingResponse struct {
	ID             string    `json:"id"`
	SlotID         string    `json:"slotId"`
	UserID         string    `json:"userId"`
	Status         string    `json:"status"`
	ConferenceLink string    `json:"conferenceLink"`
	CreatedAt      time.Time `json:"createdAt"`
}

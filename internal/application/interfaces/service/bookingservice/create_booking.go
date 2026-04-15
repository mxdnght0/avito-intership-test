package bookingservice

import "time"

type CreateBookingRequest struct {
	UserID               string `json:"user_id"`
	SlotID               string `json:"slotId"`
	CreateConferenceLink bool   `json:"createConferenceLink"`
}

type CreateBookingResponse struct {
	ID             string    `json:"id"`
	SlotID         string    `json:"slotId"`
	UserID         string    `json:"userId"`
	Status         string    `json:"state"`
	ConferenceLink string    `json:"createConferenceLink"`
	CreatedAt      time.Time `json:"createdAt"`
}

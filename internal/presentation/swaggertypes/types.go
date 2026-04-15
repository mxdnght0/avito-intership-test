package swaggertypes

import (
	"time"

	"github.com/avito-internships/test-backend-1-mxdnght0/internal/application/interfaces/service/bookingservice"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/application/interfaces/service/scheduleservice"
)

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

type ListBookingsRequest struct {
	Page     int `json:"page"`
	PageSize int `json:"pageSize"`
}

type ListBookingsResponse struct {
	Bookings   []BookingResponse             `json:"bookings"`
	Pagination bookingservice.PaginationInfo `json:"pagination"`
}

type BookingResponse struct {
	ID             string    `json:"id"`
	SlotID         string    `json:"slotId"`
	UserID         string    `json:"userId"`
	Status         string    `json:"status"`
	ConferenceLink string    `json:"conferenceLink"`
	CreatedAt      time.Time `json:"createdAt"`
}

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

type CreateRoomRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Capacity    int    `json:"capacity"`
}

type CreateRoomResponse struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Capacity    int       `json:"capacity"`
	CreatedAt   time.Time `json:"createdAt"`
}

type RoomResponse struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Capacity    int       `json:"capacity"`
	CreatedAt   time.Time `json:"createdAt"`
}

type ListRoomsResponse struct {
	Rooms []RoomResponse `json:"rooms"`
}

type CreateScheduleRequest struct {
	RoomID     string                     `json:"-"`
	DaysOfWeek []int                      `json:"daysOfWeek" binding:"required"`
	StartTime  scheduleservice.SimpleTime `json:"startTime" binding:"required"`
	EndTime    scheduleservice.SimpleTime `json:"endTime" binding:"required"`
}

type CreateScheduleResponse struct {
	ID         string                     `json:"id"`
	RoomID     string                     `json:"roomId"`
	DaysOfWeek []int                      `json:"daysOfWeek"`
	StartTime  scheduleservice.SimpleTime `json:"startTime"`
	EndTime    scheduleservice.SimpleTime `json:"endTime"`
}

type ListSlotsRequest struct {
	RoomID string
	Date   time.Time
}

type SlotResponse struct {
	ID     string    `json:"id"`
	RoomID string    `json:"roomId"`
	Start  time.Time `json:"start"`
	End    time.Time `json:"end"`
}

type ListSlotsResponse struct {
	Slots []SlotResponse `json:"slots"`
}

type DummyLoginRequest struct {
	Role string `json:"role"`
}

type DummyLoginResponse struct {
	Token string `json:"token"`
}

type LoginUserRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginUserResponse struct {
	Token string `json:"token"`
}

type RegisterUserRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

type RegisterUserResponse struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"createdAt"`
}

type InvalidErrorDetail struct {
	Code    string `json:"code" example:"INVALID_REQUEST"`
	Message string `json:"message" example:"invalid request"`
}

type InternalErrorDetail struct {
	Code    string `json:"code" example:"INTERNAL_ERROR"`
	Message string `json:"message" example:"internal server error"`
}

type ForbiddenErrorDetail struct {
	Code    string `json:"code" example:"FORBIDDEN"`
	Message string `json:"message" example:"cannot cancel another user's booking"`
}

type InvalidErrorResponse struct {
	Error InvalidErrorDetail `json:"error"`
}

type InternalErrorResponse struct {
	Error InternalErrorDetail `json:"error"`
}

type ForbiddenErrorResponse struct {
	Error ForbiddenErrorDetail `json:"error"`
}

package service

import "errors"

var (
	ErrBookingNotFound         = errors.New("booking not found")
	ErrForbiddenCancelBooking  = errors.New("forbidden cancel booking")
	ErrEmailIsAlreadyExists    = errors.New("email is already exists")
	ErrUserNotFound            = errors.New("user not found")
	ErrInvalidCredentials      = errors.New("invalid credentials")
	ErrInvalidRole             = errors.New("invalid role")
	ErrRoomNotFound            = errors.New("room not found")
	ErrScheduleIsAlreadyExists = errors.New("schedule is already registered")
	ErrSlotNotFound            = errors.New("slot not found")
	ErrSlotIsAlreadyBooked     = errors.New("slot is already booked")
	ErrInvalidWeekday          = errors.New("invalid weekday")
	ErrSlotInPast              = errors.New("slot in past")
)

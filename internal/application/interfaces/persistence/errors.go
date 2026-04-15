package persistence

import "errors"

var (
	ErrBookingNotFound         = errors.New("booking not found")
	ErrEmailIsAlreadyExists    = errors.New("email is already registered")
	ErrUserNotFound            = errors.New("user not found")
	ErrScheduleIsAlreadyExists = errors.New("schedule is already registered")
	ErrScheduleNotFound        = errors.New("schedule not found")
	ErrRoomNotFound            = errors.New("room not found")
	ErrSlotNotFound            = errors.New("slot not found")
	ErrSlotIDAlreadyBooked     = errors.New("slot id already booked")
	ErrSlotIsAlreadyExists     = errors.New("slot is already exists")
)

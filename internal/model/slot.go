package model

import "time"

type Slot struct {
	ID        string
	RoomID    string
	StartTime time.Time
	EndTime   time.Time
	CreatedAt time.Time
}

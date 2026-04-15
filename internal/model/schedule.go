package model

import "time"

type Schedule struct {
	ID        string
	RoomID    string
	Weekday   time.Weekday
	StartTime time.Time
	EndTime   time.Time
}

package roomservice

import "time"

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

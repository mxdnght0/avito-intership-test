package roomservice

import "context"

type RoomService interface {
	CreateRoom(ctx context.Context, req CreateRoomRequest) (CreateRoomResponse, error)
	List(ctx context.Context) (ListRoomsResponse, error)
}

package service

import (
	"context"

	"github.com/avito-internships/test-backend-1-mxdnght0/internal/application/interfaces/persistence"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/application/interfaces/service/roomservice"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/model"
)

type roomServiceImpl struct {
	roomRepo persistence.RoomRepository
}

func NewRoomService(roomRepo persistence.RoomRepository) roomservice.RoomService {
	return &roomServiceImpl{
		roomRepo: roomRepo,
	}
}

func (r *roomServiceImpl) CreateRoom(ctx context.Context, req roomservice.CreateRoomRequest) (roomservice.CreateRoomResponse, error) {
	room, err := r.roomRepo.CreateRoom(ctx, req.Name, req.Description, req.Capacity)
	if err != nil {
		return roomservice.CreateRoomResponse{}, err
	}

	return mapCreateRoom(room), nil
}

func (r *roomServiceImpl) List(ctx context.Context) (roomservice.ListRoomsResponse, error) {
	rooms, err := r.roomRepo.ListRooms(ctx)
	if err != nil {
		return roomservice.ListRoomsResponse{}, err
	}

	mappedRooms := make([]roomservice.RoomResponse, len(rooms))
	for i, room := range rooms {
		mappedRooms[i] = mapRoom(room)
	}

	return roomservice.ListRoomsResponse{
		Rooms: mappedRooms,
	}, nil
}

func mapCreateRoom(room model.Room) roomservice.CreateRoomResponse {
	return roomservice.CreateRoomResponse{
		ID:          room.ID,
		Name:        room.Name,
		Description: room.Description,
		Capacity:    room.Capacity,
		CreatedAt:   room.CreatedAt,
	}
}

func mapRoom(room model.Room) roomservice.RoomResponse {
	return roomservice.RoomResponse{
		ID:          room.ID,
		Name:        room.Name,
		Description: room.Description,
		Capacity:    room.Capacity,
		CreatedAt:   room.CreatedAt,
	}
}

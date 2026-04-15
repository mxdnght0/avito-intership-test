package service

import (
	"context"
	"testing"
	"time"

	"github.com/avito-internships/test-backend-1-mxdnght0/internal/application/interfaces/service/roomservice"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/mocks"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/model"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

func TestRoomService_CreateRoom_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	roomRepo := mocks.NewMockRoomRepository(ctrl)

	room := model.Room{
		ID:          "room1",
		Name:        "Room 101",
		Description: "A test room",
		Capacity:    42,
		CreatedAt:   time.Now(),
	}

	req := roomservice.CreateRoomRequest{
		Name:        room.Name,
		Description: room.Description,
		Capacity:    room.Capacity,
	}

	roomRepo.EXPECT().
		CreateRoom(gomock.Any(), room.Name, room.Description, room.Capacity).
		Return(room, nil)

	svc := NewRoomService(roomRepo)

	resp, err := svc.CreateRoom(context.Background(), req)
	assert.NoError(t, err)
	assert.Equal(t, room.ID, resp.ID)
	assert.Equal(t, room.Name, resp.Name)
	assert.Equal(t, room.Description, resp.Description)
	assert.Equal(t, room.Capacity, resp.Capacity)
	assert.WithinDuration(t, room.CreatedAt, resp.CreatedAt, time.Second)
}

func TestRoomService_CreateRoom_Error(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	roomRepo := mocks.NewMockRoomRepository(ctrl)

	req := roomservice.CreateRoomRequest{
		Name:        "fail case",
		Description: "should fail",
		Capacity:    10,
	}
	expectedErr := assert.AnError

	roomRepo.EXPECT().
		CreateRoom(gomock.Any(), req.Name, req.Description, req.Capacity).
		Return(model.Room{}, expectedErr)

	svc := NewRoomService(roomRepo)

	resp, err := svc.CreateRoom(context.Background(), req)
	assert.ErrorIs(t, err, expectedErr)
	assert.Empty(t, resp.ID)
}

func TestRoomService_List_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	roomRepo := mocks.NewMockRoomRepository(ctrl)

	rooms := []model.Room{
		{
			ID:          "room1",
			Name:        "Room 101",
			Description: "A test room",
			Capacity:    5,
			CreatedAt:   time.Now(),
		},
		{
			ID:          "room2",
			Name:        "Room 102",
			Description: "Another room",
			Capacity:    10,
			CreatedAt:   time.Now(),
		},
	}

	roomRepo.EXPECT().
		ListRooms(gomock.Any()).
		Return(rooms, nil)

	svc := NewRoomService(roomRepo)
	resp, err := svc.List(context.Background())
	assert.NoError(t, err)
	assert.Len(t, resp.Rooms, 2)
	assert.Equal(t, "room1", resp.Rooms[0].ID)
	assert.Equal(t, "room2", resp.Rooms[1].ID)
}

func TestRoomService_List_Error(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	roomRepo := mocks.NewMockRoomRepository(ctrl)

	roomRepo.EXPECT().
		ListRooms(gomock.Any()).
		Return(nil, assert.AnError)

	svc := NewRoomService(roomRepo)
	resp, err := svc.List(context.Background())
	assert.ErrorIs(t, err, assert.AnError)
	assert.Nil(t, resp.Rooms)
}

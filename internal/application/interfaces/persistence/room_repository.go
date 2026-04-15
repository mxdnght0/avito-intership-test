package persistence

import (
	"context"

	"github.com/avito-internships/test-backend-1-mxdnght0/internal/model"
)

type RoomRepository interface {
	CreateRoom(ctx context.Context, name string, description string, capacity int) (model.Room, error)
	ListRooms(ctx context.Context) ([]model.Room, error)
}

package repository

import (
	"context"
	"log"

	"github.com/avito-internships/test-backend-1-mxdnght0/internal/application/interfaces/persistence"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/model"
)

type postgresRoomRepository struct {
	db Executor
}

func NewRoomRepository(db Executor) persistence.RoomRepository {
	return &postgresRoomRepository{
		db: db,
	}
}

func (p *postgresRoomRepository) CreateRoom(ctx context.Context, name string, description string,
	capacity int) (model.Room, error) {
	query := `
        INSERT INTO rooms (name, description, capacity)
        VALUES ($1, $2, $3)
        RETURNING id, created_at
    `
	var room model.Room
	err := p.db.QueryRowContext(ctx, query, name, description, capacity).Scan(&room.ID, &room.CreatedAt)
	if err != nil {
		return model.Room{}, err
	}
	return room, nil
}

func (p *postgresRoomRepository) ListRooms(ctx context.Context) ([]model.Room, error) {
	query := `
        SELECT id, name, description, capacity, created_at
        FROM rooms
    `

	rows, err := p.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer func() {
		if closeErr := rows.Close(); closeErr != nil {
			log.Printf("failed to close rows: %v", closeErr)
		}
	}()

	var rooms []model.Room
	for rows.Next() {
		var r model.Room
		err := rows.Scan(&r.ID, &r.Name, &r.Description, &r.Capacity, &r.CreatedAt)
		if err != nil {
			return nil, err
		}
		rooms = append(rooms, r)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return rooms, nil
}

package repository

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"time"

	"github.com/avito-internships/test-backend-1-mxdnght0/internal/application/interfaces/persistence"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/application/service"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/model"
	"github.com/lib/pq"
)

type postgresSlotRepository struct {
	db Executor
}

func NewSlotRepository(db Executor) persistence.SlotRepository {
	return &postgresSlotRepository{
		db: db,
	}
}

func (p *postgresSlotRepository) CreateSlot(ctx context.Context, roomID string, startTime, endTime time.Time) (model.Slot, error) {
	query := `
        INSERT INTO slots (room_id, start_time, end_time)
        VALUES ($1, $2, $3)
        RETURNING id, created_at
    `
	var slot model.Slot
	err := p.db.QueryRowContext(ctx, query, roomID, startTime, endTime).Scan(&slot.ID, &slot.CreatedAt)
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == pgErrCodeExclusionViolation {
			return model.Slot{}, persistence.ErrSlotIsAlreadyExists
		}
		return model.Slot{}, err
	}
	slot.RoomID = roomID
	slot.StartTime = startTime
	slot.EndTime = endTime
	return slot, nil
}

func (p *postgresSlotRepository) GetSlot(ctx context.Context, slotID string) (model.Slot, error) {
	var slot model.Slot

	query := `
        SELECT id, room_id, start_time, end_time, created_at
        FROM slots
        WHERE id = $1
        LIMIT 1;
    `

	row := p.db.QueryRowContext(ctx, query, slotID)
	err := row.Scan(
		&slot.ID,
		&slot.RoomID,
		&slot.StartTime,
		&slot.EndTime,
		&slot.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Slot{}, service.ErrSlotNotFound
		}
		return model.Slot{}, err
	}

	return slot, nil
}

func (p *postgresSlotRepository) GetSlotsByRoomAndDate(ctx context.Context, roomID string, date time.Time) ([]model.Slot, error) {
	startOfDay := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	endOfDay := startOfDay.Add(24 * time.Hour)

	query := `
        SELECT id, room_id, start_time, end_time, created_at
        FROM slots
        WHERE room_id = $1 AND start_time >= $2 AND start_time < $3
        ORDER BY start_time
    `

	rows, err := p.db.QueryContext(ctx, query, roomID, startOfDay, endOfDay)
	if err != nil {
		return nil, err
	}
	defer func() {
		if errClose := rows.Close(); errClose != nil {
			log.Println("failed to close rows: ", errClose)
		}
	}()

	var slots []model.Slot
	for rows.Next() {
		var s model.Slot
		if err := rows.Scan(&s.ID, &s.RoomID, &s.StartTime, &s.EndTime, &s.CreatedAt); err != nil {
			return nil, err
		}
		slots = append(slots, s)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return slots, nil
}

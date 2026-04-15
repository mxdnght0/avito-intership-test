package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/avito-internships/test-backend-1-mxdnght0/internal/application/interfaces/persistence"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/model"
	"github.com/lib/pq"
)

type postgresScheduleRepository struct {
	db Executor
}

func NewScheduleRepository(db Executor) persistence.ScheduleRepository {
	return &postgresScheduleRepository{
		db: db,
	}
}

func (p *postgresScheduleRepository) CreateSchedule(ctx context.Context, roomID string, daysOfWeek []time.Weekday, startTime, endTime time.Time) ([]model.Schedule, error) {
	query := `
        INSERT INTO schedules (room_id, weekday, start_time, end_time)
        VALUES ($1, $2, $3, $4)
        RETURNING id
    `

	var created []model.Schedule

	for _, day := range daysOfWeek {
		var id string
		err := p.db.QueryRowContext(ctx, query, roomID, int(day), startTime.Format("15:04:05"), endTime.Format("15:04:05")).Scan(&id)
		if err != nil {
			var pqErr *pq.Error
			if errors.As(err, &pqErr) && pqErr.Code == pgErrCodeUniqueViolation {
				return nil, persistence.ErrScheduleIsAlreadyExists
			}
			return nil, err
		}
		created = append(created, model.Schedule{
			ID:        id,
			RoomID:    roomID,
			Weekday:   day,
			StartTime: startTime,
			EndTime:   endTime,
		})
	}
	return created, nil
}

func (p *postgresScheduleRepository) GetScheduleByRoomAndDate(ctx context.Context, roomID string, date time.Time) (model.Schedule, error) {
	query := `
        SELECT id, room_id, weekday, start_time, end_time
        FROM schedules
        WHERE room_id = $1 AND weekday = $2
        LIMIT 1
    `

	var schedule model.Schedule

	weekday := int(date.Weekday())

	err := p.db.QueryRowContext(ctx, query, roomID, weekday).Scan(
		&schedule.ID,
		&schedule.RoomID,
		&schedule.Weekday,
		&schedule.StartTime,
		&schedule.EndTime,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Schedule{}, persistence.ErrScheduleNotFound
		}
		return model.Schedule{}, err
	}
	return schedule, nil
}

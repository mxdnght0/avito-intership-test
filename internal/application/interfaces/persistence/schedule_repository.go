package persistence

import (
	"context"
	"time"

	"github.com/avito-internships/test-backend-1-mxdnght0/internal/model"
)

type ScheduleRepository interface {
	CreateSchedule(ctx context.Context, roomID string, daysOfWeek []time.Weekday, startTime, endTime time.Time) ([]model.Schedule, error)
	GetScheduleByRoomAndDate(ctx context.Context, roomID string, date time.Time) (model.Schedule, error)
}

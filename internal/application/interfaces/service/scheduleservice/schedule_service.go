package scheduleservice

import "context"

type ScheduleService interface {
	CreateSchedule(ctx context.Context, req CreateScheduleRequest) (CreateScheduleResponse, error)
}

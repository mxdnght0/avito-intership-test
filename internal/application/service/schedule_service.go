package service

import (
	"context"
	"errors"
	"time"

	"github.com/avito-internships/test-backend-1-mxdnght0/internal/application/interfaces/persistence"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/application/interfaces/service/scheduleservice"
)

type scheduleServiceImpl struct {
	scheduleRepo persistence.ScheduleRepository
}

func NewScheduleService(scheduleRepo persistence.ScheduleRepository) scheduleservice.ScheduleService {
	return &scheduleServiceImpl{
		scheduleRepo: scheduleRepo,
	}
}

func (s *scheduleServiceImpl) CreateSchedule(ctx context.Context, req scheduleservice.CreateScheduleRequest) (scheduleservice.CreateScheduleResponse, error) {
	weekdays := make([]time.Weekday, len(req.DaysOfWeek))
	for i, weekday := range req.DaysOfWeek {
		if weekday < 1 || weekday > 7 {
			return scheduleservice.CreateScheduleResponse{}, ErrInvalidWeekday
		}
		weekdays[i] = mapIntDayOfWeekToTimeWeekday(weekday)
	}

	schedules, err := s.scheduleRepo.CreateSchedule(ctx, req.RoomID, weekdays, req.StartTime.Time, req.EndTime.Time)
	if err != nil {
		if errors.Is(err, persistence.ErrRoomNotFound) {
			return scheduleservice.CreateScheduleResponse{}, ErrRoomNotFound
		}

		if errors.Is(err, persistence.ErrScheduleIsAlreadyExists) {
			return scheduleservice.CreateScheduleResponse{}, ErrScheduleIsAlreadyExists
		}

		return scheduleservice.CreateScheduleResponse{}, err
	}

	return scheduleservice.CreateScheduleResponse{
		ID:         schedules[0].ID,
		RoomID:     schedules[0].RoomID,
		DaysOfWeek: req.DaysOfWeek,
		StartTime:  scheduleservice.SimpleTime{Time: schedules[0].StartTime},
		EndTime:    scheduleservice.SimpleTime{Time: schedules[0].EndTime},
	}, nil
}

func mapIntDayOfWeekToTimeWeekday(day int) time.Weekday {
	if day == 7 {
		return time.Sunday
	}
	return time.Weekday(day)
}

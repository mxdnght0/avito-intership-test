package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/avito-internships/test-backend-1-mxdnght0/internal/application/interfaces/persistence"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/application/interfaces/service/scheduleservice"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/mocks"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/model"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

func TestScheduleService_CreateSchedule_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	scheduleRepo := mocks.NewMockScheduleRepository(ctrl)

	req := scheduleservice.CreateScheduleRequest{
		RoomID:     "room1",
		DaysOfWeek: []int{1, 3, 7},
		StartTime:  scheduleservice.SimpleTime{Time: mustParseTime(t, "15:04")},
		EndTime:    scheduleservice.SimpleTime{Time: mustParseTime(t, "18:30")},
	}
	expectedWeekdays := []time.Weekday{time.Monday, time.Wednesday, time.Sunday}

	schedules := []model.Schedule{
		{
			ID:        "sched1",
			RoomID:    "room1",
			StartTime: req.StartTime.Time,
			EndTime:   req.EndTime.Time,
		},
	}

	scheduleRepo.EXPECT().
		CreateSchedule(gomock.Any(), "room1", expectedWeekdays, req.StartTime.Time, req.EndTime.Time).
		Return(schedules, nil)

	svc := NewScheduleService(scheduleRepo)

	resp, err := svc.CreateSchedule(context.Background(), req)
	assert.NoError(t, err)
	assert.Equal(t, "sched1", resp.ID)
	assert.Equal(t, req.RoomID, resp.RoomID)
	assert.ElementsMatch(t, req.DaysOfWeek, resp.DaysOfWeek)
	assert.Equal(t, req.StartTime.Time, resp.StartTime.Time)
	assert.Equal(t, req.EndTime.Time, resp.EndTime.Time)
}

func TestScheduleService_CreateSchedule_InvalidWeekday(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	scheduleRepo := mocks.NewMockScheduleRepository(ctrl)

	req := scheduleservice.CreateScheduleRequest{
		RoomID:     "room1",
		DaysOfWeek: []int{0, 2, 5},
		StartTime:  scheduleservice.SimpleTime{Time: mustParseTime(t, "10:00")},
		EndTime:    scheduleservice.SimpleTime{Time: mustParseTime(t, "11:00")},
	}

	svc := NewScheduleService(scheduleRepo)
	resp, err := svc.CreateSchedule(context.Background(), req)
	assert.ErrorIs(t, err, ErrInvalidWeekday)
	assert.Empty(t, resp.ID)
}

func TestScheduleService_CreateSchedule_RoomNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	scheduleRepo := mocks.NewMockScheduleRepository(ctrl)
	req := scheduleservice.CreateScheduleRequest{
		RoomID:     "nope",
		DaysOfWeek: []int{1, 2, 3},
		StartTime:  scheduleservice.SimpleTime{Time: mustParseTime(t, "07:15")},
		EndTime:    scheduleservice.SimpleTime{Time: mustParseTime(t, "17:45")},
	}
	expectedWeekdays := []time.Weekday{time.Monday, time.Tuesday, time.Wednesday}

	scheduleRepo.EXPECT().
		CreateSchedule(gomock.Any(), "nope", expectedWeekdays, req.StartTime.Time, req.EndTime.Time).
		Return(nil, persistence.ErrRoomNotFound)

	svc := NewScheduleService(scheduleRepo)
	resp, err := svc.CreateSchedule(context.Background(), req)
	assert.ErrorIs(t, err, ErrRoomNotFound)
	assert.Empty(t, resp.ID)
}

func TestScheduleService_CreateSchedule_AlreadyExists(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	scheduleRepo := mocks.NewMockScheduleRepository(ctrl)
	req := scheduleservice.CreateScheduleRequest{
		RoomID:     "roomX",
		DaysOfWeek: []int{2, 4},
		StartTime:  scheduleservice.SimpleTime{Time: mustParseTime(t, "09:42")},
		EndTime:    scheduleservice.SimpleTime{Time: mustParseTime(t, "10:15")},
	}
	expectedWeekdays := []time.Weekday{time.Tuesday, time.Thursday}

	scheduleRepo.EXPECT().
		CreateSchedule(gomock.Any(), "roomX", expectedWeekdays, req.StartTime.Time, req.EndTime.Time).
		Return(nil, persistence.ErrScheduleIsAlreadyExists)

	svc := NewScheduleService(scheduleRepo)
	resp, err := svc.CreateSchedule(context.Background(), req)
	assert.ErrorIs(t, err, ErrScheduleIsAlreadyExists)
	assert.Empty(t, resp.ID)
}

func TestScheduleService_CreateSchedule_UnknownError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	scheduleRepo := mocks.NewMockScheduleRepository(ctrl)
	req := scheduleservice.CreateScheduleRequest{
		RoomID:     "roomY",
		DaysOfWeek: []int{1, 2},
		StartTime:  scheduleservice.SimpleTime{Time: mustParseTime(t, "09:00")},
		EndTime:    scheduleservice.SimpleTime{Time: mustParseTime(t, "12:00")},
	}
	expectedWeekdays := []time.Weekday{time.Monday, time.Tuesday}

	scheduleRepo.EXPECT().
		CreateSchedule(gomock.Any(), "roomY", expectedWeekdays, req.StartTime.Time, req.EndTime.Time).
		Return(nil, errors.New("db is down"))

	svc := NewScheduleService(scheduleRepo)
	resp, err := svc.CreateSchedule(context.Background(), req)
	assert.Error(t, err)
	assert.Equal(t, "", resp.ID)
}

func mustParseTime(t *testing.T, value string) time.Time {
	t.Helper()
	const layout = "15:04"
	parsed, err := time.Parse(layout, value)
	if err != nil {
		t.Fatalf("failed to parse time: %v", err)
	}
	return parsed
}

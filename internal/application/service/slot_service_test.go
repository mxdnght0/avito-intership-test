package service

import (
	"context"
	"testing"
	"time"

	"github.com/avito-internships/test-backend-1-mxdnght0/internal/application/interfaces/persistence"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/application/interfaces/service/slotservice"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/mocks"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/model"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

func TestSlotService_ListSlots_RoomNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	slotRepo := mocks.NewMockSlotRepository(ctrl)
	scheduleRepo := mocks.NewMockScheduleRepository(ctrl)
	bookingRepo := mocks.NewMockBookingRepository(ctrl)

	scheduleRepo.EXPECT().
		GetScheduleByRoomAndDate(gomock.Any(), "room1", gomock.Any()).
		Return(model.Schedule{}, persistence.ErrRoomNotFound)

	svc := NewSlotService(slotRepo, scheduleRepo, bookingRepo)
	req := slotservice.ListSlotsRequest{
		RoomID: "room1",
		Date:   time.Now(),
	}

	resp, err := svc.ListSlots(context.Background(), req)
	assert.ErrorIs(t, err, ErrRoomNotFound)
	assert.Empty(t, resp.Slots)
}

func TestSlotService_ListSlots_ScheduleNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	slotRepo := mocks.NewMockSlotRepository(ctrl)
	scheduleRepo := mocks.NewMockScheduleRepository(ctrl)
	bookingRepo := mocks.NewMockBookingRepository(ctrl)

	scheduleRepo.EXPECT().
		GetScheduleByRoomAndDate(gomock.Any(), "room1", gomock.Any()).
		Return(model.Schedule{}, persistence.ErrScheduleNotFound)

	svc := NewSlotService(slotRepo, scheduleRepo, bookingRepo)
	req := slotservice.ListSlotsRequest{
		RoomID: "room1",
		Date:   time.Now(),
	}

	resp, err := svc.ListSlots(context.Background(), req)
	assert.NoError(t, err)
	assert.Empty(t, resp.Slots)
}

func TestSlotService_ListSlots_CreateSlots(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	slotRepo := mocks.NewMockSlotRepository(ctrl)
	scheduleRepo := mocks.NewMockScheduleRepository(ctrl)
	bookingRepo := mocks.NewMockBookingRepository(ctrl)

	date := time.Date(2026, 3, 23, 0, 0, 0, 0, time.UTC)
	roomID := "room1"
	schedule := model.Schedule{
		RoomID:    roomID,
		StartTime: toClock(date, 9, 0),
		EndTime:   toClock(date, 10, 0),
	}

	scheduleRepo.EXPECT().
		GetScheduleByRoomAndDate(gomock.Any(), roomID, date).
		Return(schedule, nil)
	slotRepo.EXPECT().
		GetSlotsByRoomAndDate(gomock.Any(), roomID, date).
		Return([]model.Slot{}, nil)
	slotRepo.EXPECT().
		CreateSlot(gomock.Any(), roomID, toClock(date, 9, 0), toClock(date, 9, 30)).
		Return(model.Slot{RoomID: roomID, StartTime: toClock(date, 9, 0), EndTime: toClock(date, 9, 30)}, nil)
	slotRepo.EXPECT().
		CreateSlot(gomock.Any(), roomID, toClock(date, 9, 30), toClock(date, 10, 0)).
		Return(model.Slot{RoomID: roomID, StartTime: toClock(date, 9, 30), EndTime: toClock(date, 10, 0)}, nil)
	slotList := []model.Slot{
		{ID: "s1", RoomID: roomID, StartTime: toClock(date, 9, 0), EndTime: toClock(date, 9, 30)},
		{ID: "s2", RoomID: roomID, StartTime: toClock(date, 9, 30), EndTime: toClock(date, 10, 0)},
	}
	slotRepo.EXPECT().
		GetSlotsByRoomAndDate(gomock.Any(), roomID, date).
		Return(slotList, nil)
	bookingRepo.EXPECT().
		GetBookedSlots(gomock.Any(), roomID, date).
		Return([]model.Slot{}, nil)

	svc := NewSlotService(slotRepo, scheduleRepo, bookingRepo)
	req := slotservice.ListSlotsRequest{
		RoomID: roomID,
		Date:   date,
	}
	resp, err := svc.ListSlots(context.Background(), req)
	assert.NoError(t, err)
	assert.Len(t, resp.Slots, 2)
	assert.Equal(t, "s1", resp.Slots[0].ID)
	assert.Equal(t, "s2", resp.Slots[1].ID)
}

func TestSlotService_ListSlots_FilterBookedSlots(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	slotRepo := mocks.NewMockSlotRepository(ctrl)
	scheduleRepo := mocks.NewMockScheduleRepository(ctrl)
	bookingRepo := mocks.NewMockBookingRepository(ctrl)

	date := time.Now()
	roomID := "roomX"
	schedule := model.Schedule{
		RoomID:    roomID,
		StartTime: toClock(date, 12, 0),
		EndTime:   toClock(date, 13, 0),
	}

	scheduleRepo.EXPECT().
		GetScheduleByRoomAndDate(gomock.Any(), roomID, date).
		Return(schedule, nil)
	slotList := []model.Slot{
		{ID: "s1", RoomID: roomID, StartTime: toClock(date, 12, 0), EndTime: toClock(date, 12, 30)},
		{ID: "s2", RoomID: roomID, StartTime: toClock(date, 12, 30), EndTime: toClock(date, 13, 0)},
	}
	slotRepo.EXPECT().
		GetSlotsByRoomAndDate(gomock.Any(), roomID, date).
		Return(slotList, nil)
	bookingRepo.EXPECT().
		GetBookedSlots(gomock.Any(), roomID, date).
		Return([]model.Slot{{ID: "s1"}}, nil)

	svc := NewSlotService(slotRepo, scheduleRepo, bookingRepo)
	req := slotservice.ListSlotsRequest{
		RoomID: roomID,
		Date:   date,
	}
	resp, err := svc.ListSlots(context.Background(), req)
	assert.NoError(t, err)
	assert.Len(t, resp.Slots, 1)
	assert.Equal(t, "s2", resp.Slots[0].ID)
}

func toClock(date time.Time, hour, minute int) time.Time {
	return time.Date(date.Year(), date.Month(), date.Day(), hour, minute, 0, 0, date.Location()).UTC()
}

package service

import (
	"context"
	"errors"
	"time"

	"github.com/avito-internships/test-backend-1-mxdnght0/internal/application/interfaces/persistence"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/application/interfaces/service/slotservice"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/model"
)

type slotServiceImpl struct {
	slotRepo     persistence.SlotRepository
	scheduleRepo persistence.ScheduleRepository
	bookingRepo  persistence.BookingRepository
}

func NewSlotService(slotRepo persistence.SlotRepository, scheduleRepo persistence.ScheduleRepository,
	bookingRepo persistence.BookingRepository) slotservice.SlotService {
	return &slotServiceImpl{
		slotRepo:     slotRepo,
		scheduleRepo: scheduleRepo,
		bookingRepo:  bookingRepo,
	}
}

func (s *slotServiceImpl) ListSlots(ctx context.Context,
	req slotservice.ListSlotsRequest) (slotservice.ListSlotsResponse, error) {
	schedule, err := s.scheduleRepo.GetScheduleByRoomAndDate(ctx, req.RoomID, req.Date)
	if err != nil {
		if errors.Is(err, persistence.ErrRoomNotFound) {
			return slotservice.ListSlotsResponse{}, ErrRoomNotFound
		}

		if errors.Is(err, persistence.ErrScheduleNotFound) {
			return slotservice.ListSlotsResponse{Slots: []slotservice.SlotResponse{}}, nil
		}

		return slotservice.ListSlotsResponse{}, err
	}

	slots, err := s.slotRepo.GetSlotsByRoomAndDate(ctx, req.RoomID, req.Date)
	if err != nil {
		return slotservice.ListSlotsResponse{}, err
	}

	if len(slots) == 0 {
		slotsToCreate := generateSlotsForDate(req.RoomID, req.Date, schedule)
		for _, slot := range slotsToCreate {
			_, err := s.slotRepo.CreateSlot(ctx, slot.RoomID, slot.StartTime, slot.EndTime)
			if err != nil && !errors.Is(err, persistence.ErrSlotIsAlreadyExists) {
				return slotservice.ListSlotsResponse{}, err
			}
		}
		slots, err = s.slotRepo.GetSlotsByRoomAndDate(ctx, req.RoomID, req.Date)
		if err != nil {
			return slotservice.ListSlotsResponse{}, err
		}
	}

	bookedSlots, err := s.bookingRepo.GetBookedSlots(ctx, req.RoomID, req.Date)
	if err != nil {
		return slotservice.ListSlotsResponse{}, err
	}
	var slotsResp []slotservice.SlotResponse
	for _, slot := range slots {
		if !isSlotBooked(slot, bookedSlots) {
			slotsResp = append(slotsResp, mapSlotToResponse(slot))
		}
	}

	return slotservice.ListSlotsResponse{Slots: slotsResp}, nil
}

func generateSlotsForDate(roomID string, date time.Time, schedule model.Schedule) []model.Slot {
	year, month, day := date.Date()
	location := date.Location()

	start := time.Date(year, month, day, schedule.StartTime.Hour(),
		schedule.StartTime.Minute(), 0, 0, location)
	end := time.Date(year, month, day, schedule.EndTime.Hour(),
		schedule.EndTime.Minute(), 0, 0, location)

	slots := make([]model.Slot, 0)
	for t := start; !t.Add(30 * time.Minute).After(end); t = t.Add(30 * time.Minute) {
		slot := model.Slot{
			RoomID:    roomID,
			StartTime: t.UTC(),
			EndTime:   t.Add(30 * time.Minute).UTC(),
		}
		slots = append(slots, slot)
	}
	return slots
}

func isSlotBooked(slot model.Slot, bookedSlots []model.Slot) bool {
	for _, bookedSlot := range bookedSlots {
		if bookedSlot.ID == slot.ID {
			return true
		}
	}
	return false
}

func mapSlotToResponse(slot model.Slot) slotservice.SlotResponse {
	return slotservice.SlotResponse{
		ID:     slot.ID,
		RoomID: slot.RoomID,
		Start:  slot.StartTime,
		End:    slot.EndTime,
	}
}

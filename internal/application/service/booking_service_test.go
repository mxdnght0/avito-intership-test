package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/avito-internships/test-backend-1-mxdnght0/internal/application/interfaces/persistence"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/application/interfaces/service/bookingservice"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/mocks"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/model"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

type alwaysOkConferenceService struct{}

func (m *alwaysOkConferenceService) CreateConference(_ string) (string, error) {
	return "https://link", nil
}

type alwaysFailConferenceService struct{}

func (m *alwaysFailConferenceService) CreateConference(_ string) (string, error) {
	return "", errors.New("conference service unavailable")
}

func TestBookingService_CreateBooking_Success_NoConference(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	bookingRepo := mocks.NewMockBookingRepository(ctrl)
	slotRepo := mocks.NewMockSlotRepository(ctrl)
	confSvc := &alwaysOkConferenceService{}

	slot := model.Slot{
		ID:        "slot1",
		StartTime: time.Now().Add(time.Hour),
	}
	booking := model.Booking{
		ID:        "booking1",
		SlotID:    "slot1",
		UserID:    "user1",
		Status:    model.BookingStatusActive,
		CreatedAt: time.Now(),
	}
	slotRepo.EXPECT().GetSlot(gomock.Any(), "slot1").Return(slot, nil)
	bookingRepo.EXPECT().CreateBooking(gomock.Any(), "user1", "slot1").Return(booking, nil)

	svc := NewBookingService(bookingRepo, slotRepo, confSvc)
	req := bookingservice.CreateBookingRequest{
		SlotID:               "slot1",
		UserID:               "user1",
		CreateConferenceLink: false,
	}
	resp, err := svc.CreateBooking(context.Background(), req)
	assert.NoError(t, err)
	assert.Equal(t, booking.ID, resp.ID)
	assert.Equal(t, booking.SlotID, resp.SlotID)
	assert.Empty(t, resp.ConferenceLink)
}

func TestBookingService_CreateBooking_Success_WithConference(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	bookingRepo := mocks.NewMockBookingRepository(ctrl)
	slotRepo := mocks.NewMockSlotRepository(ctrl)
	confSvc := &alwaysOkConferenceService{}

	slot := model.Slot{
		ID:        "slot1",
		StartTime: time.Now().Add(time.Hour),
	}
	booking := model.Booking{
		ID:        "booking1",
		SlotID:    "slot1",
		UserID:    "user1",
		Status:    model.BookingStatusActive,
		CreatedAt: time.Now(),
	}
	bookingWithConf := booking
	bookingWithConf.ConferenceLink = "https://link"

	slotRepo.EXPECT().GetSlot(gomock.Any(), "slot1").Return(slot, nil)
	bookingRepo.EXPECT().CreateBooking(gomock.Any(), "user1", "slot1").Return(booking, nil)
	bookingRepo.EXPECT().AddConferenceLink(gomock.Any(), "booking1", "https://link").Return(bookingWithConf, nil)

	svc := NewBookingService(bookingRepo, slotRepo, confSvc)
	req := bookingservice.CreateBookingRequest{
		SlotID:               "slot1",
		UserID:               "user1",
		CreateConferenceLink: true,
	}

	resp, err := svc.CreateBooking(context.Background(), req)
	assert.NoError(t, err)
	assert.Equal(t, "https://link", resp.ConferenceLink)
}

func TestBookingService_CreateBooking_InPast(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	bookingRepo := mocks.NewMockBookingRepository(ctrl)
	slotRepo := mocks.NewMockSlotRepository(ctrl)
	confSvc := &alwaysOkConferenceService{}

	slot := model.Slot{
		ID:        "slot1",
		StartTime: time.Now().Add(-time.Hour),
	}
	slotRepo.EXPECT().GetSlot(gomock.Any(), "slot1").Return(slot, nil)

	svc := NewBookingService(bookingRepo, slotRepo, confSvc)
	req := bookingservice.CreateBookingRequest{
		SlotID:               "slot1",
		UserID:               "user1",
		CreateConferenceLink: false,
	}

	resp, err := svc.CreateBooking(context.Background(), req)
	assert.ErrorIs(t, err, ErrSlotInPast)
	assert.Empty(t, resp.ID)
}

func TestBookingService_CreateBooking_RepoErrSlotAlreadyBooked(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	bookingRepo := mocks.NewMockBookingRepository(ctrl)
	slotRepo := mocks.NewMockSlotRepository(ctrl)
	confSvc := &alwaysOkConferenceService{}

	slot := model.Slot{
		ID:        "slot1",
		StartTime: time.Now().Add(time.Hour),
	}
	slotRepo.EXPECT().GetSlot(gomock.Any(), "slot1").Return(slot, nil)
	bookingRepo.EXPECT().CreateBooking(gomock.Any(), "user1", "slot1").
		Return(model.Booking{}, persistence.ErrSlotIDAlreadyBooked)

	svc := NewBookingService(bookingRepo, slotRepo, confSvc)
	req := bookingservice.CreateBookingRequest{
		SlotID:               "slot1",
		UserID:               "user1",
		CreateConferenceLink: false,
	}

	_, err := svc.CreateBooking(context.Background(), req)
	assert.ErrorIs(t, err, ErrSlotIsAlreadyBooked)
}

func TestBookingService_CreateBooking_ConferenceServiceError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	bookingRepo := mocks.NewMockBookingRepository(ctrl)
	slotRepo := mocks.NewMockSlotRepository(ctrl)
	confSvc := &alwaysFailConferenceService{}

	slot := model.Slot{
		ID:        "slot1",
		StartTime: time.Now().Add(time.Hour),
	}
	booking := model.Booking{
		ID:        "booking1",
		SlotID:    "slot1",
		UserID:    "user1",
		Status:    model.BookingStatusActive,
		CreatedAt: time.Now(),
	}

	slotRepo.EXPECT().GetSlot(gomock.Any(), "slot1").Return(slot, nil)
	bookingRepo.EXPECT().CreateBooking(gomock.Any(), "user1", "slot1").Return(booking, nil)

	svc := NewBookingService(bookingRepo, slotRepo, confSvc)
	req := bookingservice.CreateBookingRequest{
		SlotID:               "slot1",
		UserID:               "user1",
		CreateConferenceLink: true,
	}

	resp, err := svc.CreateBooking(context.Background(), req)
	assert.NoError(t, err)
	assert.Empty(t, resp.ConferenceLink)
}

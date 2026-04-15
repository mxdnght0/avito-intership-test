package service

import (
	"context"
	"errors"
	"time"

	"github.com/avito-internships/test-backend-1-mxdnght0/internal/application/interfaces/conference"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/application/interfaces/persistence"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/application/interfaces/service/bookingservice"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/model"
)

type bookingServiceImpl struct {
	bookingRepo       persistence.BookingRepository
	slotRepo          persistence.SlotRepository
	conferenceService conference.Service
}

func NewBookingService(bookingRepo persistence.BookingRepository,
	slotRepo persistence.SlotRepository, conferenceService conference.Service) bookingservice.BookingService {
	return &bookingServiceImpl{
		bookingRepo:       bookingRepo,
		conferenceService: conferenceService,
		slotRepo:          slotRepo,
	}
}

func (b *bookingServiceImpl) ListBookings(ctx context.Context,
	req bookingservice.ListBookingsRequest) (bookingservice.ListBookingsResponse, error) {
	bookings, n, err := b.bookingRepo.ListBookings(ctx, req.Page, req.PageSize)
	if err != nil {
		return bookingservice.ListBookingsResponse{}, err
	}

	mappedBookings := make([]bookingservice.BookingResponse, len(bookings))
	for i, booking := range bookings {
		mappedBookings[i] = mapBooking(booking)
	}

	paginationInfo := bookingservice.PaginationInfo{
		Page:     req.Page,
		PageSize: req.PageSize,
		Total:    n,
	}

	return bookingservice.ListBookingsResponse{
		Bookings:   mappedBookings,
		Pagination: paginationInfo,
	}, nil
}

func (b *bookingServiceImpl) CreateBooking(ctx context.Context,
	req bookingservice.CreateBookingRequest) (bookingservice.CreateBookingResponse, error) {
	slot, err := b.slotRepo.GetSlot(ctx, req.SlotID)
	if err != nil {
		if errors.Is(err, persistence.ErrSlotNotFound) {
			return bookingservice.CreateBookingResponse{}, ErrSlotNotFound
		}

		return bookingservice.CreateBookingResponse{}, err
	}

	if slot.StartTime.Before(time.Now()) {
		return bookingservice.CreateBookingResponse{}, ErrSlotInPast
	}

	booking, err := b.bookingRepo.CreateBooking(ctx, req.UserID, req.SlotID)
	if err != nil {
		if errors.Is(err, persistence.ErrSlotIDAlreadyBooked) {
			return bookingservice.CreateBookingResponse{}, ErrSlotIsAlreadyBooked
		}

		return bookingservice.CreateBookingResponse{}, err
	}

	if !req.CreateConferenceLink {
		return mapCreateBooking(booking), nil
	}

	confLink, err := b.conferenceService.CreateConference(booking.ID)
	if err != nil {
		return mapCreateBooking(booking), nil
	}
	booking, err = b.bookingRepo.AddConferenceLink(ctx, booking.ID, confLink)
	if err != nil {
		return bookingservice.CreateBookingResponse{}, err
	}

	return mapCreateBooking(booking), nil
}

func (b *bookingServiceImpl) CancelBooking(ctx context.Context,
	req bookingservice.CancelBookingRequest) (bookingservice.CancelBookingResponse, error) {
	booking, err := b.bookingRepo.GetBooking(ctx, req.BookingID)
	if err != nil {
		if errors.Is(err, persistence.ErrBookingNotFound) {
			return bookingservice.CancelBookingResponse{}, ErrBookingNotFound
		}

		return bookingservice.CancelBookingResponse{}, err
	}

	if booking.UserID != req.UserID {
		return bookingservice.CancelBookingResponse{}, ErrForbiddenCancelBooking
	}

	if booking.Status == model.BookingStatusCancelled {
		return mapCancelBooking(booking), nil
	}

	booking, err = b.bookingRepo.CancelBooking(ctx, req.BookingID)
	if err != nil {
		return bookingservice.CancelBookingResponse{}, err
	}

	return mapCancelBooking(booking), nil
}

func (b *bookingServiceImpl) ListUserBookings(ctx context.Context,
	req bookingservice.ListUserBookingsRequest) (bookingservice.ListUserBookingsResponse, error) {
	userBookings, err := b.bookingRepo.ListUserBookings(ctx, req.UserID)
	if err != nil {
		return bookingservice.ListUserBookingsResponse{}, err
	}

	mappedUserBookings := make([]bookingservice.UserBookingResponse, len(userBookings))
	for i, userBooking := range userBookings {
		mappedUserBookings[i] = mapUserBooking(userBooking)
	}

	return bookingservice.ListUserBookingsResponse{
		Bookings: mappedUserBookings,
	}, nil
}

func mapBooking(booking model.Booking) bookingservice.BookingResponse {
	return bookingservice.BookingResponse{
		ID:             booking.ID,
		SlotID:         booking.SlotID,
		UserID:         booking.UserID,
		Status:         string(booking.Status),
		ConferenceLink: booking.ConferenceLink,
		CreatedAt:      booking.CreatedAt,
	}
}

func mapCreateBooking(booking model.Booking) bookingservice.CreateBookingResponse {
	return bookingservice.CreateBookingResponse{
		ID:             booking.ID,
		SlotID:         booking.SlotID,
		UserID:         booking.UserID,
		Status:         string(booking.Status),
		ConferenceLink: booking.ConferenceLink,
		CreatedAt:      booking.CreatedAt,
	}
}

func mapCancelBooking(booking model.Booking) bookingservice.CancelBookingResponse {
	return bookingservice.CancelBookingResponse{
		ID:             booking.ID,
		SlotID:         booking.SlotID,
		UserID:         booking.UserID,
		Status:         string(booking.Status),
		ConferenceLink: booking.ConferenceLink,
		CreatedAt:      booking.CreatedAt,
	}
}

func mapUserBooking(booking model.Booking) bookingservice.UserBookingResponse {
	return bookingservice.UserBookingResponse{
		ID:             booking.ID,
		SlotID:         booking.SlotID,
		UserID:         booking.UserID,
		Status:         string(booking.Status),
		ConferenceLink: booking.ConferenceLink,
		CreatedAt:      booking.CreatedAt,
	}
}

package bookingservice

import "context"

type BookingService interface {
	ListBookings(ctx context.Context, req ListBookingsRequest) (ListBookingsResponse, error)
	CreateBooking(ctx context.Context, req CreateBookingRequest) (CreateBookingResponse, error)
	CancelBooking(ctx context.Context, req CancelBookingRequest) (CancelBookingResponse, error)
	ListUserBookings(ctx context.Context, req ListUserBookingsRequest) (ListUserBookingsResponse, error)
}

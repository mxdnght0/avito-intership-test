package persistence

import (
	"context"
	"time"

	"github.com/avito-internships/test-backend-1-mxdnght0/internal/model"
)

type BookingRepository interface {
	ListBookings(ctx context.Context, page, pageSize int) ([]model.Booking, int, error)
	CancelBooking(ctx context.Context, bookingID string) (model.Booking, error)
	CreateBooking(ctx context.Context, userID, slotID string) (model.Booking, error)
	ListUserBookings(ctx context.Context, userID string) ([]model.Booking, error)
	GetBooking(ctx context.Context, bookingID string) (model.Booking, error)
	GetBookedSlots(ctx context.Context, roomID string, date time.Time) ([]model.Slot, error)
	AddConferenceLink(ctx context.Context, bookingID string, link string) (model.Booking, error)
}

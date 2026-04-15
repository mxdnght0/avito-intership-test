package repository

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"time"

	"github.com/avito-internships/test-backend-1-mxdnght0/internal/application/interfaces/persistence"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/model"
	"github.com/lib/pq"
)

type postgresBookingRepository struct {
	db Executor
}

func NewBookingRepository(db Executor) persistence.BookingRepository {
	return &postgresBookingRepository{
		db: db,
	}
}

func (p *postgresBookingRepository) ListBookings(ctx context.Context, page, pageSize int) ([]model.Booking, int, error) {
	offset := (page - 1) * pageSize

	var total int
	countQuery := `SELECT COUNT(*) FROM bookings`
	err := p.db.QueryRowContext(ctx, countQuery).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := `
		SELECT id, slot_id, user_id, conference_link, status, created_at
		FROM bookings
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := p.db.QueryContext(ctx, query, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer func() {
		if errClose := rows.Close(); errClose != nil {
			log.Println("failed to close rows: ", errClose)
		}
	}()

	var bookings []model.Booking
	for rows.Next() {
		var b model.Booking
		err := rows.Scan(&b.ID, &b.SlotID, &b.UserID, &b.ConferenceLink, &b.Status, &b.CreatedAt)
		if err != nil {
			return nil, 0, err
		}
		bookings = append(bookings, b)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return bookings, total, nil
}

func (p *postgresBookingRepository) CancelBooking(ctx context.Context, bookingID string) (model.Booking, error) {
	query := `
		UPDATE bookings
		SET status = 'canceled'
		WHERE id = $1
		RETURNING id, slot_id, user_id, conference_link, status, created_at
	`
	var b model.Booking
	err := p.db.QueryRowContext(ctx, query, bookingID).Scan(&b.ID, &b.SlotID, &b.UserID, &b.ConferenceLink, &b.Status, &b.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Booking{}, persistence.ErrBookingNotFound
		}
		return model.Booking{}, err
	}
	return b, nil
}

func (p *postgresBookingRepository) CreateBooking(ctx context.Context, userID, slotID string) (model.Booking, error) {
	query := `
        INSERT INTO bookings (slot_id, user_id)
        VALUES ($1, $2)
        RETURNING id, slot_id, user_id, status, created_at
    `
	var b model.Booking
	err := p.db.QueryRowContext(ctx, query, slotID, userID).Scan(
		&b.ID, &b.SlotID, &b.UserID, &b.Status, &b.CreatedAt,
	)
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23505" {
			return model.Booking{}, persistence.ErrSlotIDAlreadyBooked
		}
		if errors.Is(err, sql.ErrNoRows) {
			return model.Booking{}, persistence.ErrSlotNotFound
		}
		return model.Booking{}, err
	}
	return b, nil
}

func (p *postgresBookingRepository) ListUserBookings(ctx context.Context, userID string) ([]model.Booking, error) {
	query := `
		SELECT id, slot_id, user_id, conference_link, status, created_at
		FROM bookings
		WHERE user_id = $1
		ORDER BY created_at DESC
	`
	rows, err := p.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer func() {
		if errClose := rows.Close(); errClose != nil {
			log.Println("failed to close rows: ", errClose)
		}
	}()

	var bookings []model.Booking
	for rows.Next() {
		var b model.Booking
		if err := rows.Scan(&b.ID, &b.SlotID, &b.UserID, &b.ConferenceLink, &b.Status, &b.CreatedAt); err != nil {
			return nil, err
		}
		bookings = append(bookings, b)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return bookings, nil
}

func (p *postgresBookingRepository) GetBooking(ctx context.Context, bookingID string) (model.Booking, error) {
	query := `
		SELECT id, slot_id, user_id, conference_link, status, created_at
		FROM bookings
		WHERE id = $1
	`
	var b model.Booking
	err := p.db.QueryRowContext(ctx, query, bookingID).Scan(
		&b.ID, &b.SlotID, &b.UserID, &b.ConferenceLink, &b.Status, &b.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Booking{}, persistence.ErrBookingNotFound
		}
		return model.Booking{}, err
	}
	return b, nil
}

func (p *postgresBookingRepository) GetBookedSlots(ctx context.Context, roomID string, date time.Time) ([]model.Slot, error) {
	query := `
        SELECT s.id, s.room_id, s.start_time, s.end_time, s.created_at
        FROM slots s
        JOIN bookings b ON b.slot_id = s.id
        WHERE s.room_id = $1
          AND s.start_time >= $2
          AND s.start_time < $3
    `
	startOfDay := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	endOfDay := startOfDay.Add(24 * time.Hour)

	rows, err := p.db.QueryContext(ctx, query, roomID, startOfDay, endOfDay)
	if err != nil {
		return nil, err
	}
	defer func() {
		if errClose := rows.Close(); errClose != nil {
			log.Println("failed to close rows: ", errClose)
		}
	}()

	var slots []model.Slot
	for rows.Next() {
		var s model.Slot
		if err := rows.Scan(&s.ID, &s.RoomID, &s.StartTime, &s.EndTime, &s.CreatedAt); err != nil {
			return nil, err
		}
		slots = append(slots, s)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return slots, nil
}

func (p *postgresBookingRepository) AddConferenceLink(ctx context.Context,
	bookingID string, link string) (model.Booking, error) {
	query := `
		UPDATE bookings
		SET conference_link = $1
		WHERE id = $2
		RETURNING id, slot_id, user_id, status, conference_link, created_at;
	`
	var booking model.Booking
	err := p.db.QueryRowContext(ctx, query, link, bookingID).Scan(
		&booking.ID,
		&booking.SlotID,
		&booking.UserID,
		&booking.Status,
		&booking.ConferenceLink,
		&booking.CreatedAt,
	)
	if err != nil {
		return model.Booking{}, err
	}
	return booking, nil
}

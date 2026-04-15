package persistence

import (
	"context"
	"time"

	"github.com/avito-internships/test-backend-1-mxdnght0/internal/model"
)

type SlotRepository interface {
	CreateSlot(ctx context.Context, roomID string, startTime time.Time, endTime time.Time) (model.Slot, error)
	GetSlot(ctx context.Context, slotID string) (model.Slot, error)
	GetSlotsByRoomAndDate(ctx context.Context, roomID string, date time.Time) ([]model.Slot, error)
}

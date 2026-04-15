package slotservice

import (
	"context"
)

type SlotService interface {
	ListSlots(ctx context.Context, req ListSlotsRequest) (ListSlotsResponse, error)
}

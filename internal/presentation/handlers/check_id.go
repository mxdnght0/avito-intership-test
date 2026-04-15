package handlers

import (
	"github.com/google/uuid"
)

func checkID(id string) bool {
	if _, err := uuid.Parse(id); err != nil {
		return false
	}

	return true
}

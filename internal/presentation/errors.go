package presentation

import "github.com/gin-gonic/gin"

var (
	InvalidRequest = gin.H{
		"error": gin.H{
			"code":    "INVALID_REQUEST",
			"message": "invalid request",
		},
	}

	SlotIsAlreadyBooked = gin.H{
		"error": gin.H{
			"code":    "SLOT_ALREADY_BOOKED",
			"message": "slot is already booked",
		},
	}

	ForbiddenCancelBooking = gin.H{
		"error": gin.H{
			"code":    "FORBIDDEN",
			"message": "cannot cancel another user's booking",
		},
	}

	InternalError = gin.H{
		"error": gin.H{
			"code":    "INVALID_REQUEST",
			"message": "invalid request",
		},
	}
)

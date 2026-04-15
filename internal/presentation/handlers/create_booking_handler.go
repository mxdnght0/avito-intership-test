package handlers

import (
	"errors"
	"log"
	"net/http"

	"github.com/avito-internships/test-backend-1-mxdnght0/internal/application/interfaces/service/bookingservice"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/application/service"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/presentation"
	"github.com/gin-gonic/gin"
)

// NewCreateBookingHandler создает handler, который создает бронь на слот (только user).
//
// @Summary      Создать бронь на слот (только user)
// @Description  userId берется из JWT; если слот в прошлом — 400
// @Tags         Bookings
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        createBookingRequest body swaggertypes.CreateBookingRequest true "Параметры брони"
// @Success      201   {object} swaggertypes.BookingResponse
// @Failure      400   {object} swaggertypes.InvalidErrorResponse
// @Failure      401   {object} swaggertypes.InvalidErrorResponse
// @Failure      403   {object} swaggertypes.InvalidErrorResponse
// @Failure      404   {object} swaggertypes.InvalidErrorResponse
// @Failure      409   {object} swaggertypes.InvalidErrorResponse
// @Failure      500   {object} swaggertypes.InternalErrorResponse
// @Router       /bookings/create [post]
func NewCreateBookingHandler(svc bookingservice.BookingService) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := c.MustGet("user_id").(string)
		if !ok {
			c.AbortWithStatusJSON(http.StatusInternalServerError, presentation.InternalError)
			log.Println("userID not found in context")
			return
		}

		req := bookingservice.CreateBookingRequest{UserID: userID}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, presentation.InvalidRequest)
			log.Println(err)
			return
		}

		if !checkID(req.SlotID) {
			c.AbortWithStatusJSON(http.StatusBadRequest, presentation.InvalidRequest)
			log.Println("invalid id")
			return
		}

		resp, err := svc.CreateBooking(c.Request.Context(), req)
		if err != nil {
			if errors.Is(err, service.ErrSlotNotFound) {
				c.AbortWithStatusJSON(http.StatusNotFound, presentation.InvalidRequest)
				log.Println(err)
				return
			}

			if errors.Is(err, service.ErrSlotIsAlreadyBooked) {
				c.AbortWithStatusJSON(http.StatusConflict, presentation.SlotIsAlreadyBooked)
				log.Println(err)
				return
			}

			if errors.Is(err, service.ErrSlotInPast) {
				c.AbortWithStatusJSON(http.StatusConflict, presentation.InvalidRequest)
				log.Println(err)
				return
			}

			c.AbortWithStatusJSON(http.StatusInternalServerError, presentation.InternalError)
			log.Println(err)
			return
		}

		c.JSON(http.StatusCreated, gin.H{
			"booking": resp,
		})
	}
}

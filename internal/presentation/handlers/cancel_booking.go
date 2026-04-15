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

// NewCancelBookingHandler создает handler, который отменяет бронь пользователя (только свою).
//
// @Summary      Отменить бронь (только своя бронь, только user)
// @Description  Операция идемпотентна; нельзя отменить чужую бронь
// @Tags         Bookings
// @Security     BearerAuth
// @Produce      json
// @Param        bookingId path string true "ID брони"
// @Success      200   {object} swaggertypes.CancelBookingResponse
// @Failure      401   {object} swaggertypes.InvalidErrorResponse
// @Failure      403   {object} swaggertypes.ForbiddenErrorResponse
// @Failure      404   {object} swaggertypes.InvalidErrorResponse
// @Failure      500   {object} swaggertypes.InternalErrorResponse
// @Router       /bookings/{bookingId}/cancel [post]
func NewCancelBookingHandler(svc bookingservice.BookingService) gin.HandlerFunc {
	return func(c *gin.Context) {
		bookingID := c.Param("bookingId")

		userID, ok := c.MustGet("user_id").(string)
		if !ok {
			c.AbortWithStatusJSON(http.StatusInternalServerError, presentation.InternalError)
			log.Println("userID not found in context")
			return
		}

		req := bookingservice.CancelBookingRequest{UserID: userID, BookingID: bookingID}

		if !checkID(req.BookingID) || !checkID(req.UserID) {
			c.AbortWithStatusJSON(http.StatusBadRequest, presentation.InvalidRequest)
			log.Println("invalid id")
			return
		}

		resp, err := svc.CancelBooking(c.Request.Context(), req)
		if err != nil {
			if errors.Is(err, service.ErrBookingNotFound) {
				c.AbortWithStatusJSON(http.StatusNotFound, presentation.InvalidRequest)
				log.Println(err)
				return
			}

			if errors.Is(err, service.ErrForbiddenCancelBooking) {
				c.AbortWithStatusJSON(http.StatusForbidden, presentation.ForbiddenCancelBooking)
				log.Println(err)
				return
			}

			c.AbortWithStatusJSON(http.StatusInternalServerError, presentation.InternalError)
			log.Println(err)
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"booking": resp,
		})
	}
}

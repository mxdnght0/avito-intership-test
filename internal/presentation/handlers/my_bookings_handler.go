package handlers

import (
	"log"
	"net/http"

	"github.com/avito-internships/test-backend-1-mxdnght0/internal/application/interfaces/service/bookingservice"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/presentation"
	"github.com/gin-gonic/gin"
)

// NewMyBookingsHandler создает handler, который возвращает список броней текущего пользователя.
//
// @Summary      Список броней текущего пользователя (только user)
// @Description  Возвращает брони на будущие слоты для пользователя из JWT
// @Tags         Bookings
// @Security     BearerAuth
// @Produce      json
// @Success      200   {object} swaggertypes.ListUserBookingsResponse
// @Failure      401   {object} swaggertypes.InvalidErrorResponse
// @Failure      403   {object} swaggertypes.InvalidErrorResponse
// @Failure      500   {object} swaggertypes.InternalErrorResponse
// @Router       /bookings/my [get]
func NewMyBookingsHandler(svc bookingservice.BookingService) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := c.MustGet("user_id").(string)
		if !ok {
			c.AbortWithStatusJSON(http.StatusInternalServerError, presentation.InternalError)
			log.Println("userID not found in context")
			return
		}

		req := bookingservice.ListUserBookingsRequest{UserID: userID}

		if err := c.ShouldBindQuery(&req); err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, presentation.InvalidRequest)
			log.Println(err)
			return
		}

		resp, err := svc.ListUserBookings(c.Request.Context(), req)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, presentation.InternalError)
			log.Println(err)
			return
		}

		c.JSON(http.StatusCreated, resp)
	}
}

package handlers

import (
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/avito-internships/test-backend-1-mxdnght0/internal/application/interfaces/service/bookingservice"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/presentation"
	"github.com/gin-gonic/gin"
)

const (
	defaultPage     = 1
	defaultPageSize = 20
	maxPageSize     = 100
)

// NewListBookingsHandler создает handler, который возвращает список всех броней с пагинацией.
//
// @Summary      Список всех броней с пагинацией (только admin)
// @Description  Только для роли admin; поддерживает параметры page и pageSize
// @Tags         Bookings
// @Security     BearerAuth
// @Produce      json
// @Param        page     query int false "Номер страницы (c 1)"
// @Param        pageSize query int false "Размер страницы (до 100)"
// @Success      200   {object} swaggertypes.ListBookingsResponse
// @Failure      400   {object} swaggertypes.InvalidErrorResponse
// @Failure      401   {object} swaggertypes.InvalidErrorResponse
// @Failure      403   {object} swaggertypes.InvalidErrorResponse
// @Failure      500   {object} swaggertypes.InternalErrorResponse
// @Router       /bookings/list [get]
func NewListBookingsHandler(svc bookingservice.BookingService) gin.HandlerFunc {
	return func(c *gin.Context) {
		pageStr := c.Query("page")
		pageSizeStr := c.Query("pageSize")

		page, err := parsePositiveInt(pageStr, defaultPage)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, presentation.InvalidRequest)
			log.Println(err)
			return
		}
		pageSize, err := parsePositiveInt(pageSizeStr, defaultPageSize)
		if err != nil || pageSize > maxPageSize {
			c.AbortWithStatusJSON(http.StatusBadRequest, presentation.InvalidRequest)
			log.Println(err)
			return
		}

		req := bookingservice.ListBookingsRequest{
			Page:     page,
			PageSize: pageSize,
		}

		resp, err := svc.ListBookings(c.Request.Context(), req)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, presentation.InternalError)
			log.Println(err)
			return
		}

		c.JSON(http.StatusCreated, resp)
	}
}

func parsePositiveInt(value string, defaultValue int) (int, error) {
	if value == "" {
		return defaultValue, nil
	}
	n, err := strconv.Atoi(value)
	if err != nil || n < 1 {
		return 0, fmt.Errorf("must be a positive integer")
	}
	return n, nil
}

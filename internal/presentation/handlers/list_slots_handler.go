package handlers

import (
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/avito-internships/test-backend-1-mxdnght0/internal/application/interfaces/service/slotservice"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/application/service"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/presentation"
	"github.com/gin-gonic/gin"
)

// NewListSlotsHandler создает handler, который возвращает список слотов переговорки на дату.
//
// @Summary      Список доступных слотов переговорки по дате
// @Description  Возвращает слоты, не занятые активной бронью.
// @Tags         Slots
// @Security     BearerAuth
// @Produce      json
// @Param        roomId path string true "ID переговорки"
// @Param        date   query string true "Дата бронирования, формат YYYY-MM-DD"
// @Success      200   {object} swaggertypes.ListSlotsResponse
// @Failure      400   {object} swaggertypes.InvalidErrorResponse
// @Failure      401   {object} swaggertypes.InvalidErrorResponse
// @Failure      404   {object} swaggertypes.InvalidErrorResponse
// @Failure      500   {object} swaggertypes.InternalErrorResponse
// @Router       /rooms/{roomId}/slots/list [get]
func NewListSlotsHandler(svc slotservice.SlotService) gin.HandlerFunc {
	return func(c *gin.Context) {
		roomID := c.Param("roomId")
		if !checkID(roomID) {
			c.AbortWithStatusJSON(http.StatusBadRequest, presentation.InvalidRequest)
			log.Println("invalid id")
			return
		}
		dateStr := c.Query("date")

		if dateStr == "" {
			c.AbortWithStatusJSON(http.StatusBadRequest, presentation.InvalidRequest)
			log.Println("date is empty")
			return
		}

		date, err := time.Parse("2006-01-02", dateStr)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, presentation.InvalidRequest)
			log.Println(err)
			return
		}

		req := slotservice.ListSlotsRequest{
			RoomID: roomID,
			Date:   date,
		}

		resp, err := svc.ListSlots(c.Request.Context(), req)
		if err != nil {
			if errors.Is(err, service.ErrRoomNotFound) {
				c.AbortWithStatusJSON(http.StatusNotFound, presentation.InvalidRequest)
				log.Println(err)
				return
			}

			c.AbortWithStatusJSON(http.StatusInternalServerError, presentation.InternalError)
			log.Println(err)
			return
		}

		c.JSON(http.StatusOK, resp)
	}
}

package handlers

import (
	"errors"
	"log"
	"net/http"

	"github.com/avito-internships/test-backend-1-mxdnght0/internal/application/interfaces/service/scheduleservice"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/application/service"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/presentation"
	"github.com/gin-gonic/gin"
)

// NewCreateScheduleHandler создает handler, который создает расписание переговорки.
//
// @Summary      Создать расписание переговорки (только admin, только один раз)
// @Description  Расписание можно создать только один раз для каждой переговорки. Длительность слота 30 мин.
// @Tags         Schedules
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        roomId path string true "ID переговорки"
// @Param        scheduleRequest body swaggertypes.CreateScheduleRequest true "Параметры расписания"
// @Success      201   {object} swaggertypes.CreateScheduleResponse
// @Failure      400   {object} swaggertypes.InvalidErrorResponse
// @Failure      401   {object} swaggertypes.InvalidErrorResponse
// @Failure      403   {object} swaggertypes.InvalidErrorResponse
// @Failure      404   {object} swaggertypes.InvalidErrorResponse
// @Failure      409   {object} swaggertypes.InvalidErrorResponse
// @Failure      500   {object} swaggertypes.InternalErrorResponse
// @Router       /rooms/{roomId}/schedule/create [post]
func NewCreateScheduleHandler(svc scheduleservice.ScheduleService) gin.HandlerFunc {
	return func(c *gin.Context) {
		roomID := c.Param("roomId")
		if !checkID(roomID) {
			c.AbortWithStatusJSON(http.StatusBadRequest, presentation.InvalidRequest)
			log.Println("invalid id")
			return
		}

		var req scheduleservice.CreateScheduleRequest
		req.RoomID = roomID

		if err := c.ShouldBindJSON(&req); err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, presentation.InvalidRequest)
			log.Println(err)
			return
		}

		resp, err := svc.CreateSchedule(c.Request.Context(), req)
		if err != nil {
			if errors.Is(err, service.ErrInvalidWeekday) {
				c.AbortWithStatusJSON(http.StatusBadRequest, presentation.InvalidRequest)
				log.Println(err)
				return
			}

			if errors.Is(err, service.ErrRoomNotFound) {
				c.AbortWithStatusJSON(http.StatusNotFound, presentation.InvalidRequest)
				log.Println(err)
				return
			}

			if errors.Is(err, service.ErrScheduleIsAlreadyExists) {
				c.AbortWithStatusJSON(http.StatusConflict, presentation.InvalidRequest)
				log.Println(err)
				return
			}

			c.AbortWithStatusJSON(http.StatusInternalServerError, presentation.InternalError)
			log.Println(err)
			return
		}

		c.JSON(http.StatusCreated, gin.H{
			"schedule": resp,
		})
	}
}

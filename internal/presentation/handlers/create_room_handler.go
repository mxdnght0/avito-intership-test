package handlers

import (
	"log"
	"net/http"

	"github.com/avito-internships/test-backend-1-mxdnght0/internal/application/interfaces/service/roomservice"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/presentation"
	"github.com/gin-gonic/gin"
)

// NewCreateRoomHandler создает handler, который создает переговорку (только admin).
//
// @Summary      Создать переговорку (только admin)
// @Tags         Rooms
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        createRoomRequest body swaggertypes.CreateRoomRequest true "Параметры комнаты"
// @Success      201   {object} swaggertypes.CreateRoomResponse
// @Failure      400   {object} swaggertypes.InvalidErrorResponse
// @Failure      401   {object} swaggertypes.InvalidErrorResponse
// @Failure      403   {object} swaggertypes.InvalidErrorResponse
// @Failure      500   {object} swaggertypes.InternalErrorResponse
// @Router       /rooms/create [post]
func NewCreateRoomHandler(svc roomservice.RoomService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req roomservice.CreateRoomRequest

		if err := c.ShouldBindJSON(&req); err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, presentation.InvalidRequest)
			log.Println(err)
			return
		}

		resp, err := svc.CreateRoom(c.Request.Context(), req)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, presentation.InternalError)
			log.Println(err)
			return
		}

		c.JSON(http.StatusCreated, gin.H{
			"room": resp,
		})
	}
}

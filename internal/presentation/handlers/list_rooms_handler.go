package handlers

import (
	"log"
	"net/http"

	"github.com/avito-internships/test-backend-1-mxdnght0/internal/application/interfaces/service/roomservice"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/presentation"
	"github.com/gin-gonic/gin"
)

// NewListRoomsHandler создает handler, который возвращает список переговорок.
//
// @Summary      Список переговорок (admin и user)
// @Tags         Rooms
// @Security     BearerAuth
// @Produce      json
// @Success      200   {object} swaggertypes.ListRoomsResponse
// @Failure      401   {object} swaggertypes.InvalidErrorResponse
// @Failure      500   {object} swaggertypes.InternalErrorResponse
// @Router       /rooms/list [get]
func NewListRoomsHandler(svc roomservice.RoomService) gin.HandlerFunc {
	return func(c *gin.Context) {
		resp, err := svc.List(c.Request.Context())
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, presentation.InternalError)
			log.Println(err)
			return
		}

		c.JSON(http.StatusOK, resp)
	}
}

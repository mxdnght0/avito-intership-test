package handlers

import (
	"errors"
	"log"
	"net/http"

	"github.com/avito-internships/test-backend-1-mxdnght0/internal/application/interfaces/service/userservice"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/application/service"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/presentation"
	"github.com/gin-gonic/gin"
)

// NewDummyLoginHandler создает handler, который выдает тестовый JWT по роли.
//
// @Summary      Получить тестовый JWT по роли (ОБЯЗАТЕЛЬНО)
// @Description  Выдаёт тестовый JWT для указанной роли (admin/user)
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        dummyLoginRequest body swaggertypes.DummyLoginRequest true "Роль (admin/user)"
// @Success      200   {object} swaggertypes.DummyLoginResponse
// @Failure      400   {object} swaggertypes.InvalidErrorResponse
// @Failure      500   {object} swaggertypes.InternalErrorResponse
// @Router       /dummyLogin [post]
func NewDummyLoginHandler(svc userservice.UserService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req userservice.DummyLoginRequest

		if err := c.ShouldBindJSON(&req); err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, presentation.InvalidRequest)
			log.Println(err)
			return
		}

		resp, err := svc.DummyLogin(c.Request.Context(), req)
		if err != nil {
			if errors.Is(err, service.ErrInvalidRole) {
				c.AbortWithStatusJSON(http.StatusBadRequest, presentation.InvalidRequest)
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

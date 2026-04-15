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

// NewLoginHandler создает handler, который выполняет авторизацию по email и паролю.
//
// @Summary      Авторизация по email и паролю (доп. задача)
// @Description  Авторизует пользователя по email и паролю, возвращает JWT.
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        loginRequest body swaggertypes.LoginUserRequest true "Данные для входа"
// @Success      200   {object} swaggertypes.LoginUserResponse
// @Failure      401   {object} swaggertypes.InvalidErrorResponse
// @Failure      500   {object} swaggertypes.InternalErrorResponse
// @Router       /login [post]
func NewLoginHandler(svc userservice.UserService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req userservice.LoginUserRequest

		if err := c.ShouldBindJSON(&req); err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, presentation.InvalidRequest)
			log.Println(err)
			return
		}

		resp, err := svc.LoginUser(c.Request.Context(), req)
		if err != nil {
			if errors.Is(err, service.ErrInvalidCredentials) {
				c.AbortWithStatusJSON(http.StatusUnauthorized, presentation.InvalidRequest)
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

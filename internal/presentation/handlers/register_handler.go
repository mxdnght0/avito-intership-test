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

// NewRegisterHandler создает handler, который регистрирует нового пользователя.
//
// @Summary      Регистрация пользователя (доп. задача)
// @Description  Создаёт нового пользователя и возвращает его данные.
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        registerRequest body swaggertypes.RegisterUserRequest true "Данные пользователя"
// @Success      201   {object} swaggertypes.RegisterUserResponse
// @Failure      400   {object} swaggertypes.InvalidErrorResponse
// @Failure      500   {object} swaggertypes.InternalErrorResponse
// @Router       /register [post]
func NewRegisterHandler(svc userservice.UserService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req userservice.RegisterUserRequest

		if err := c.ShouldBindJSON(&req); err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, presentation.InvalidRequest)
			log.Println(err)
			return
		}

		resp, err := svc.RegisterUser(c.Request.Context(), req)
		if err != nil {
			if errors.Is(err, service.ErrEmailIsAlreadyExists) {
				c.AbortWithStatusJSON(http.StatusBadRequest, presentation.InvalidRequest)
				log.Println(err)
				return
			}

			if errors.Is(err, service.ErrInvalidRole) {
				c.AbortWithStatusJSON(http.StatusBadRequest, presentation.InvalidRequest)
				log.Println(err)
				return
			}

			c.AbortWithStatusJSON(http.StatusInternalServerError, presentation.InternalError)
			log.Println(err)
			return
		}

		c.JSON(http.StatusCreated, gin.H{
			"user": resp,
		})
	}
}

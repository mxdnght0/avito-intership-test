package middleware

import (
	"log"
	"net/http"

	"github.com/avito-internships/test-backend-1-mxdnght0/internal/model"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/presentation"
	"github.com/gin-gonic/gin"
)

func NewRoleMiddleware(requiredRole model.UserRole) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, ok := c.Get("role")
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, presentation.InvalidRequest)
			log.Println("role not found")
			return
		}

		roleStr, ok := role.(string)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, presentation.InvalidRequest)
			log.Println("role is not string")
			return
		}

		if roleStr != string(requiredRole) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, presentation.InvalidRequest)
			log.Println("role is not valid: ", roleStr)
			return
		}

		c.Next()
	}
}

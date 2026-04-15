package middleware

import (
	"log"
	"net/http"
	"strings"

	"github.com/avito-internships/test-backend-1-mxdnght0/internal/presentation"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func NewAuthMiddleware(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, presentation.InvalidRequest)
			log.Println("auth header is empty")
			return
		}

		const prefix = "Bearer "
		if !strings.HasPrefix(authHeader, prefix) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, presentation.InvalidRequest)
			log.Println("Bearer prefix not found")
			return
		}

		tokenStr := strings.TrimPrefix(authHeader, prefix)

		token, err := jwt.Parse(tokenStr, func(_ *jwt.Token) (interface{}, error) {
			return []byte(secret), nil
		}, jwt.WithValidMethods([]string{"HS256"}))

		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, presentation.InvalidRequest)
			if err != nil {
				log.Println(err)
			} else {
				log.Println("invalid token")
			}
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, presentation.InvalidRequest)
			log.Println("invalid claims")
			return
		}

		userIDVal, ok := claims["user_id"]
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, presentation.InvalidRequest)
			log.Println("user id not found")
			return
		}
		userID, ok := userIDVal.(string)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, presentation.InvalidRequest)
			log.Printf("user_id claim is not string: %T: %#v", userIDVal, userIDVal)
			return
		}

		roleVal, ok := claims["role"]
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, presentation.InvalidRequest)
			log.Println("role not found")
			return
		}

		role, ok := roleVal.(string)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, presentation.InvalidRequest)
			log.Printf("role claim is not string: %T: %#v", roleVal, roleVal)
			return
		}

		c.Set("user_id", userID)
		c.Set("role", role)
		c.Next()
	}
}

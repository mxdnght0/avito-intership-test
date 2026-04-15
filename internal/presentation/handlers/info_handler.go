package handlers

import "github.com/gin-gonic/gin"

// InfoHandler возвращает статус 200 OK для проверки живости.
//
// @Summary      Проверка живости сервиса
// @Description  Эндпоинт для healthcheck, всегда возвращает 200 OK без тела
// @Tags         Info
// @Success      200 {string} string "ok"
// @Router       /info [get]
func InfoHandler(c *gin.Context) {
	c.Status(200)
}

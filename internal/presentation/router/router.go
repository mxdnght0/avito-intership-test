package router

import (
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/application/interfaces/service/bookingservice"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/application/interfaces/service/roomservice"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/application/interfaces/service/scheduleservice"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/application/interfaces/service/slotservice"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/application/interfaces/service/userservice"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/model"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/presentation/handlers"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/presentation/middleware"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func NewRouter(bookingService bookingservice.BookingService,
	roomService roomservice.RoomService,
	scheduleService scheduleservice.ScheduleService,
	slotService slotservice.SlotService,
	userService userservice.UserService,
	jwtSecret string) *gin.Engine {
	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowAllOrigins: true,
		AllowMethods:    []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:    []string{"Origin", "Authorization", "Content-Type"},
	}))

	r.Use(gin.Recovery())

	r.GET("/_info", handlers.InfoHandler)

	r.POST("/register", handlers.NewRegisterHandler(userService))
	r.POST("/login", handlers.NewLoginHandler(userService))
	r.POST("/dummyLogin", handlers.NewDummyLoginHandler(userService))

	auth := r.Group("/")
	auth.Use(middleware.NewAuthMiddleware(jwtSecret))

	auth.GET("/rooms/list", handlers.NewListRoomsHandler(roomService))
	adminOnly := auth.Group("/")
	adminOnly.Use(middleware.NewRoleMiddleware(model.UserRoleAdmin))
	adminOnly.POST("/rooms/create", handlers.NewCreateRoomHandler(roomService))

	adminOnly.POST("/rooms/:roomId/schedule/create", handlers.NewCreateScheduleHandler(scheduleService))

	auth.GET("/rooms/:roomId/slots/list", handlers.NewListSlotsHandler(slotService))

	userOnly := auth.Group("/")
	userOnly.Use(middleware.NewRoleMiddleware(model.UserRoleUser))
	userOnly.POST("/bookings/create", handlers.NewCreateBookingHandler(bookingService))
	userOnly.GET("/bookings/my", handlers.NewMyBookingsHandler(bookingService))
	userOnly.POST("/bookings/:bookingId/cancel", handlers.NewCancelBookingHandler(bookingService))

	adminOnly.GET("/bookings/list", handlers.NewListBookingsHandler(bookingService))

	return r
}

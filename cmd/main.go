package main

import (
	"fmt"
	"log"
	"os"

	"database/sql"

	"github.com/avito-internships/test-backend-1-mxdnght0/internal/application/service"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/infrastructure/conference"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/infrastructure/persistence/repository"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/presentation/router"
	_ "github.com/lib/pq"
)

// @title Example API
// @version 1.0
// @description Тестовый сервис бронирования
// @host localhost:8080
// @BasePath /
func main() {
	dbUser := os.Getenv("POSTGRES_USER")
	dbPass := os.Getenv("POSTGRES_PASSWORD")
	dbHost := os.Getenv("POSTGRES_HOST")
	dbPort := os.Getenv("POSTGRES_PORT")
	dbName := os.Getenv("POSTGRES_DB")
	testDbName := os.Getenv("POSTGRES_TEST_DB")
	secret := os.Getenv("SECRET")
	appPort := os.Getenv("APP_PORT")

	if dbUser == "" || dbPass == "" || dbHost == "" || dbPort == "" || dbName == "" || secret == "" || appPort == "" ||
		testDbName == "" {
		log.Fatalf("Environment variables not set")
	}

	appEnv := os.Getenv("APP_ENV")
	if appEnv != "prod" {
		dbName = testDbName
	}

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", dbUser, dbPass, dbHost, dbPort, dbName)
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("failed to open db: %v", err)
	}
	defer func() {
		if errClose := db.Close(); errClose != nil {
			log.Println("failed to close db: ", errClose)
		}
	}()
	if err := db.Ping(); err != nil {
		log.Fatalf("failed to connect to db: %v", err)
	}

	bookingRepository := repository.NewBookingRepository(db)
	roomRepository := repository.NewRoomRepository(db)
	scheduleRepository := repository.NewScheduleRepository(db)
	slotRepository := repository.NewSlotRepository(db)
	userRepository := repository.NewUserRepository(db)

	bookingService := service.NewBookingService(bookingRepository, slotRepository, &conference.MockConferenceService{})
	roomService := service.NewRoomService(roomRepository)
	scheduleService := service.NewScheduleService(scheduleRepository)
	slotService := service.NewSlotService(slotRepository, scheduleRepository, bookingRepository)
	userService := service.NewUserService(userRepository, secret)

	r := router.NewRouter(bookingService, roomService, scheduleService, slotService, userService, secret)

	log.Printf("Starting server at %s", appPort)
	if err := r.Run(":" + appPort); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

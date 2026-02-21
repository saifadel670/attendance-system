package main

import (
	"log"

	"attendance-system/internal/config"
	"attendance-system/internal/delivery/http"
	"attendance-system/internal/delivery/http/handler"
	"attendance-system/internal/infrastructure/database"
	"attendance-system/internal/repository"
	"attendance-system/internal/usecase"
)

func main() {

	cfg := config.Load()

	db, err := database.NewPostgresDB(cfg.Database)
	if err != nil {
		log.Fatal("Database connection failed:", err)
	}
	defer db.Close()

	userRepo := repository.NewUserRepository(db)
	attendanceRepo := repository.NewAttendanceRepository(db)

	userUC := usecase.NewUserUsecase(userRepo)
	attendanceUC := usecase.NewAttendanceUsecase(attendanceRepo)

	authHandler := handler.NewAuthHandler(userUC, attendanceUC)
	userHandler := handler.NewUserHandler(userUC)
	attendanceHandler := handler.NewAttendanceHandler(attendanceUC)

	e := http.SetupRouter(authHandler, userHandler, attendanceHandler, cfg.JWT)

	log.Printf("Server starting on port %s", cfg.App.Port)
	if err := e.Start(":" + cfg.App.Port); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}

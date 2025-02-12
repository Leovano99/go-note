package main

import (
	"log"

	"go-note/internal/config"
	"go-note/internal/delivery/http"
	"go-note/internal/infrastructure/database"
	infraRepo "go-note/internal/infrastructure/repository"
	"go-note/internal/usecase"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig()

	// Initialize MongoDB
	mongoDB, err := database.NewMongoDB(cfg.MongoURI, cfg.MongoDBName)
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}
	defer mongoDB.Close()

	// Initialize repositories
	userRepo := infraRepo.NewUserRepository(mongoDB.Database)
	noteRepo := infraRepo.NewNoteRepository(mongoDB.Database)

	// Initialize use cases
	userUsecase := usecase.NewUserUsecase(userRepo, cfg.JWTSecret)
	noteUsecase := usecase.NewNoteUsecase(noteRepo)

	// Initialize Echo
	e := echo.New()

	// Add validator
	e.Validator = &CustomValidator{validator: validator.New()}

	// Setup routes
	http.Router(e, userUsecase, noteUsecase, cfg.JWTSecret)

	// Start server
	log.Printf("Server starting on port %s", cfg.ServerPort)
	if err := e.Start(":" + cfg.ServerPort); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

// CustomValidator is a validator for Echo using go-playground/validator
type CustomValidator struct {
	validator *validator.Validate
}

func (cv *CustomValidator) Validate(i interface{}) error {
	return cv.validator.Struct(i)
}

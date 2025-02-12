package http

import (
	"go-note/internal/delivery/http/handler"
	authMiddleware "go-note/internal/delivery/http/middleware"
	"go-note/internal/usecase"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

// Router sets up all routes
func Router(e *echo.Echo, userUsecase usecase.UserUsecase, noteUsecase usecase.NoteUsecase, jwtSecret string) {
	// Middleware
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	// Handlers
	userHandler := handler.NewUserHandler(userUsecase)
	noteHandler := handler.NewNoteHandler(noteUsecase)

	// Public routes
	api := e.Group("/api/v1")
	api.POST("/register", userHandler.Register)
	api.POST("/login", userHandler.Login)

	// Protected routes (require authentication)
	protected := api.Group("")
	protected.Use(authMiddleware.AuthMiddleware(jwtSecret))

	// Note routes
	protected.POST("/notes", noteHandler.CreateNote)
	protected.GET("/notes", noteHandler.ListNotes)
	protected.GET("/notes/:id", noteHandler.GetNoteByID)
	protected.PUT("/notes/:id", noteHandler.UpdateNote)
	protected.POST("/notes/:id/archive", noteHandler.ArchiveNote)
	protected.POST("/notes/:id/unarchive", noteHandler.UnarchiveNote)
	protected.DELETE("/notes/:id", noteHandler.DeleteNote)
}


package main

import (
	"log"
	"task-service/internal/database"
	"task-service/internal/handlers"
	"task-service/internal/middleware"

	"github.com/labstack/echo/v4"
	echomiddleware "github.com/labstack/echo/v4/middleware"
)

func main() {
	// Initialize database
	if err := database.InitDatabase(); err != nil {
		log.Fatal("Failed to initialize database:", err)
	}

	// Initialize Echo
	e := echo.New()

	// Middleware
	e.Use(echomiddleware.Logger())
	e.Use(echomiddleware.Recover())
	e.Use(echomiddleware.CORS())

	// Routes - All task routes require JWT authentication
	api := e.Group("/api/v1")
	api.Use(middleware.JWTMiddleware) // Apply JWT middleware to all routes

	// Task CRUD operations
	api.POST("/tasks", handlers.CreateTask)
	api.GET("/tasks", handlers.GetTasks)
	api.GET("/tasks/:id", handlers.GetTask)
	api.PUT("/tasks/:id", handlers.UpdateTask)
	api.DELETE("/tasks/:id", handlers.DeleteTask)

	// Health check (without JWT)
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(200, map[string]string{
			"status":  "ok",
			"service": "task-service",
		})
	})

	// Start server
	log.Println("Task service starting on port 8081...")
	log.Fatal(e.Start(":8081"))
}

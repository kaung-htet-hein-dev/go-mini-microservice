package main

import (
	"log"
	"user-service/internal/database"
	"user-service/internal/handlers"
	"user-service/internal/middleware"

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

	// Routes
	api := e.Group("/api/v1")

	// Public routes
	api.POST("/register", handlers.RegisterUser)
	api.POST("/login", handlers.LoginUser)

	// Protected routes
	protected := api.Group("")
	protected.Use(middleware.JWTMiddleware)
	protected.GET("/profile", handlers.GetProfile)

	// Health check
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(200, map[string]string{
			"status":  "ok",
			"service": "user-service",
		})
	})

	// Start server
	log.Println("User service starting on port 8080...")
	log.Fatal(e.Start(":8080"))
}

package main

import (
	"backend/controllers"
	"backend/databases"
	"backend/models/repository"
	"backend/service"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found, using environment variables")
	}

	// Initialize database
	if err := databases.InitDB(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// Seed mock users
	if err := databases.SeedUsers(databases.GetDB()); err != nil {
		log.Printf("Warning: Failed to seed users: %v", err)
	}

	// Initialize repository
	userRepo := repository.NewUserRepository(databases.GetDB())

	// Initialize service
	userService := service.NewUserService(userRepo)

	// Initialize controller
	authController := controllers.NewAuthController(userService)

	// Setup Gin router
	router := setupRouter(authController)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Starting server on port %s...", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func setupRouter(authController *controllers.AuthController) *gin.Engine {
	router := gin.Default()

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Authentication routes
		v1.POST("/login", authController.Login)
		v1.POST("/register", authController.Register)
	}

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})

	return router
}

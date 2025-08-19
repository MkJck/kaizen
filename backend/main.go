package main

import (
	"kaizen/config"
	"kaizen/database"
	"kaizen/handlers"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	// Initialize database
	if err := database.InitDatabase(cfg); err != nil {
		log.Fatal("Failed to initialize database:", err)
	}
	defer database.CloseDatabase()

	// Set Gin mode
	gin.SetMode(gin.ReleaseMode)

	// Create Gin router
	r := gin.Default()

	// Add CORS middleware
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	})

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"message": "Kaizen workout tracker is running",
		})
	})

	// API routes
	api := r.Group("/api/v1")
	{
		// User routes
		users := api.Group("/users")
		{
			users.POST("/register", handlers.Register)
			users.POST("/login", handlers.Login)
			users.GET("/profile", handlers.GetProfile)
			users.PUT("/profile", handlers.UpdateProfile)
		}

		// Workout routes
		workouts := api.Group("/workouts")
		{
			workouts.POST("/", handlers.CreateWorkout)
			workouts.GET("/", handlers.GetWorkouts)
			workouts.GET("/:id", handlers.GetWorkout)
			workouts.PUT("/:id", handlers.UpdateWorkout)
			workouts.DELETE("/:id", handlers.DeleteWorkout)
		}
	}

	// Start server
	log.Printf("Starting Kaizen workout tracker on port %s", cfg.GetServerPort())
	if err := r.Run(":" + cfg.GetServerPort()); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

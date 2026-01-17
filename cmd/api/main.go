package main

import (
	"log"

	"github.com/YOUR-USERNAME/retro-game-exchange-api/config"
	"github.com/YOUR-USERNAME/retro-game-exchange-api/internal/database"
	"github.com/YOUR-USERNAME/retro-game-exchange-api/internal/handlers"
	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	// Connect to database
	db, err := database.NewDB(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	// Initialize repositories
	userRepo := database.NewUserRepository(db)
	videoGameRepo := database.NewVideoGameRepository(db)

	// Initialize handlers
	userHandler := handlers.NewUserHandler(userRepo, videoGameRepo)
	gameHandler := handlers.NewVideoGameHandler(videoGameRepo)

	// Setup Gin router
	router := gin.Default()

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// User routes
		v1.POST("/users", userHandler.RegisterUser)
		v1.GET("/users/:id", userHandler.GetUser)
		v1.PUT("/users/:id", userHandler.UpdateUser)
		v1.GET("/users/:id/games", userHandler.GetUserGames)

		// Game routes
		v1.POST("/games", gameHandler.CreateGame)
		v1.GET("/games", gameHandler.GetAllGames)
		v1.GET("/games/:id", gameHandler.GetGame)
		v1.PUT("/games/:id", gameHandler.UpdateGame)
		v1.DELETE("/games/:id", gameHandler.DeleteGame)
	}

	// Start server
	log.Printf("Server starting on port %s", cfg.ServerPort)
	if err := router.Run(":" + cfg.ServerPort); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

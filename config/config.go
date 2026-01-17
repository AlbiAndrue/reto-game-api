package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL string
	ServerPort  string
	JWTSecret   string
}

func Load() (*Config, error) {
	// Try to load .env file
	err := godotenv.Load()
	if err != nil {
		fmt.Println("Warning: .env file not found, using environment variables")
	}

	dbURL := getEnv("DATABASE_URL", "postgres://postgres:@localhost:5432/retro_game_exchange?sslmode=disable")

	// Debug output
	fmt.Println("Loaded DATABASE_URL:", dbURL)

	return &Config{
		DatabaseURL: dbURL,
		ServerPort:  getEnv("SERVER_PORT", "8080"),
		JWTSecret:   getEnv("JWT_SECRET", "your-secret-key-change-this"),
	}, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

package config

import (
	"fmt"
	"os"
)

// Config holds all configuration for the application
type Config struct {
	DatabaseURL   string
	Port          string
	YouTubeAPIKey string
}

// Load reads configuration from environment variables
func Load() (*Config, error) {
	// In the Docker container, these are set by docker-compose.yml
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbUser := os.Getenv("DB_USER")
	dbPass := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")
	apiKey := os.Getenv("YOUTUBE_API_KEY")

	// Set default port if not provided
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Validate required variables
	if dbHost == "" || dbPort == "" || dbUser == "" || dbPass == "" || dbName == "" {
		return nil, fmt.Errorf("DB_HOST, DB_PORT, DB_USER, DB_PASSWORD, and DB_NAME must be set")
	}
	if apiKey == "" {
		return nil, fmt.Errorf("YOUTUBE_API_KEY must be set")
	}

	// Create PostgreSQL connection string
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		dbUser, dbPass, dbHost, dbPort, dbName)

	return &Config{
		DatabaseURL:   dsn,
		Port:          port,
		YouTubeAPIKey: apiKey,
	}, nil
}

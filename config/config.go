package config

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort    string
	DBHost     string
	DBPort     int
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string
	DBTimezone string
	LogLevel   string
}

// LoadConfig loads environment variables from a .env file if it exists,
// then parses and validates environment variables.
func LoadConfig() (*Config, error) {
	// Load .env file if it exists (for local development)
	_ = godotenv.Load()

	cfg := &Config{
		AppPort:    getEnv("APP_PORT", "8080"),
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBUser:     getEnv("DB_USER", "postgres"),
		DBPassword: getEnv("DB_PASSWORD", "postgres"),
		DBName:     getEnv("DB_NAME", "usersdb"),
		DBSSLMode:  getEnv("DB_SSLMODE", "disable"),
		DBTimezone: getEnv("DB_TIMEZONE", "UTC"),
		LogLevel:   getEnv("LOG_LEVEL", "info"),
	}

	// Parse DB_PORT
	portStr := getEnv("DB_PORT", "5432")
	port, err := strconv.Atoi(portStr)
	if err != nil {
		return nil, fmt.Errorf("invalid DB_PORT '%s': must be an integer", portStr)
	}
	cfg.DBPort = port

	// Validate required configuration fields
	if cfg.DBHost == "" {
		return nil, fmt.Errorf("DB_HOST is a required environment variable")
	}
	if cfg.DBUser == "" {
		return nil, fmt.Errorf("DB_USER is a required environment variable")
	}
	if cfg.DBName == "" {
		return nil, fmt.Errorf("DB_NAME is a required environment variable")
	}

	return cfg, nil
}

// Helper to get environment variable with fallback
func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

// FailFast prints an error message and terminates the process.
func FailFast(err error) {
	log.Fatalf("CRITICAL: Failed to load config: %v", err)
}

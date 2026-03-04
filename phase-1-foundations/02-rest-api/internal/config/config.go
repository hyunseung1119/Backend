package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

// Config holds all application configuration.
// Loaded from environment variables — no hardcoded values.
type Config struct {
	Port        string
	DatabaseURL string
	Environment string
}

// Load reads configuration from environment variables.
// Falls back to .env file for local development.
func Load() (*Config, error) {
	// .env 파일이 있으면 로드 (프로덕션에서는 없어도 됨)
	_ = godotenv.Load()

	cfg := &Config{
		Port:        getEnvOrDefault("PORT", "8080"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		Environment: getEnvOrDefault("ENVIRONMENT", "development"),
	}

	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}

	return cfg, nil
}

func getEnvOrDefault(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}

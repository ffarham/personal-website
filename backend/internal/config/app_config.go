package config

import (
	"log"
	"os"
	"strconv"
)

const (
	DEFAULT_PORT     = "8103"
	DEFAULT_HOSTNAME = "0.0.0.0"
)

type AppConfig struct {
	Port         int
	Hostname     string
	GeminiAPIKey string
}

// LoadAppConfig loads the application configuration from environment variables.
func LoadAppConfig() *AppConfig {
	port, err := strconv.Atoi(getEnv("PORT", DEFAULT_PORT))
	if err != nil {
		log.Fatalf("Invalid PORT value: %v", err)
	}

	return &AppConfig{
		Port:         port,
		Hostname:     getEnv("HOSTNAME", DEFAULT_HOSTNAME),
		GeminiAPIKey: getEnv("GEMINI_API_KEY", ""),
	}
}

// getEnv retrieves the value of the environment variable named by key.
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	if defaultValue == "" {
		log.Fatalf("Environment variable %s is not set and no default value is provided", key)
	}
	return defaultValue
}

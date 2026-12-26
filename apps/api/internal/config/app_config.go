package config

import (
	"log"
	"os"
	"strconv"
)

var MyAppConfig = loadAppConfig()

const (
	RTE_DEV  = "dev"
	RTE_PROD = "prod"

	DEFAULT_PORT     = "8103"
	DEFAULT_HOSTNAME = "0.0.0.0"
	DEFAULT_RTE      = RTE_DEV
)

type AppConfig struct {
	Port     int
	Hostname string
	RTE      string

	// GeminiAPIKey is optional outside prod; without it a fake LLM is used.
	GeminiAPIKey string
}

func loadAppConfig() *AppConfig {
	port, err := strconv.Atoi(getEnv("PORT", DEFAULT_PORT))
	if err != nil {
		log.Panicf("Invalid PORT value: %v", err)
	}

	return &AppConfig{
		Port:     port,
		Hostname: getEnv("BIND_ADDRESS", DEFAULT_HOSTNAME),
		RTE:      getEnv("RTE", DEFAULT_RTE),

		GeminiAPIKey: os.Getenv("GEMINI_API_KEY"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	if defaultValue == "" {
		log.Panicf("Environment variable %s is not set and no default value is provided", key)
	}
	return defaultValue
}

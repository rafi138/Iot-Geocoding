package config

import (
	"os"
	"strconv"
)

type Config struct {
	NominatimURL string
	ServerPort   string
	SQLitePath   string
	RateLimitRPM int
	AdminAPIKey  string
}

func Load() *Config {
	return &Config{
		NominatimURL: getEnv("NOMINATIM_URL", "http://localhost:8080"),
		ServerPort:   getEnv("SERVER_PORT", "9000"),
		SQLitePath:   getEnv("SQLITE_PATH", "api_keys.db"),
		RateLimitRPM: getEnvInt("RATE_LIMIT_RPM", 1000),
		AdminAPIKey:  getEnv("ADMIN_API_KEY", "admin-secret-key-change-me"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

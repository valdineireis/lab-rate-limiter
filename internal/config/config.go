package config

import (
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Redis      RedisConfig
	RateLimit  RateLimitConfig
	Server     ServerConfig
}

type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

type RateLimitConfig struct {
	IPRateLimit        int
	IPBlockDuration    time.Duration
	TokenRateLimit     int
	TokenBlockDuration time.Duration
}

type ServerConfig struct {
	Port string
}

func Load() (*Config, error) {
	// Try to load .env file, but don't fail if it doesn't exist
	_ = godotenv.Load()

	config := &Config{
		Redis: RedisConfig{
			Addr:     getEnvOrDefault("REDIS_ADDR", "localhost:6379"),
			Password: getEnvOrDefault("REDIS_PASSWORD", ""),
			DB:       getEnvIntOrDefault("REDIS_DB", 0),
		},
		RateLimit: RateLimitConfig{
			IPRateLimit:        getEnvIntOrDefault("IP_RATE_LIMIT", 10),
			IPBlockDuration:    time.Duration(getEnvIntOrDefault("IP_BLOCK_DURATION", 300)) * time.Second,
			TokenRateLimit:     getEnvIntOrDefault("TOKEN_RATE_LIMIT", 100),
			TokenBlockDuration: time.Duration(getEnvIntOrDefault("TOKEN_BLOCK_DURATION", 300)) * time.Second,
		},
		Server: ServerConfig{
			Port: getEnvOrDefault("SERVER_PORT", "8080"),
		},
	}

	return config, nil
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvIntOrDefault(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

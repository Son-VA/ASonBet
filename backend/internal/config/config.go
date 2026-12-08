package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

// Config holds all env config for the a
type Config struct {
	AppEnv               string
	ServerPort           string
	DBUrl                string
	RedisAddr            string
	RedisPassword        string
	JWTSecret            string
	PaymentWebhookSecret string
}

// Load: Read env vars from .env (if present) and system env
func Load() (*Config, error) {
	// Attempt to load .env from project root
	_ = godotenv.Load("../.env")
	_ = godotenv.Load(".env")

	cfg := &Config{
		AppEnv:               getenv("APP_ENV", "development"),
		ServerPort:           getenv("SERVER_PORT", "8080"),
		DBUrl:                os.Getenv("DB_URL"),
		RedisAddr:            getenv("REDIS_ADDR", "localhost:6379"),
		RedisPassword:        getenv("REDIS_PASSWORD", ""),
		JWTSecret:            os.Getenv("JWT_SECRET"),
		PaymentWebhookSecret: os.Getenv("PAYMENT_WEBHOOK_SECRET"),
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

// validate: Ensure critical config values aint empty
func (c *Config) validate() error {
	if c.DBUrl == "" {
		return fmt.Errorf("DB_URL environment variable is required")
	}
	if c.JWTSecret == "" {
		return fmt.Errorf("JWT_SECRET environment variable is required")
	}
	return nil
}

// getEnv: Return env vars or a fallback default
func getenv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

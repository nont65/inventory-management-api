package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	AppName    string
	AppVersion string
	AppEnv     string
	AppPort    int
	LogLevel   string
}

func Load() (*Config, error) {
	// Load environment variables from .env file if it exists
	if err := godotenv.Load(); err != nil {
		if !os.IsNotExist(err) {
			return nil, fmt.Errorf("error loading .env file: %w", err)
		}
	}

	// Read and validate the APP_PORT environment variable
	port, err := getEnvInt("APP_PORT", 8080)
	if err != nil {
		return nil, err
	}

	// Create a new Config instance with the loaded values
	cfg := &Config{
		AppName:    getEnv("APP_NAME", "inventory-api"),
		AppVersion: getEnv("APP_VERSION", "0.1.0"),
		AppEnv:     getEnv("APP_ENV", "development"),
		AppPort:    port,
		LogLevel:   getEnv("LOG_LEVEL", "info"),
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func getEnv(key, defaultValue string) string {
	value, exists := os.LookupEnv(key)
	if !exists {
		return defaultValue
	}
	return value
}

func getEnvInt(key string, defaultValue int) (int, error) {
	value, exists := os.LookupEnv(key)

	if !exists {
		return defaultValue, nil
	}

	result, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("invalid %s: %w", key, err)
	}

	return result, nil
}

func (c *Config) validate() error {
	if strings.TrimSpace(c.AppName) == "" {
		return fmt.Errorf("APP_NAME must not be empty")
	}

	if strings.TrimSpace(c.AppVersion) == "" {
		return fmt.Errorf("APP_VERSION must not be empty")
	}

	switch c.AppEnv {
	case "development", "staging", "production":
		// Valid environments
	default:
		return fmt.Errorf("invalid APP_ENV: %s", c.AppEnv)
	}

	if c.AppPort < 1 || c.AppPort > 65535 {
		return fmt.Errorf("APP_PORT is out of range")
	}

	switch c.LogLevel {
	case "debug", "info", "warn", "error":
		// Valid log levels
	default:
		return fmt.Errorf("invalid LOG_LEVEL: %s", c.LogLevel)
	}

	return nil
}

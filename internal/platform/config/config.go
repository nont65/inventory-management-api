package config

import (
	"fmt"
	"math"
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

	Database DatabaseConfig
}

type DatabaseConfig struct {
	Host     string
	Port     int
	Name     string
	User     string
	Password string
	SSLMode  string
	MaxConns int
	MinConns int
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

	// Load database configuration
	dbConfig, err := loadDatabaseConfig()
	if err != nil {
		return nil, fmt.Errorf(
			"load database configuration error: %w", err,
		)
	}

	// Create a new Config instance with the loaded values
	cfg := &Config{
		AppName:    getEnv("APP_NAME", "inventory-api"),
		AppVersion: getEnv("APP_VERSION", "0.1.0"),
		AppEnv:     getEnv("APP_ENV", "development"),
		AppPort:    port,
		LogLevel:   getEnv("LOG_LEVEL", "info"),
		Database:   dbConfig,
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func loadDatabaseConfig() (DatabaseConfig, error) {
	port, err := getEnvInt("DB_PORT", 5432)
	if err != nil {
		return DatabaseConfig{}, err
	}

	maxConns, err := getEnvInt("DB_MAX_CONNS", 10)
	if err != nil {
		return DatabaseConfig{}, err
	}

	minConns, err := getEnvInt("DB_MIN_CONNS", 2)
	if err != nil {
		return DatabaseConfig{}, err
	}

	cfg := DatabaseConfig{
		Host:     getEnv("DB_HOST", "localhost"),
		Port:     port,
		Name:     getEnv("DB_NAME", "inventory"),
		User:     getEnv("DB_USER", "postgres"),
		Password: getEnv("DB_PASSWORD", ""),
		SSLMode:  getEnv("DB_SSL_MODE", "disable"),
		MaxConns: maxConns,
		MinConns: minConns,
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

	if err := c.Database.validate(); err != nil {
		return err
	}

	return nil
}

func (c *DatabaseConfig) validate() error {
	if strings.TrimSpace(c.Host) == "" {
		return fmt.Errorf("DB_HOST must not be empty")
	}

	if c.Port < 1 || c.Port > 65535 {
		return fmt.Errorf("DB_PORT is out of range")
	}

	if strings.TrimSpace(c.Name) == "" {
		return fmt.Errorf("DB_NAME must not be empty")
	}

	if strings.TrimSpace(c.User) == "" {
		return fmt.Errorf("DB_USER must not be empty")
	}

	switch c.SSLMode {
	case "disable", "require", "verify-ca", "verify-full":
		// Valid environments
	default:
		return fmt.Errorf("invalid APP_ENV: %s", c.SSLMode)
	}

	if c.MaxConns < 1 || c.MaxConns > math.MaxInt32 {
		return fmt.Errorf("DB_MAX_CONNS must be between 1 and %d", math.MaxInt32)
	}

	if c.MinConns < 0 {
		return fmt.Errorf("DB_MAX_CONNS must not be negative")
	}

	if c.MinConns > c.MaxConns {
		return fmt.Errorf(
			"DB_MIN_CONNS must not exceed DB_MAX_CONNS",
		)
	}

	return nil
}

package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/nont65/go-chi-inventory-api/db/sqlc"
	"github.com/nont65/go-chi-inventory-api/internal/platform/config"
	"github.com/nont65/go-chi-inventory-api/internal/platform/database"
	"github.com/nont65/go-chi-inventory-api/internal/platform/httpserver"

	categoryApp "github.com/nont65/go-chi-inventory-api/internal/category/application"
	categoryHTTP "github.com/nont65/go-chi-inventory-api/internal/category/delivery/http"
	categoryInfra "github.com/nont65/go-chi-inventory-api/internal/category/infrastructure"
)

func main() {
	if err := run(); err != nil {
		slog.Error(
			"application failed to start",
			"error", err,
		)

		os.Exit(1)
	}
}

func run() error {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load configuration: %w", err)
	}

	// Initialize logger
	logger, err := newLogger(cfg.LogLevel)
	if err != nil {
		return err
	}

	slog.SetDefault(logger)

	// Initialize database connection
	dbCtx, cancelDB := context.WithTimeout(context.Background(), 5*time.Second)

	pool, err := database.NewPool(dbCtx, cfg.Database)

	cancelDB()

	if err != nil {
		return fmt.Errorf("initialize database error: %w", err)
	}

	defer pool.Close()

	logger.Info(
		"database connected",
		"host", cfg.Database.Host,
		"port", cfg.Database.Port,
		"database", cfg.Database.Name,
	)

	// Initialize SQL queries
	queries := sqlc.New(pool)

	// Initialize category module
	categoryRepository := categoryInfra.NewPostgresRepository(queries)

	categoryUseCase := categoryApp.NewUseCase(categoryRepository)

	categoryHandler := categoryHTTP.NewHandler(categoryUseCase)

	// Initialize Http router
	router := httpserver.NewRouter(
		cfg.AppName,
		cfg.AppVersion,
		pool,
		func(r chi.Router) {
			categoryHTTP.RegisterRoutes(r, categoryHandler)
		},
	)

	// Initialize HTTP server with the loaded configuration and router
	server := httpserver.NewServer(cfg.AppPort, router)

	// Listen for shutdown signals
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	// Create a channel for server errors
	serverErr := make(chan error, 1)

	// Start HTTP Server in a goroutine
	go func() {
		logger.Info(
			"starting application",
			"name", cfg.AppName,
			"environment", cfg.AppEnv,
			"port", cfg.AppPort,
		)
		serverErr <- server.Start()
	}()

	// Wait for shutdown signal or server error
	select {
	case err := <-serverErr: // Check if the server returned an error
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("server error: %w", err)
		}
		return nil
	case <-ctx.Done(): // Shutdown signal received
		logger.Info("shutting signal received, shutting down gracefully")
	}

	// Create shutdown timeout
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Gratefully shutdown the server
	if err := server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("failed to shutdown server gracefully: %w", err)
	}

	// Check the final server result
	if err := <-serverErr; !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("server error after shutdown: %w", err)
	}

	logger.Info("application stopped")

	return nil
}

func newLogger(level string) (*slog.Logger, error) {
	var logLevel slog.Level

	if err := logLevel.UnmarshalText([]byte(level)); err != nil {
		return nil, fmt.Errorf("invalid log level: %w", err)
	}

	handler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: logLevel,
	})

	return slog.New(handler), nil
}

package httpserver

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type DatabasePinger interface {
	Ping(ctx context.Context) error
}

type healthResponse struct {
	Status string `json:"status"`
}

type versionResponse struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type readinessResponse struct {
	Status   string `json:"status"`
	Database string `json:"database"`
}

func NewRouter(
	appName string,
	appVersion string,
	db DatabasePinger,
	registerRoutes ...func(chi.Router),
) http.Handler {
	router := chi.NewRouter()

	router.Use(middleware.RequestID) // Add a unique request ID to each request
	router.Use(middleware.Logger)    // Log the start and end of each request with the elapsed processing time
	router.Use(middleware.Recoverer) // Recover from panics without crashing the server and print the stack trace

	router.Get("/health", healthHandler)
	router.Get("/version", versionHandler(appName, appVersion))
	router.Get("/ready", readinessHandler(db))

	router.Route("/api/v1", func(r chi.Router) {
		for _, register := range registerRoutes {
			register(r)
		}
	})

	return router
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	response := healthResponse{
		Status: "ok",
	}

	w.Header().Set("Content-Type", "application/json")

	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(response); err != nil {
		slog.Error(
			"failed to encode health response",
			"error", err,
		)
	}
}

func versionHandler(appName string, appVersion string) http.HandlerFunc {
	return func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		response := versionResponse{
			Name:    appName,
			Version: appVersion,
		}

		w.Header().Set("Content-Type", "application/json")

		w.WriteHeader(http.StatusOK)

		if err := json.NewEncoder(w).Encode(response); err != nil {
			slog.Error(
				"failed to encode version response",
				"error", err,
			)
		}
	}
}

func readinessHandler(db DatabasePinger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)

		defer cancel()

		response := readinessResponse{
			Status:   "ready",
			Database: "connected",
		}

		statusCode := http.StatusOK

		if err := db.Ping(ctx); err != nil {
			slog.Warn("database readiness check failed")

			response.Status = "not_ready"
			response.Database = "disconnected"

			statusCode = http.StatusServiceUnavailable
		}

		w.Header().Set("Content-Type", "application/json")

		w.WriteHeader(statusCode)

		if err := json.NewEncoder(w).Encode(response); err != nil {
			slog.Error(
				"failed to encode readiness response",
				"error", err,
			)
		}

	}
}

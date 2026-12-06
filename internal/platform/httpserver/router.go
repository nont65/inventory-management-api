package httpserver

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type healthResponse struct {
	Status string `json:"status"`
}

type versionResponse struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

func NewRouter(appName string, appVersion string) http.Handler {
	router := chi.NewRouter()

	router.Use(middleware.RequestID) // Add a unique request ID to each request
	router.Use(middleware.Logger)    // Log the start and end of each request with the elapsed processing time
	router.Use(middleware.Recoverer) // Recover from panics without crashing the server and print the stack trace

	router.Get("/health", healthHandler)
	router.Get("/version", versionHandler(appName, appVersion))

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

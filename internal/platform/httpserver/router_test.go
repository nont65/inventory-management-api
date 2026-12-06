package httpserver

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type fakeDatabasePinger struct {
	err error
}

func (f fakeDatabasePinger) Ping(ctx context.Context) error {
	return f.err
}

func TestReadinessEndpoint(t *testing.T) {
	tests := []struct {
		name         string
		pingErr      error
		wantCode     int
		wantStatus   string
		wantDatabase string
	}{
		{
			name:         "database is available",
			pingErr:      nil,
			wantCode:     http.StatusOK,
			wantStatus:   "ready",
			wantDatabase: "connected",
		},
		{
			name:         "database is unavailable",
			pingErr:      errors.New("database unavailable"),
			wantCode:     http.StatusServiceUnavailable,
			wantStatus:   "not_ready",
			wantDatabase: "disconnected",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			db := fakeDatabasePinger{
				err: tt.pingErr,
			}

			router := NewRouter(
				"inventory-api",
				"0.1.0",
				db,
			)

			req := httptest.NewRequest(
				http.MethodGet,
				"/ready",
				nil,
			)

			rec := httptest.NewRecorder()

			// Act
			router.ServeHTTP(rec, req)

			// Assert status code
			if rec.Code != tt.wantCode {
				t.Fatalf(
					"expected status code %d, got %d",
					tt.wantCode,
					rec.Code,
				)
			}

			// Assert content type
			contentType := rec.Header().Get("Content-Type")

			if contentType != "application/json" {
				t.Errorf("expected application/json, got %s", contentType)
			}

			// Decode response
			var response readinessResponse

			if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
				t.Fatalf("failed to decode response: %v", err)
			}

			// Assert response status
			if response.Status != tt.wantStatus {
				t.Errorf(
					"expected status %q, got %q",
					tt.wantStatus,
					response.Status,
				)
			}

			// Assert database status
			if response.Database != tt.wantDatabase {
				t.Errorf(
					"expected database %q, got %q",
					tt.wantDatabase,
					response.Database,
				)
			}
		})
	}
}

func TestHealthEndpoint(t *testing.T) {
	// Arrange
	db := fakeDatabasePinger{
		err: nil,
	}

	router := NewRouter(
		"inventory-api",
		"0.1.0",
		db,
	)

	req := httptest.NewRequest(
		http.MethodGet,
		"/health",
		nil,
	)

	rec := httptest.NewRecorder()

	// Act
	router.ServeHTTP(rec, req)

	// Assert status code
	if rec.Code != http.StatusOK {
		t.Fatalf(
			"excpected status code %d, got %d",
			http.StatusOK,
			rec.Code,
		)
	}

	// Assert content type
	contentType := rec.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("expected application/json, got %s", contentType)
	}

	// Decode response
	var response healthResponse
	if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode response %v", err)
	}

	// Assert response status
	if response.Status != "ok" {
		t.Errorf(
			"excpected status %q, got %q",
			"ok",
			response.Status,
		)
	}
}

func TestVersionEndpoint(t *testing.T) {
	// Arrage
	appName := "test-inventory-api"
	appVersion := "2.5.0"

	db := fakeDatabasePinger{
		err: nil,
	}

	router := NewRouter(
		appName,
		appVersion,
		db,
	)

	req := httptest.NewRequest(
		http.MethodGet,
		"/version",
		nil,
	)

	rec := httptest.NewRecorder()

	// Act
	router.ServeHTTP(rec, req)

	// Assert status code
	if rec.Code != http.StatusOK {
		t.Fatalf(
			"expected status code %d, got %d",
			http.StatusOK,
			rec.Code,
		)
	}

	// Assert content type
	contentType := rec.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("expected application/json, got %s", contentType)
	}

	// Decode response
	var response versionResponse
	if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode response %v", err)
	}

	// Assert application name
	if response.Name != appName {
		t.Errorf(
			"expected name %q, got %q",
			appName,
			response.Name,
		)
	}

	// Assert application version
	if response.Version != appVersion {
		t.Errorf(
			"expected version %q, got %q",
			appVersion,
			response.Version,
		)
	}
}

func TestHealthEndpointWhenDatabaseUnavailable(t *testing.T) {
	// Arrange
	db := fakeDatabasePinger{
		err: errors.New("database unavailable"),
	}

	router := NewRouter(
		"inventory-api",
		"0.1.0",
		db,
	)

	req := httptest.NewRequest(
		http.MethodGet,
		"/health",
		nil,
	)

	rec := httptest.NewRecorder()

	// Act
	router.ServeHTTP(rec, req)

	// Assert status code
	if rec.Code != http.StatusOK {
		t.Fatalf(
			"expected status code %d, got %d",
			http.StatusOK,
			rec.Code,
		)
	}

	// Assert content type
	contentType := rec.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("expected application/json, got %s", contentType)
	}

	// Decode response
	var response healthResponse
	if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode response %v", err)
	}

	if response.Status != "ok" {
		t.Errorf(
			"expected status %q, got %q",
			"ok",
			response.Status,
		)
	}

}

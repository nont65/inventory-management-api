package http

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/nont65/go-chi-inventory-api/internal/category/application"
	"github.com/nont65/go-chi-inventory-api/internal/category/domain"
	"github.com/nont65/go-chi-inventory-api/internal/platform/httpresponse"
)

type Handler struct {
	useCase *application.UseCase
}

func NewHandler(
	useCase *application.UseCase,
) *Handler {
	return &Handler{
		useCase: useCase,
	}
}

func (h *Handler) CreateCategory(
	w http.ResponseWriter,
	r *http.Request,
) {
	var request CreateCategoryRequest

	r.Body = http.MaxBytesReader(
		w,
		r.Body,
		1<<20,
	)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil {
		writeDecodeError(w, err)
		return
	}

	input := application.CreateCategoryInput{
		Name:        request.Name,
		Description: request.Description,
	}

	category, err := h.useCase.CreateCategory(r.Context(), input)
	if err != nil {
		//
		return
	}

	response := CreateCategoryResponse{
		Data: toCategoryResponse(category),
	}

	httpresponse.JSON(
		w,
		http.StatusCreated,
		response,
	)
}

func writeDecodeError(
	w http.ResponseWriter,
	err error,
) {
	var maxBytesErr *http.MaxBytesError

	if errors.As(err, &maxBytesErr) {
		httpresponse.Error(
			w,
			http.StatusRequestEntityTooLarge,
			"REQUEST_TOO_LARGE",
			"Request body exceeds the size limit",
		)
		return
	}

	httpresponse.Error(
		w,
		http.StatusBadRequest,
		"INVALID_REQUEST",
		"Invalid request body",
	)
}

func (h *Handler) handleError(
	w http.ResponseWriter,
	err error,
) {
	switch {
	case errors.Is(err, domain.ErrInvalidName):
		httpresponse.Error(
			w,
			http.StatusBadRequest,
			"INVALID_NAME",
			"Category name must contain 1 to 100 characters",
		)

	case errors.Is(err, domain.ErrCategoryAlreadyExists):
		httpresponse.Error(
			w,
			http.StatusConflict,
			"CATEGORY_ALREADY_EXISTS",
			"Category name already exists",
		)

	default:
		slog.Error(
			"category operation failed",
			"error",
			err,
		)

		httpresponse.Error(
			w,
			http.StatusInternalServerError,
			"INTERNAL_SERVER_ERROR",
			"An unexpected error occurred",
		)
	}

}

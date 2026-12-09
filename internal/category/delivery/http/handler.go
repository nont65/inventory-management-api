package http

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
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
		h.handleError(w, err)
		return
	}

	response := CategoryDetailResponse{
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
	case errors.Is(err, domain.ErrInvalidID):
		httpresponse.Error(
			w,
			http.StatusBadRequest,
			"INVALID_ID",
			"Category ID must be a valid UUID",
		)

	case errors.Is(err, domain.ErrInvalidName):
		httpresponse.Error(
			w,
			http.StatusBadRequest,
			"INVALID_NAME",
			"Category name must contain 1 to 100 characters",
		)

	case errors.Is(err, domain.ErrCategoryNotFound):
		httpresponse.Error(
			w,
			http.StatusNotFound,
			"CATEGORY_NOT_FOUND",
			"Category not found",
		)

	case errors.Is(err, domain.ErrCategoryAlreadyExists):
		httpresponse.Error(
			w,
			http.StatusConflict,
			"CATEGORY_ALREADY_EXISTS",
			"Category name already exists",
		)

	case errors.Is(err, domain.ErrInvalidPagination):
		httpresponse.Error(
			w,
			http.StatusBadRequest,
			"INVALID_PAGINATION",
			"Invalid page or limit",
		)

	case errors.Is(err, ErrInvalidActiveFilter):
		httpresponse.Error(
			w,
			http.StatusBadRequest,
			"INVALID_ACTIVE_FILTER",
			"is_active must be true or false",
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

func (h *Handler) GetCategoryByID(
	w http.ResponseWriter,
	r *http.Request,
) {
	id := chi.URLParam(r, "id")

	category, err := h.useCase.GetCategoryByID(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	response := CategoryDetailResponse{
		Data: toCategoryResponse(category),
	}

	httpresponse.JSON(
		w,
		http.StatusOK,
		response,
	)
}

func (h *Handler) ListCategories(
	w http.ResponseWriter,
	r *http.Request,
) {
	request, err := parseListCategoriesRequest(r)

	if err != nil {
		h.handleError(w, err)
		return
	}

	input := application.ListCategoriesInput{
		Search:   request.Search,
		IsActive: request.IsActive,
		Page:     request.Page,
		Limit:    request.Limit,
	}

	output, err := h.useCase.ListCategories(
		r.Context(),
		input,
	)

	if err != nil {
		h.handleError(w, err)
		return
	}

	response := toListCategoriesResponse(output)

	httpresponse.JSON(
		w,
		http.StatusOK,
		response,
	)
}

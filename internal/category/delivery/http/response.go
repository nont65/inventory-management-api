package http

import (
	"time"

	"github.com/nont65/go-chi-inventory-api/internal/category/application"
	"github.com/nont65/go-chi-inventory-api/internal/category/domain"
)

type CategoryResponse struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CategoryDetailResponse struct {
	Data CategoryResponse `json:"data"`
}

type PaginationResponse struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int64 `json:"total_pages"`
}

type ListCategoriesResponse struct {
	Data []CategoryResponse `json:"data"`
	Meta PaginationResponse `json:"meta"`
}

func toCategoryResponse(
	category *domain.Category,
) CategoryResponse {
	return CategoryResponse{
		ID:          category.ID,
		Name:        category.Name,
		Description: category.Description,
		IsActive:    category.IsActive,
		CreatedAt:   category.CreatedAt,
		UpdatedAt:   category.UpdatedAt,
	}
}

func toListCategoriesResponse(
	output *application.ListCategoriesOutput,
) ListCategoriesResponse {
	data := make(
		[]CategoryResponse,
		0,
		len(output.Categories),
	)

	for _, category := range output.Categories {
		data = append(data, toCategoryResponse(category))
	}

	return ListCategoriesResponse{
		Data: data,
		Meta: PaginationResponse{
			Page:       output.Meta.Page,
			Limit:      output.Meta.Limit,
			Total:      output.Meta.Total,
			TotalPages: output.Meta.TotalPages,
		},
	}
}

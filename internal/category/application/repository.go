package application

import (
	"context"

	"github.com/nont65/go-chi-inventory-api/internal/category/domain"
)

type Repository interface {
	Create(
		ctx context.Context,
		category *domain.Category,
	) (*domain.Category, error)

	FindByID(
		ctx context.Context,
		id string,
	) (*domain.Category, error)

	List(
		ctx context.Context,
		filter ListCategoriesFilter,
	) ([]*domain.Category, int64, error)
}

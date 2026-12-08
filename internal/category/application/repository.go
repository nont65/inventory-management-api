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
}

package application

import (
	"context"
	"fmt"

	"github.com/nont65/go-chi-inventory-api/internal/category/domain"
)

type UseCase struct {
	repository Repository
}

func NewUseCase(repository Repository) *UseCase {
	return &UseCase{
		repository: repository,
	}
}

func (u *UseCase) CreateCategory(
	ctx context.Context,
	input CreateCategoryInput,
) (*domain.Category, error) {
	category, err := domain.NewCategory(
		input.Name,
		input.Description,
	)

	if err != nil {
		return nil, err
	}

	createCategory, err := u.repository.Create(
		ctx,
		category,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to create category: %w", err)
	}

	return createCategory, nil
}

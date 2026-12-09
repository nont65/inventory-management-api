package application

import (
	"context"
	"fmt"

	"github.com/google/uuid"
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

func (u *UseCase) GetCategoryByID(
	ctx context.Context,
	id string,
) (*domain.Category, error) {
	parsedID, err := uuid.Parse(id)
	if err != nil {
		return nil, domain.ErrInvalidID
	}

	category, err := u.repository.FindByID(ctx, parsedID.String())
	if err != nil {
		return nil, fmt.Errorf("get category by ID error: %w", err)
	}

	return category, nil
}

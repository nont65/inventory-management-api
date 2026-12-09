package application

import (
	"context"
	"fmt"
	"math"
	"strings"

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

func (u *UseCase) ListCategories(
	ctx context.Context,
	input ListCategoriesInput,
) (*ListCategoriesOutput, error) {
	// Validate pagination
	if input.Page < 1 {
		return nil, domain.ErrInvalidPagination
	}

	if input.Limit < 1 || input.Limit > 100 {
		return nil, domain.ErrInvalidPagination
	}

	// Prevent offset overflow
	if input.Page-1 > math.MaxInt32/input.Limit {
		return nil, domain.ErrInvalidPagination
	}

	// Calculate offset
	offset := (input.Page - 1) * input.Limit

	// Normalize search
	search := strings.TrimSpace(input.Search)

	var searchFilter *string

	if search != "" {
		searchFilter = &search
	}

	// Build repository filter
	filter := ListCategoriesFilter{
		Search:   searchFilter,
		IsActive: input.IsActive,
		Limit:    int32(input.Limit),
		Offset:   int32(offset),
	}

	// Execute
	categories, total, err := u.repository.List(
		ctx,
		filter,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"list categories error: %w",
			err,
		)
	}

	// Calculcate total pages
	totalPages := total / int64(input.Limit)

	if total%int64(input.Limit) != 0 {
		totalPages++
	}

	return &ListCategoriesOutput{
		Categories: categories,
		Meta: PaginationMeta{
			Page:       input.Page,
			Limit:      input.Limit,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

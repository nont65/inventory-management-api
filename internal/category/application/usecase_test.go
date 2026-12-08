package application

import (
	"context"
	"errors"
	"testing"

	"github.com/nont65/go-chi-inventory-api/internal/category/domain"
)

type fakeRepository struct {
	createFunc func(
		context.Context,
		*domain.Category,
	) (*domain.Category, error)
}

func (f *fakeRepository) Create(
	ctx context.Context,
	category *domain.Category,
) (*domain.Category, error) {
	return f.createFunc(ctx, category)
}

func TestCreateCategory(t *testing.T) {
	repository := &fakeRepository{
		createFunc: func(
			ctx context.Context,
			category *domain.Category,
		) (*domain.Category, error) {
			category.ID = "test-category-id"

			return category, nil
		},
	}

	useCase := NewUseCase(repository)

	result, err := useCase.CreateCategory(
		context.Background(),
		CreateCategoryInput{
			Name: "Electronics",
		},
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.ID != "test-category-id" {
		t.Errorf("expected ID to be 'test-category-id', got '%s'", result.ID)
	}

	if result.Name != "Electronics" {
		t.Errorf("expected Name to be 'Electronics', got '%s'", result.Name)
	}

	if !result.IsActive {
		t.Error("expected active category")
	}
}

func TestCreateCategoryInvalidNam(t *testing.T) {
	repository := &fakeRepository{
		createFunc: func(
			ctx context.Context,
			category *domain.Category,
		) (*domain.Category, error) {
			t.Fatal("repository should not be callted")

			return nil, nil
		},
	}

	useCase := NewUseCase(repository)

	_, err := useCase.CreateCategory(
		context.Background(),
		CreateCategoryInput{
			Name: "",
		},
	)

	if !errors.Is(err, domain.ErrInvalidName) {
		t.Errorf("expected ErrInvalidName, got '%v'", err)
	}
}

func TestCreateCategoryDuplicateName(t *testing.T) {
	repository := &fakeRepository{
		createFunc: func(
			ctx context.Context,
			category *domain.Category,
		) (*domain.Category, error) {
			return nil, domain.ErrCategoryAlreadyExists
		},
	}

	useCase := NewUseCase(repository)

	_, err := useCase.CreateCategory(
		context.Background(),
		CreateCategoryInput{
			Name: "Electronics",
		},
	)

	if !errors.Is(err, domain.ErrCategoryAlreadyExists) {
		t.Errorf("expected duplicate category error, got '%v'", err)
	}
}

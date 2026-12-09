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

	findByIDFunc func(
		context.Context,
		string,
	) (*domain.Category, error)

	listFunc func(
		context.Context,
		ListCategoriesFilter,
	) ([]*domain.Category, int64, error)
}

func (f *fakeRepository) Create(
	ctx context.Context,
	category *domain.Category,
) (*domain.Category, error) {
	return f.createFunc(ctx, category)
}

func (f *fakeRepository) FindByID(
	ctx context.Context,
	id string,
) (*domain.Category, error) {
	return f.findByIDFunc(ctx, id)
}

func (f *fakeRepository) List(
	ctx context.Context,
	filter ListCategoriesFilter,
) ([]*domain.Category, int64, error)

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

func TestCategoryByID(t *testing.T) {
	// Arrange
	categoryID := "550e8400-e29b-41d4-a716-446655440000"

	respository := &fakeRepository{
		findByIDFunc: func(
			ctx context.Context,
			id string,
		) (*domain.Category, error) {
			if id != categoryID {
				t.Fatalf(
					"expected ID %q, got %q",
					categoryID,
					id,
				)
			}

			return &domain.Category{
				ID:       categoryID,
				Name:     "Electronics",
				IsActive: true,
			}, nil
		},
	}

	useCase := NewUseCase(respository)

	// Act
	result, err := useCase.GetCategoryByID(
		context.Background(),
		categoryID,
	)

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result == nil {
		t.Fatalf("expected category, got nil")
	}

	if result.ID != categoryID {
		t.Errorf(
			"expected ID %q, got %q",
			categoryID,
			result.ID,
		)
	}

	if result.Name != "Electronics" {
		t.Errorf(
			"expected Electronics, got %q",
			result.Name,
		)
	}

	if !result.IsActive {
		t.Error("expected active category")
	}
}

func TestGetCategoryByIDInvalidID(t *testing.T) {
	respository := &fakeRepository{
		findByIDFunc: func(
			ctx context.Context,
			id string,
		) (*domain.Category, error) {
			t.Fatal("repository should not be called")

			return nil, nil
		},
	}

	useCase := NewUseCase(respository)

	_, err := useCase.GetCategoryByID(
		context.Background(),
		"invalid-uuid",
	)

	if !errors.Is(err, domain.ErrInvalidID) {
		t.Errorf(
			"expected ErrInvalidID, got %v",
			err,
		)
	}
}

func TestGetCategoryByIDNotFound(t *testing.T) {
	respository := &fakeRepository{
		findByIDFunc: func(
			ctx context.Context,
			id string,
		) (*domain.Category, error) {
			return nil, domain.ErrCategoryNotFound
		},
	}

	useCase := NewUseCase(respository)

	result, err := useCase.GetCategoryByID(
		context.Background(),
		"550e8400-e29b-41d4-a716-446655440000",
	)

	if !errors.Is(err, domain.ErrCategoryNotFound) {
		t.Errorf(
			"exepected ErrCategoryNotFound, got %v",
			err,
		)
	}

	if result != nil {
		t.Error("expected nil category")
	}
}

func TestGetCategoryByIDEmptyID(t *testing.T) {
	// Arrange
	repostory := &fakeRepository{
		findByIDFunc: func(
			ctx context.Context,
			id string,
		) (*domain.Category, error) {
			t.Fatal("repository should not be called")
			return nil, nil
		},
	}

	useCase := NewUseCase(repostory)

	// Act
	result, err := useCase.GetCategoryByID(
		context.Background(),
		"",
	)

	// Assert
	if !errors.Is(err, domain.ErrInvalidID) {
		t.Errorf(
			"expected ErrInvalid, got %v",
			err,
		)
	}

	if result != nil {
		t.Error("expected nil category")
	}
}

func TestGetCategoryByIDInactiveCategory(t *testing.T) {
	// Arrange
	categoryID := "55008400-e29b-41d4-a716-446655440000"

	repostory := &fakeRepository{
		findByIDFunc: func(
			ctx context.Context,
			id string,
		) (*domain.Category, error) {
			return &domain.Category{
				ID:       categoryID,
				Name:     "Electronics",
				IsActive: false,
			}, nil
		},
	}

	useCase := NewUseCase(repostory)

	// Act
	result, err := useCase.GetCategoryByID(
		context.Background(),
		categoryID,
	)

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result == nil {
		t.Fatal("expected category, got nil")
	}

	if result.ID != categoryID {
		t.Errorf(
			"expected ID %q, got %q",
			categoryID,
			result.ID,
		)
	}

	if result.IsActive {
		t.Error("exppected category to be inactive")
	}
}

func TestGetCategoryByIDRepositoryError(t *testing.T) {
	// Arrange
	categoryID := "55008400-e29b-41d4-a716-446655440000"

	expectedErr := errors.New("database connection failed")

	repostory := &fakeRepository{
		findByIDFunc: func(
			ctx context.Context,
			id string,
		) (*domain.Category, error) {
			return nil, expectedErr
		},
	}

	useCase := NewUseCase(repostory)

	// Act
	result, err := useCase.GetCategoryByID(
		context.Background(),
		categoryID,
	)

	// Assert
	if !errors.Is(err, expectedErr) {
		t.Errorf(
			"expected error %v, got %v",
			expectedErr,
			err,
		)
	}

	if result != nil {
		t.Error("expected nil category")
	}
}

// TODO: Test List Categories success

// TODO: Test Invalid Pagination

// TODO: Test Search & Active Filter

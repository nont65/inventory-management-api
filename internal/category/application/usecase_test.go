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
) ([]*domain.Category, int64, error) {
	return f.listFunc(ctx, filter)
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

func TestListCategories(t *testing.T) {
	// Arrange
	repository := &fakeRepository{
		listFunc: func(ctx context.Context, filter ListCategoriesFilter) ([]*domain.Category, int64, error) {

			if filter.Limit != 20 {
				t.Errorf("expected limit 20, got %d", filter.Limit)
			}

			if filter.Offset != 20 {
				t.Errorf("expected offset 20, got %d", filter.Offset)
			}

			return []*domain.Category{
				{
					ID:       "test-category-id",
					Name:     "Electronics",
					IsActive: true,
				},
			}, 57, nil
		},
	}

	useCase := NewUseCase(repository)

	// Act
	result, err := useCase.ListCategories(
		context.Background(),
		ListCategoriesInput{
			Page:  2,
			Limit: 20,
		},
	)

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.Meta.Page != 2 {
		t.Errorf(
			"expected page 2, got %d",
			result.Meta.Page,
		)
	}

	if result.Meta.Limit != 20 {
		t.Errorf(
			"expected limit 20, got %d",
			result.Meta.Limit,
		)
	}

	if result.Meta.Total != 57 {
		t.Errorf(
			"expected total 57, got %d",
			result.Meta.Total,
		)
	}

	if result.Meta.TotalPages != 3 {
		t.Errorf(
			"expected 3 pages, got %d",
			result.Meta.TotalPages,
		)
	}
}

func TestListCategoriesInvalidPagination(t *testing.T) {
	tests := []struct {
		name  string
		page  int
		limit int
	}{
		{
			name:  "zero page",
			page:  0,
			limit: 20,
		},
		{
			name:  "negative page",
			page:  -1,
			limit: 20,
		},
		{
			name:  "zero limit",
			page:  1,
			limit: 0,
		},
		{
			name:  "negative limit",
			page:  1,
			limit: -1,
		},
		{
			name:  "limit exceeds maximum",
			page:  1,
			limit: 101,
		},
		{
			name:  "offset overflow",
			page:  100000000,
			limit: 100,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			respository := &fakeRepository{
				listFunc: func(
					ctx context.Context,
					filter ListCategoriesFilter,
				) ([]*domain.Category, int64, error) {
					t.Fatal("repository should not be called")
					return nil, 0, nil
				},
			}

			useCase := NewUseCase(respository)

			// Act
			result, err := useCase.ListCategories(
				context.Background(),
				ListCategoriesInput{
					Page:  tt.page,
					Limit: tt.limit,
				},
			)

			// Assert
			if !errors.Is(
				err,
				domain.ErrInvalidPagination,
			) {
				t.Errorf(
					"expected invalid pagination, got %v",
					err,
				)
			}

			if result != nil {
				t.Error("expected nil result")
			}
		})
	}
}

func TestListCategoriesWithFilters(t *testing.T) {
	// Arrange
	active := false

	repository := &fakeRepository{
		listFunc: func(ctx context.Context, filter ListCategoriesFilter) ([]*domain.Category, int64, error) {

			if filter.Search == nil {
				t.Fatal("expected search filter")
			}

			if *filter.Search != "Electronics" {
				t.Fatalf("unexpected search: %q", *filter.Search)
			}

			if filter.IsActive == nil {
				t.Fatal("expected active filter")
			}

			if *filter.IsActive != false {
				t.Error("expected inactive filter")
			}

			return []*domain.Category{}, 0, nil
		},
	}

	useCase := NewUseCase(repository)

	// Act
	result, err := useCase.ListCategories(
		context.Background(),
		ListCategoriesInput{
			Search:   " Electronics ",
			IsActive: &active,
			Page:     1,
			Limit:    20,
		},
	)

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result == nil {
		t.Fatalf("expected result")
	}

	if len(result.Categories) != 0 {
		t.Error("expected empty categories")
	}

	if result.Meta.TotalPages != 0 {
		t.Error("expected zero total pages")
	}
}

package infrastructure

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/nont65/go-chi-inventory-api/db/sqlc"
	"github.com/nont65/go-chi-inventory-api/internal/category/application"
	"github.com/nont65/go-chi-inventory-api/internal/category/domain"
)

type PostgresRepository struct {
	queries *sqlc.Queries
}

var _ application.Repository = (*PostgresRepository)(nil)

func NewPostgresRepository(
	queries *sqlc.Queries,
) *PostgresRepository {
	return &PostgresRepository{
		queries: queries,
	}
}

func (r *PostgresRepository) Create(
	ctx context.Context,
	category *domain.Category,
) (*domain.Category, error) {
	params := sqlc.CreateCategoryParams{
		Name:        category.Name,
		Description: toPgText(category.Description),
	}

	result, err := r.queries.CreateCategory(
		ctx,
		params,
	)

	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) {
			if pgErr.Code == "23505" { // unique_violation
				return nil, domain.ErrCategoryAlreadyExists
			}
		}

		return nil, fmt.Errorf("failed to create category: %w", err)
	}

	return toDomain(result), nil
}

func toPgText(value *string) pgtype.Text {
	if value == nil {
		return pgtype.Text{
			Valid: false,
		}
	}

	return pgtype.Text{
		String: *value,
		Valid:  true,
	}
}

func toPgBool(value *bool) pgtype.Bool {
	if value == nil {
		return pgtype.Bool{
			Valid: false,
		}
	}

	return pgtype.Bool{
		Bool:  *value,
		Valid: true,
	}
}

func toDomain(model sqlc.Category) *domain.Category {
	var description *string

	if model.Description.Valid {
		value := model.Description.String
		description = &value
	}

	return &domain.Category{
		ID:          model.ID.String(),
		Name:        model.Name,
		Description: description,
		IsActive:    model.IsActive,
		CreatedAt:   model.CreatedAt.Time,
		UpdatedAt:   model.UpdatedAt.Time,
	}
}

func (r *PostgresRepository) FindByID(
	ctx context.Context,
	id string,
) (*domain.Category, error) {
	var uuid pgtype.UUID

	if err := uuid.Scan(id); err != nil {
		return nil, domain.ErrInvalidID
	}

	result, err := r.queries.GetCategoryByID(
		ctx,
		uuid,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrCategoryNotFound
		}

		return nil, fmt.Errorf("find category by ID: %w", err)
	}

	return toDomain(result), nil
}

func (r *PostgresRepository) List(
	ctx context.Context,
	filter application.ListCategoriesFilter,
) ([]*domain.Category, int64, error) {
	search := toPgText(filter.Search)
	isActive := toPgBool(filter.IsActive)

	// Fetch paginated records
	models, err := r.queries.ListCategories(
		ctx,
		sqlc.ListCategoriesParams{
			Search:     search,
			IsActive:   isActive,
			PageLimit:  filter.Limit,
			PageOffset: filter.Offset,
		},
	)

	if err != nil {
		return nil, 0, fmt.Errorf("query categories error: %w", err)
	}

	// Count matching records
	total, err := r.queries.CountCategories(
		ctx,
		sqlc.CountCategoriesParams{
			Search:   search,
			IsActive: isActive,
		},
	)
	if err != nil {
		return nil, 0, fmt.Errorf("count categories error: %w", err)
	}

	// Map database models to domain entities
	categories := make(
		[]*domain.Category,
		0,
		len(models),
	)

	for _, model := range models {
		categories = append(categories, toDomain(model))
	}

	return categories, total, nil
}

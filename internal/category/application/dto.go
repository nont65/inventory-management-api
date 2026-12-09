package application

import "github.com/nont65/go-chi-inventory-api/internal/category/domain"

type CreateCategoryInput struct {
	Name        string
	Description *string
}

type ListCategoriesInput struct {
	Search   string
	IsActive *bool
	Page     int
	Limit    int
}

type ListCategoriesFilter struct {
	Search   *string
	IsActive *bool
	Limit    int32
	Offset   int32
}

type PaginationMeta struct {
	Page       int
	Limit      int
	Total      int64
	TotalPages int64
}

type ListCategoriesOutput struct {
	Categories []*domain.Category
	Meta       PaginationMeta
}

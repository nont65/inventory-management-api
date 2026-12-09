package http

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/nont65/go-chi-inventory-api/internal/category/domain"
)

var ErrInvalidActiveFilter = errors.New(
	"is_active must be true or false",
)

type CreateCategoryRequest struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
}

type ListCategoriesRequest struct {
	Search   string
	IsActive *bool
	Page     int
	Limit    int
}

func parseListCategoriesRequest(
	r *http.Request,
) (ListCategoriesRequest, error) {
	query := r.URL.Query()

	request := ListCategoriesRequest{
		Search: query.Get("search"),
		Page:   1,
		Limit:  20,
	}

	if query.Has("page") {
		page, err := strconv.Atoi(query.Get("page"))

		if err != nil {
			return request, domain.ErrInvalidPagination
		}

		request.Page = page
	}

	if query.Has("is_active") {
		limit, err := strconv.Atoi(query.Get("limit"))

		if err != nil {
			return request, domain.ErrInvalidPagination
		}

		request.Limit = limit
	}

	if query.Has("is_active") {
		switch query.Get("is_active") {
		case "true", "false":
			isActive, _ := strconv.ParseBool(
				query.Get("is_active"),
			)

			request.IsActive = &isActive
		default:
			return request, ErrInvalidActiveFilter
		}
	}

	return request, nil
}

package domain

import "errors"

var (
	ErrInvalidID             = errors.New("category ID is invalid")
	ErrInvalidName           = errors.New("category name is invalid")
	ErrCategoryNotFound      = errors.New("category not found")
	ErrCategoryAlreadyExists = errors.New("category already exists")
	ErrInvalidPagination     = errors.New("invalid pagination parameters")
)

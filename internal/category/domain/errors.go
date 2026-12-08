package domain

import "errors"

var (
	ErrInvalidName           = errors.New("category name is invalid")
	ErrCategoryNotFound      = errors.New("category not found")
	ErrCategoryAlreadyExists = errors.New("category already exists")
)

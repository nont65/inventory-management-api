package domain

import (
	"strings"
	"time"
	"unicode/utf8"
)

const MaxNameLength = 100

type Category struct {
	ID          string
	Name        string
	Description *string
	IsActive    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func NewCategory(
	name string,
	description *string,
) (*Category, error) {
	name = strings.TrimSpace(name)

	if name == "" {
		return nil, ErrInvalidName
	}

	if utf8.RuneCountInString(name) > MaxNameLength {
		return nil, ErrInvalidName
	}

	category := &Category{
		Name:        name,
		Description: description,
		IsActive:    true,
	}

	return category, nil
}

package domain

import (
	"errors"
	"strings"
	"testing"
)

func TestNewCategory(t *testing.T) {
	description := "Electronics devices"

	category, err := NewCategory("Electronics", &description)

	if err != nil {
		t.Fatalf("unexpected error, got %v", err)
	}

	if category.Name != "Electronics" {
		t.Errorf("expected Electronics, got %q", category.Name)
	}

	if !category.IsActive {
		t.Errorf("expected category to be active")
	}

	if category.Description == nil {
		t.Error("expected description")
	}

	if *category.Description != description {
		t.Errorf(
			"expected %q, got %q",
			description,
			*category.Description,
		)
	}
}

func TestNewCategoryInvalidName(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "empty name",
			input: "",
		},
		{
			name:  "whitespace name",
			input: "  ",
		},
		{
			name:  "name exceed maximum length",
			input: strings.Repeat("a", 101),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewCategory(tt.input, nil)
			if !errors.Is(err, ErrInvalidName) {
				t.Errorf(
					"expected ErrInvalidName, got %v",
					err,
				)
			}
		})
	}
}

func TestNewCategoryTrimName(t *testing.T) {
	category, err := NewCategory("  Electronics  ", nil)

	if err != nil {
		t.Fatalf("unexpected error, got %v", err)
	}

	if category.Name != "Electronics" {
		t.Errorf("expected trimmed name, got %q", category.Name)
	}
}

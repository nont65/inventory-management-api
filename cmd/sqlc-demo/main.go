package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/nont65/go-chi-inventory-api/db/sqlc"
	"github.com/nont65/go-chi-inventory-api/internal/platform/config"
	"github.com/nont65/go-chi-inventory-api/internal/platform/database"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	// Load application configuration
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load configuration error: %w", err)
	}

	// Initialize database connection
	dbCtx, cancelDB := context.WithTimeout(context.Background(), 5*time.Second)
	pool, err := database.NewPool(dbCtx, cfg.Database)
	cancelDB()
	if err != nil {
		return fmt.Errorf("initialize database error: %w", err)
	}
	defer pool.Close()

	// Initialize queries
	queries := sqlc.New(pool)

	// Create query context
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Start a temporary transaction
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("start transaction error: %w", err)
	}
	defer tx.Rollback(context.Background())

	txQueries := queries.WithTx(tx)

	// Create a temporary category
	category, err := txQueries.CreateCategory(ctx, sqlc.CreateCategoryParams{
		Name: "Demo Category",
		Description: pgtype.Text{
			String: "Created using sqlc",
			Valid:  true,
		},
	})
	if err != nil {
		return fmt.Errorf("create temporary category error: %w", err)
	}
	fmt.Printf("Temporary category created: %s\n", category.Name)

	// Retrieve the category by ID
	result, err := txQueries.GetCategoryByID(ctx, category.ID)
	if err != nil {
		return fmt.Errorf("get category by ID error: %w", err)
	}
	fmt.Printf("Category name: %s\n", result.Name)
	fmt.Printf("Is active: %t\n", result.IsActive)

	if result.Description.Valid {
		fmt.Printf("Description: %s\n", result.Description.String)
	}

	// List categories
	categories, err := txQueries.ListCategories(
		ctx,
		sqlc.ListCategoriesParams{
			Search: pgtype.Text{
				Valid: false,
			},
			IsActive: pgtype.Bool{
				Bool:  true,
				Valid: true,
			},
			PageLimit:  10,
			PageOffset: 0,
		},
	)
	if err != nil {
		return fmt.Errorf("list categories error: %w", err)
	}

	for _, item := range categories {
		fmt.Printf("- %s\n", item.Name)
	}

	// Your code to run the application goes here
	return nil
}

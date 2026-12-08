
MIGRATION_DIR := db/migrations

.PHONY: run build test fmt vet \
        db-up db-down db-logs \
        migrate-up migrate-down \
        migrate-status migrate-version \
        migrate-create \
        sqlc-generate sqlc-compile

# Application commands

run:
	go run ./cmd/api

build:
	go build -o bin/inventory-api ./cmd/api

test:
	go test -v ./...

fmt:
	go fmt ./...

vet:
	go vet ./...

# Docker commands

db-up:
	docker compose up -d

db-down:
	docker compose down

db-logs:
	docker compose logs -f postgres

# Database migration commands

migrate-up:
	goose -dir $(MIGRATION_DIR) up

migrate-down:
	goose -dir $(MIGRATION_DIR) down

migrate-status:
	goose -dir $(MIGRATION_DIR) status

migrate-version:
	goose -dir $(MIGRATION_DIR) version

migrate-create:
	goose -dir $(MIGRATION_DIR) -s create $(name) sql

# SQL code generation commands

sqlc-generate:
	sqlc generate

sqlc-compile:
	sqlc compile
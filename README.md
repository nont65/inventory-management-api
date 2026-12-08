
# Go Chi Inventory Management API

A RESTful Inventory Management API built with Go, Chi,
and PostgreSQL, following Clean Architecture principles.

This project is a backend engineering portfolio designed
to demonstrate practical software architecture, database
design, dependency injection, automated testing, and
reliable inventory management.

> Project Status: In Development
>
> Application and database foundations are implemented.
> Business modules are under development.

## Project Objectives

- Build a maintainable REST API using Go and Chi.
- Apply Clean Architecture and separation of concerns.
- Implement dependency injection using Go interfaces.
- Design a relational database with appropriate constraints.
- Manage database schema changes through versioned migrations.
- Implement transactional inventory operations.
- Prevent negative stock and concurrent inventory inconsistencies.
- Demonstrate unit testing and integration testing practices.
- Establish a consistent local development workflow.

## Technology Stack

| Technology | Purpose | Status |
|---|---|---|
| Go | Backend programming language | Implemented |
| Chi | HTTP routing and middleware | Implemented |
| PostgreSQL 17 | Relational database | Implemented |
| pgx / pgxpool | PostgreSQL driver and connection pooling | Implemented |
| Goose | Database migrations | Implemented |
| godotenv | Local environment configuration | Implemented |
| log/slog | Structured application logging | Implemented |
| Docker Compose | Local database environment | Implemented |
| Make | Development command automation | Implemented |
| Go testing / httptest | Unit and HTTP handler testing | Implemented |
| sqlc | Type-safe SQL code generation | Implemented |
| GitHub Actions | Continuous integration | Planned |
| OpenAPI | API documentation | Planned |

## Features

### Implemented

- Environment-based application configuration
- Configuration validation
- Structured application logging
- HTTP routing with Chi
- Request ID middleware
- HTTP request logging middleware
- Panic recovery middleware
- HTTP server timeouts
- Graceful application shutdown
- PostgreSQL connection pooling
- Database connection validation at startup
- Liveness endpoint
- Readiness endpoint
- Application version endpoint
- Database schema migrations
- Database constraints and indexes
- HTTP handler unit tests
- Docker-based local database environment
- Makefile development commands
- SQL-first database access with sqlc
- Type-safe generated PostgresSQL queries
- Category queries with filtering and pagination

### Planned

#### Category Management

- Create categories
- Retrieve category details
- List categories with pagination
- Update categories
- Deactivate categories
- Prevent duplicate category names

#### Product Management

- Create products
- Retrieve product details
- List products with filtering and pagination
- Update product information
- Deactivate products
- Enforce unique SKU values

#### Inventory Management

- Stock-in operations
- Stock-out operations
- Current stock balance
- Low-stock product monitoring
- Prevention of negative inventory
- Transactional stock updates
- Concurrent stock operation protection

#### Stock Movement History

- Record inventory movements
- Track stock quantities before and after each movement
- Retrieve movement details
- Filter movement history
- Maintain an append-only inventory history

## Architecture

The project is designed as a modular monolith following
Clean Architecture principles.

The intended architecture separates business logic from
HTTP delivery, database infrastructure, and external
dependencies.

### Architectural Layers

| Layer | Responsibility |
|---|---|
| Domain | Business entities, rules, and domain errors |
| Application | Use cases and repository interfaces |
| Infrastructure | Database access and repository implementations |
| Delivery | HTTP handlers, routing, and request validation |
| Platform | Configuration, database connections, and HTTP server |
| Composition Root | Dependency initialization and wiring |

### Planned Request Flow

```mermaid
flowchart TD
    A[HTTP Client] --> B[Chi Router]
    B --> C[HTTP Handler]
    C --> D[Application Use Case]
    D --> E[Repository Interface]
    F[PostgreSQL Repository] -. implements .-> E
    F --> G[sqlc Generated Queries]
    G --> H[(PostgreSQL)]
    D --> I[Domain Entities]
```

### Dependency Rules

- Domain logic must remain independent of infrastructure.
- Application use cases depend on abstractions.
- Repository interfaces are defined by their consumers.
- Infrastructure implements application interfaces.
- HTTP handlers delegate business operations to use cases.
- Dependencies are initialized in the composition root.
- Generated database models are kept separate from domain models.

## Project Structure

Current project structure:

```text
go-chi-inventory-api/
├── cmd/
│   └── api/
│       └── main.go
├── internal/
│   └── platform/
│       ├── config/
│       │   └── config.go
│       ├── database/
│       │   └── postgres.go
│       └── httpserver/
│           ├── router.go
│           ├── router_test.go
│           └── server.go
├── db/
│   └── migrations/
│       ├── 00001_create_categories.sql
│       ├── 00002_create_products.sql
│       └── 00003_create_stock_movements.sql
├── .env.example
├── .gitignore
├── compose.yaml
├── Makefile
├── go.mod
├── go.sum
└── README.md
```

Planned business module structure:

```text
internal/
├── category/
│   ├── domain/
│   ├── application/
│   ├── infrastructure/
│   └── delivery/
│       └── http/
├── product/
│   ├── domain/
│   ├── application/
│   ├── infrastructure/
│   └── delivery/
│       └── http/
├── inventory/
│   ├── domain/
│   ├── application/
│   ├── infrastructure/
│   └── delivery/
│       └── http/
└── platform/
```

## Database Design

The database consists of three primary tables:

- `categories`
- `products`
- `stock_movements`

### Entity Relationship Diagram

```mermaid
erDiagram
    CATEGORIES ||--o{ PRODUCTS : contains
    PRODUCTS ||--o{ STOCK_MOVEMENTS : records

    CATEGORIES {
        uuid id PK
        varchar name UK
        text description
        boolean is_active
        timestamptz created_at
        timestamptz updated_at
    }

    PRODUCTS {
        uuid id PK
        uuid category_id FK
        varchar sku UK
        varchar name
        text description
        varchar unit
        integer stock_quantity
        integer minimum_stock
        boolean is_active
        timestamptz created_at
        timestamptz updated_at
    }

    STOCK_MOVEMENTS {
        uuid id PK
        uuid product_id FK
        varchar movement_type
        integer quantity
        integer stock_before
        integer stock_after
        varchar reference_no
        text remark
        timestamptz created_at
    }
```

### Database Integrity

The database schema enforces the following constraints:

- Unique category names
- Unique product SKU values
- Valid foreign key relationships
- Non-empty required text fields
- Non-negative stock quantities
- Non-negative minimum stock quantities
- Positive stock movement quantities
- Valid stock movement types
- Consistent stock movement balances

Database indexes support category-based product queries
and stock movement history queries.

## Getting Started

### Prerequisites

Install the following tools:

- Go (see `go.mod` for the required version)
- Docker
- Docker Compose
- GNU Make
- Goose CLI
- Git

On macOS, Goose can be installed using Homebrew:

```bash
brew install goose
```

Verify the installed tools:

```bash
go version
docker --version
docker compose version
make --version
goose -version
```

### 1. Clone the Repository

```bash
git clone https://github.com/nont65/go-chi-inventory-api.git
cd go-chi-inventory-api
```

### 2. Configure Environment Variables

Create a local environment configuration file:

```bash
cp .env.example .env
```

Example configuration:

```dotenv
APP_NAME=inventory-api
APP_VERSION=0.1.0
APP_ENV=development
APP_PORT=4500

LOG_LEVEL=debug

DB_HOST=localhost
DB_PORT=5432
DB_NAME=inventory
DB_USER=postgres
DB_PASSWORD=postgres
DB_SSL_MODE=disable
DB_MAX_CONNS=10
DB_MIN_CONNS=2
```

The example database credentials are intended for local
development only.

Do not commit the `.env` file or production credentials
to version control.

### 3. Install Go Dependencies

```bash
go mod download
```

### 4. Start PostgreSQL

```bash
make db-up
```

Verify that the database container is running:

```bash
docker compose ps
```

### 5. Configure Goose

Set the following environment variables in your terminal:

```bash
export GOOSE_DRIVER=postgres

export GOOSE_DBSTRING='postgres://postgres:postgres@localhost:5432/inventory?sslmode=disable'
```

Update the connection string if your local database
configuration differs from the example.

These variables must be available in the terminal session
used to execute migration commands.

### 6. Apply Database Migrations

```bash
make migrate-up
```

Verify the migration status:

```bash
make migrate-status
```

Check the current database schema version:

```bash
make migrate-version
```

### 7. Run the Application

```bash
make run
```

The API will be available at:

```text
http://localhost:4500
```

## API Endpoints

### Implemented Endpoints

| Method | Endpoint | Description |
|---|---|---|
| GET | `/health` | Application liveness check |
| GET | `/ready` | Application and database readiness check |
| GET | `/version` | Application name and version |

### Health Check

```bash
curl -i http://localhost:4500/health
```

Response: `200 OK`

```json
{
  "status": "ok"
}
```

The health endpoint verifies that the HTTP application
is running independently of the database status.

### Readiness Check

```bash
curl -i http://localhost:4500/ready
```

Response when the database is available: `200 OK`

```json
{
  "status": "ready",
  "database": "connected"
}
```

Response when the database is unavailable:
`503 Service Unavailable`

```json
{
  "status": "not_ready",
  "database": "disconnected"
}
```

### Application Version

```bash
curl -i http://localhost:4500/version
```

Response: `200 OK`

```json
{
  "name": "inventory-api",
  "version": "0.1.0"
}
```

The application name and version are injected through
the application configuration.

## Planned Business API

The following endpoints are part of the planned API
contract and are not implemented yet.

### Categories

| Method | Endpoint | Description |
|---|---|---|
| POST | `/api/v1/categories` | Create a category |
| GET | `/api/v1/categories` | List categories |
| GET | `/api/v1/categories/{id}` | Get category details |
| PATCH | `/api/v1/categories/{id}` | Update a category |
| DELETE | `/api/v1/categories/{id}` | Deactivate a category |

### Products

| Method | Endpoint | Description |
|---|---|---|
| POST | `/api/v1/products` | Create a product |
| GET | `/api/v1/products` | List products |
| GET | `/api/v1/products/{id}` | Get product details |
| PATCH | `/api/v1/products/{id}` | Update a product |
| DELETE | `/api/v1/products/{id}` | Deactivate a product |

### Inventory

| Method | Endpoint | Description |
|---|---|---|
| POST | `/api/v1/inventory/stock-in` | Receive stock |
| POST | `/api/v1/inventory/stock-out` | Issue stock |
| GET | `/api/v1/inventory/products/{id}/balance` | Get stock balance |
| GET | `/api/v1/inventory/low-stock` | List low-stock products |
| GET | `/api/v1/inventory/movements` | List stock movements |
| GET | `/api/v1/inventory/movements/{id}` | Get movement details |

## Development Commands

The project provides a Makefile to simplify common
development operations.

### Application

| Command | Description |
|---|---|
| `make run` | Run the application |
| `make build` | Build the application binary |
| `make test` | Run all tests |
| `make fmt` | Format Go source code |
| `make vet` | Run Go static analysis |

### Database

| Command | Description |
|---|---|
| `make db-up` | Start the PostgreSQL container |
| `make db-down` | Stop and remove database containers |
| `make db-logs` | Follow PostgreSQL logs |
| `make sqlc-generate` | Generate Go code from SQL queries |
| `make sqlc-compile` | Validate SQL queries |

### Database Migrations

| Command | Description |
|---|---|
| `make migrate-up` | Apply pending migrations |
| `make migrate-down` | Roll back the latest migration |
| `make migrate-status` | Show migration status |
| `make migrate-version` | Show the current schema version |
| `make migrate-create name=<name>` | Create a migration file |

Example:

```bash
make migrate-create name=add_product_barcode
```

> Warning: Rolling back migrations may permanently
> remove database tables and their data.

## Testing

The project uses the Go standard testing library and
`net/http/httptest` for HTTP handler testing.

### Run All Tests

```bash
make test
```

Alternatively:

```bash
go test -v ./...
```

### Run HTTP Handler Tests

```bash
go test -v ./internal/platform/httpserver
```

### Run Tests with Race Detection

```bash
go test -race ./...
```

### Generate a Coverage Report

```bash
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

### Current Test Coverage Areas

- Application liveness endpoint
- Application version endpoint
- Database readiness when available
- Database readiness when unavailable
- Application liveness when the database is unavailable

HTTP handler tests use fake database dependencies,
allowing tests to run without a PostgreSQL instance
or a running HTTP server.

### Planned Testing Strategy

- Domain unit tests
- Application use case unit tests
- Repository integration tests
- Database transaction tests
- Concurrent stock operation tests
- API integration tests

## Engineering Decisions

### Clean Architecture

Business modules are designed to separate business
rules from infrastructure and delivery concerns.

### Modular Monolith

The application uses a single deployable service with
clearly separated business modules.

Microservices are intentionally excluded to avoid
unnecessary operational complexity.

### Explicit Dependency Injection

Dependencies are initialized and connected manually
in `cmd/api/main.go`.

Small, consumer-defined interfaces are preferred over
large interfaces or dependency injection frameworks.

### SQL-First Database Access

Database schemas and queries are managed explicitly
using SQL.

Goose manages database migrations, while sqlc is
planned for type-safe Go code generation.

### Database Migration Strategy

Database migrations are executed independently of
application startup.

Previously shared or deployed migrations should remain
unchanged. Schema changes should be introduced through
new migration files.

### Inventory Consistency

The planned inventory implementation will use database
transactions and row-level locking to ensure consistent
stock updates and movement history.

Database constraints provide an additional layer of
protection against invalid inventory data.

### Operational Readiness

The application separates liveness and readiness checks
to support containerized deployment environments.

Graceful shutdown and HTTP server timeouts are included
in the application foundation.

## Development Roadmap

### Phase 1 - Application Foundation

- [x] Initialize Go project
- [x] Environment configuration
- [x] Structured logging
- [x] Chi HTTP router
- [x] HTTP middleware
- [x] HTTP server timeouts
- [x] Graceful shutdown
- [x] Health endpoint
- [x] Version endpoint

### Phase 2 - Database Foundation

- [x] PostgreSQL Docker Compose configuration
- [x] Database configuration validation
- [x] PostgreSQL connection pooling
- [x] Database startup validation
- [x] Readiness endpoint
- [x] HTTP handler unit tests

### Phase 3 - Database Schema and Migrations

- [x] Goose migration setup
- [x] Categories table
- [x] Products table
- [x] Stock movements table
- [x] Database constraints
- [x] Database indexes
- [x] Makefile development commands

### Phase 4 - SQL Code Generation

- [x] Configure sqlc
- [x] Write SQL queries
- [x] Generate type-safe Go code
- [x] Integrate generated queries with pgxpool

### Phase 5 - Category Management

- [ ] Domain entities
- [ ] Repository interfaces
- [ ] Application use cases
- [ ] PostgreSQL repository
- [ ] HTTP handlers
- [ ] Unit and integration tests

### Phase 6 - Product Management

- [ ] Product domain
- [ ] Product repository
- [ ] Product use cases
- [ ] Product HTTP endpoints
- [ ] Filtering and pagination
- [ ] Unit and integration tests

### Phase 7 - Inventory Management

- [ ] Stock-in operations
- [ ] Stock-out operations
- [ ] Transaction management
- [ ] Row-level locking
- [ ] Stock balance validation
- [ ] Low-stock monitoring
- [ ] Stock movement history
- [ ] Concurrency tests

### Phase 8 - Production Preparation

- [ ] Standardized API error responses
- [ ] OpenAPI documentation
- [ ] Application Dockerfile
- [ ] GitHub Actions CI pipeline
- [ ] Integration test automation
- [ ] Deployment documentation
- [ ] Release v1.0.0

## Project Scope

The initial release focuses on inventory management
for a single warehouse.

The following features are outside the initial scope:

- Authentication and authorization
- Multi-tenant architecture
- Multiple warehouses
- Supplier management
- Purchase order management
- Sales order management
- Frontend application
- Distributed services
- Message queues

This project is intended as an engineering portfolio
and learning reference. It is not currently intended
for public production deployment.

## Author

**Nattanont Thammarangsie**

Senior Software Engineer

- GitHub: https://github.com/nont65

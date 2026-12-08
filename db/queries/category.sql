-- name: CreateCategory :one
INSERT INTO categories (
    name,
    description
)
VALUES (
    $1,
    $2
)
RETURNING *;

-- name: GetCategoryByID :one
SELECT *
FROM categories
WHERE id = $1;

-- name: GetCategoryByName :one
SELECT *
FROM categories
WHERE name = $1;

-- name: ListCategories :many
SELECT *
FROM categories
WHERE 
    (
        sqlc.narg('search')::text IS NULL
        OR name ILIKE '%' || sqlc.narg('search')::text || '%'
    )
    AND (
        sqlc.narg('is_active')::boolean IS NULL
        OR is_active = sqlc.narg('is_active')::boolean
    )
ORDER BY created_at DESC, id DESC
LIMIT sqlc.arg('page_limit')::integer
OFFSET sqlc.arg('page_offset')::integer;

-- name: CountCategories :one
SELECT COUNT(*)
FROM categories
WHERE 
    (
        sqlc.narg('search')::text IS NULL
        OR name ILIKE '%' || sqlc.narg('search')::text || '%'
    )
    AND (
        sqlc.narg('is_active')::boolean IS NULL
        OR is_active = sqlc.narg('is_active')::boolean
    );

-- name: UpdateCategory :one
UPDATE categories
SET
    name = $2,
    description = $3,
    updated_at = NOW() 
WHERE id = $1
RETURNING *;

-- name: DeactivateCategory :execrows
UPDATE categories
SET
    is_active = FALSE,
    updated_at = NOW()
WHERE id = $1;
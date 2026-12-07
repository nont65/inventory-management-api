-- +goose Up

CREATE TABLE products (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    category_id UUID NOT NULL,
    sku VARCHAR(50) NOT NULL,
    name VARCHAR(200) NOT NULL,
    description TEXT,
    unit VARCHAR(30) NOT NULL,
    stock_quantity INTEGER NOT NULL DEFAULT 0,
    minimum_stock INTEGER NOT NULL DEFAULT 0,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_products_category
        FOREIGN KEY (category_id)
        REFERENCES categories (id)
        ON DELETE RESTRICT,

    CONSTRAINT uq_products_sku
        UNIQUE (sku),

    CONSTRAINT chk_products_sku_not_empty
        CHECK (BTRIM(sku) <> ''),

    CONSTRAINT chk_products_name_not_empty
        CHECK (BTRIM(name) <> ''),

    CONSTRAINT chk_products_unit_not_empty
        CHECK (BTRIM(unit) <> ''),

    CONSTRAINT chk_products_stock_quantity
        CHECK (stock_quantity >= 0),

    CONSTRAINT chk_products_minimum_stock
        CHECK (minimum_stock >= 0)
);

CREATE INDEX idx_products_category_id
    ON products (category_id);

-- +goose Down

DROP TABLE products;
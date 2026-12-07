-- +goose Up

CREATE TABLE stock_movements (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    product_id UUID NOT NULL,
    movement_type VARCHAR(10) NOT NULL,
    quantity INTEGER NOT NULL,
    stock_before INTEGER NOT NULL,
    stock_after INTEGER NOT NULL,
    reference_no VARCHAR(100),
    remark TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    CONSTRAINT fk_stock_movements_product
        FOREIGN KEY (product_id)
        REFERENCES products (id)
        ON DELETE RESTRICT,

    CONSTRAINT chk_stock_movements_type
        CHECK (movement_type IN ('IN', 'OUT')),

    CONSTRAINT chk_stock_movements_quantity
        CHECK (quantity > 0),

    CONSTRAINT chk_stock_movements_stock_before
        CHECK (stock_before >= 0),

    CONSTRAINT chk_stock_movements_stock_after
        CHECK (stock_after >= 0),

    CONSTRAINT chk_stock_movements_balance
        CHECK (
            (
                movement_type = 'IN'
                AND stock_after = stock_before + quantity
            )
            OR
            (
                movement_type = 'OUT'
                AND stock_after = stock_before - quantity
            )
        )
);

CREATE INDEX idx_stock_movements_product_created_at
    ON stock_movements (product_id, created_at DESC);

CREATE INDEX idx_stock_movements_created_at
    ON stock_movements (created_at DESC);

-- +goose Down

DROP TABLE stock_movements;
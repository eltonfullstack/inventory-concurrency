
CREATE TABLE products (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    name VARCHAR(150) NOT NULL,

    available_quantity INTEGER NOT NULL DEFAULT 0,

    reserved_quantity INTEGER NOT NULL DEFAULT 0,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_products_name
        CHECK (length(trim(name)) > 0),

    CONSTRAINT chk_products_available_quantity
        CHECK (available_quantity >= 0),

    CONSTRAINT chk_products_reserved_quantity
        CHECK (reserved_quantity >= 0)
);

CREATE INDEX idx_products_name ON products (name);

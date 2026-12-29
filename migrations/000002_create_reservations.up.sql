
CREATE TABLE reservations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    product_id UUID NOT NULL,

    quantity INTEGER NOT NULL,

    status VARCHAR(20) NOT NULL DEFAULT 'PENDING',

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_reservations_product
        FOREIGN KEY (product_id)
        REFERENCES products (id),

    CONSTRAINT chk_reservations_quantity
        CHECK (quantity > 0),

    CONSTRAINT chk_reservations_status
        CHECK (
            status IN (
                'PENDING',
                'CONFIRMED',
                'CANCELED',
                'EXPIRED'
            )
        )
);

CREATE INDEX idx_reservations_product_id
    ON reservations (product_id);

CREATE INDEX idx_reservations_status
    ON reservations (status);

CREATE INDEX idx_reservations_created_at
    ON reservations (created_at);

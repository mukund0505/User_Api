CREATE TABLE IF NOT EXISTS products (
    id          UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    name        VARCHAR(100)  NOT NULL,
    description TEXT          NOT NULL,
    brand       VARCHAR(100)  NOT NULL,
    category    VARCHAR(100)  NOT NULL,
    price       NUMERIC(10,2) NOT NULL CHECK (price > 0),
    stock       BIGINT        NOT NULL CHECK (stock >= 0),
    is_active   BOOLEAN       NOT NULL DEFAULT true,
    created_at  TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_products_brand
    ON products (brand);

CREATE INDEX IF NOT EXISTS idx_products_category
    ON products (category);

CREATE INDEX IF NOT EXISTS idx_products_created_at
    ON products (created_at);

CREATE INDEX IF NOT EXISTS idx_products_is_active
    ON products (is_active);
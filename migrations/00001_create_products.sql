-- +goose Up
CREATE TABLE products (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    seller_id    UUID NOT NULL,
    title        TEXT NOT NULL,
    description  TEXT NOT NULL,
    product_type TEXT NOT NULL CHECK (product_type IN ('physical', 'digital')),
    price_paise  BIGINT NOT NULL CHECK (price_paise >= 0),
    condition    TEXT CHECK (condition IN ('new', 'like_new', 'used', 'refurbished')),
    location     TEXT,
    status       TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('draft', 'active', 'sold', 'archived')),
    image_urls   TEXT[] NOT NULL DEFAULT '{}',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_products_status_created_at ON products (status, created_at DESC);
CREATE INDEX idx_products_seller_id ON products (seller_id);
CREATE INDEX idx_products_product_type ON products (product_type);

-- +goose Down
DROP TABLE IF EXISTS products;

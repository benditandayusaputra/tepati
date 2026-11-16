-- +goose Up
CREATE TABLE products (
    id uuid PRIMARY KEY,
    consignor_org_id uuid NOT NULL REFERENCES organizations (id),
    sku text NOT NULL,
    name text NOT NULL,
    category_code text NOT NULL REFERENCES categories (code),
    unit text NOT NULL,
    description text NOT NULL DEFAULT '',
    composition text NOT NULL DEFAULT '',
    net_content text NOT NULL DEFAULT '',
    photo_file_id uuid REFERENCES files (id),
    suggested_retail_price bigint,
    suggested_deposit_price bigint,
    shelf_life_days integer,
    is_perishable boolean NOT NULL DEFAULT false,
    is_seeking_stores boolean NOT NULL DEFAULT false,
    is_archived boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    CONSTRAINT products_name_length CHECK (char_length(name) BETWEEN 2 AND 80),
    CONSTRAINT products_sku_format CHECK (sku ~ '^[A-Z0-9][A-Z0-9-]{2,19}$'),
    CONSTRAINT products_unit_length CHECK (char_length(unit) BETWEEN 1 AND 20),
    CONSTRAINT products_text_length CHECK (
        char_length(description) <= 500 AND char_length(composition) <= 500 AND char_length(net_content) <= 40
    ),
    CONSTRAINT products_price_range CHECK (
        (suggested_retail_price IS NULL OR suggested_retail_price BETWEEN 0 AND 100000000)
        AND (suggested_deposit_price IS NULL OR suggested_deposit_price BETWEEN 0 AND 100000000)
    ),
    CONSTRAINT products_shelf_life_range CHECK (shelf_life_days IS NULL OR shelf_life_days BETWEEN 1 AND 3650)
);
CREATE UNIQUE INDEX products_consignor_sku_key ON products (consignor_org_id, sku);
CREATE INDEX products_consignor_idx ON products (consignor_org_id, created_at DESC);
CREATE INDEX products_name_trgm_idx ON products USING gin (name gin_trgm_ops);

-- +goose Down
DROP TABLE products;

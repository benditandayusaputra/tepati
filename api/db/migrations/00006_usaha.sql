-- +goose Up
CREATE TABLE organizations (
    id uuid PRIMARY KEY,
    type text NOT NULL,
    name text NOT NULL,
    slug text NOT NULL,
    description text NOT NULL DEFAULT '',
    whatsapp text NOT NULL,
    address text NOT NULL,
    province_code text NOT NULL REFERENCES provinces (code),
    city_code text NOT NULL REFERENCES cities (code),
    district text NOT NULL,
    timezone text NOT NULL,
    location geography(Point, 4326),
    location_public geography(Point, 4326),
    logo_file_id uuid REFERENCES files (id),
    is_listed boolean NOT NULL DEFAULT false,
    status text NOT NULL DEFAULT 'ACTIVE',
    is_demo boolean NOT NULL DEFAULT false,
    last_active_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    CONSTRAINT organizations_type_known CHECK (type IN ('CONSIGNOR', 'STORE', 'JASTIPER')),
    CONSTRAINT organizations_status_known CHECK (status IN ('ACTIVE', 'SUSPENDED')),
    CONSTRAINT organizations_slug_format CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    CONSTRAINT organizations_timezone_known CHECK (timezone IN ('Asia/Jakarta', 'Asia/Makassar', 'Asia/Jayapura')),
    CONSTRAINT organizations_name_length CHECK (char_length(name) BETWEEN 2 AND 80),
    CONSTRAINT organizations_description_length CHECK (char_length(description) <= 500)
);
CREATE UNIQUE INDEX organizations_slug_key ON organizations (slug);
CREATE INDEX organizations_location_public_idx ON organizations USING gist (location_public);
CREATE INDEX organizations_name_trgm_idx ON organizations USING gin (name gin_trgm_ops);

CREATE TABLE memberships (
    organization_id uuid NOT NULL REFERENCES organizations (id),
    user_id uuid NOT NULL REFERENCES users (id),
    role text NOT NULL,
    is_active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL,
    PRIMARY KEY (organization_id, user_id),
    CONSTRAINT memberships_role_known CHECK (role IN ('OWNER', 'STAFF'))
);
CREATE UNIQUE INDEX memberships_one_owned_org_key ON memberships (user_id) WHERE role = 'OWNER';

CREATE TABLE categories (
    code text PRIMARY KEY,
    name text NOT NULL,
    is_food boolean NOT NULL,
    position integer NOT NULL
);

INSERT INTO categories (code, name, is_food, position) VALUES
    ('ROTI_KUE_BASAH', 'Roti dan kue basah', true, 1),
    ('KUE_KERING_CAMILAN', 'Kue kering dan camilan', true, 2),
    ('KERIPIK_KERUPUK', 'Keripik dan kerupuk', true, 3),
    ('SAMBAL_BUMBU', 'Sambal dan bumbu', true, 4),
    ('MINUMAN', 'Minuman', true, 5),
    ('MAKANAN_BEKU', 'Makanan beku', true, 6),
    ('LAUK_SIAP_SAJI', 'Lauk siap saji', true, 7),
    ('BUAH_HASIL_KEBUN', 'Buah dan hasil kebun', true, 8),
    ('OLEH_OLEH', 'Oleh-oleh khas daerah', true, 9),
    ('KERAJINAN_SUVENIR', 'Kerajinan dan suvenir', false, 10),
    ('FESYEN_AKSESORI', 'Fesyen dan aksesori', false, 11),
    ('PERAWATAN_DIRI', 'Perawatan diri', false, 12),
    ('LAINNYA', 'Lainnya', false, 13);

CREATE TABLE store_profiles (
    organization_id uuid PRIMARY KEY REFERENCES organizations (id),
    store_kind text,
    accepted_models text[] NOT NULL DEFAULT '{}',
    commission_min_bps integer,
    commission_max_bps integer,
    consignor_requirements text NOT NULL DEFAULT '',
    updated_at timestamptz NOT NULL,
    CONSTRAINT store_profiles_kind_known CHECK (store_kind IN ('WARUNG', 'MINIMARKET', 'OLEH_OLEH', 'KANTIN', 'KAFE', 'TOKO_KUE', 'KOPERASI', 'KIOS_PASAR', 'LAINNYA')),
    CONSTRAINT store_profiles_models_known CHECK (accepted_models <@ ARRAY['FIXED_DEPOSIT', 'COMMISSION']),
    CONSTRAINT store_profiles_commission_range CHECK (
        (commission_min_bps IS NULL AND commission_max_bps IS NULL)
        OR (commission_min_bps BETWEEN 0 AND 5000 AND commission_max_bps BETWEEN commission_min_bps AND 5000)
    ),
    CONSTRAINT store_profiles_requirements_length CHECK (char_length(consignor_requirements) <= 500)
);

CREATE TABLE store_accepted_categories (
    organization_id uuid NOT NULL REFERENCES organizations (id),
    category_code text NOT NULL REFERENCES categories (code),
    PRIMARY KEY (organization_id, category_code)
);

CREATE TABLE consignor_profiles (
    organization_id uuid PRIMARY KEY REFERENCES organizations (id),
    delivery_radius_km integer,
    delivery_weekdays integer[] NOT NULL DEFAULT '{}',
    target_store_kinds text[] NOT NULL DEFAULT '{}',
    nib text NOT NULL DEFAULT '',
    distribution_permit text NOT NULL DEFAULT '',
    halal_certificate text NOT NULL DEFAULT '',
    can_send_samples boolean NOT NULL DEFAULT false,
    updated_at timestamptz NOT NULL,
    CONSTRAINT consignor_profiles_radius_range CHECK (delivery_radius_km BETWEEN 1 AND 100),
    CONSTRAINT consignor_profiles_weekdays_range CHECK (delivery_weekdays <@ ARRAY[0, 1, 2, 3, 4, 5, 6])
);

CREATE TABLE jastiper_profiles (
    organization_id uuid PRIMARY KEY REFERENCES organizations (id),
    home_city_code text REFERENCES cities (code),
    frequent_city_codes text[] NOT NULL DEFAULT '{}',
    categories text[] NOT NULL DEFAULT '{}',
    bio text NOT NULL DEFAULT '',
    tier integer NOT NULL DEFAULT 1,
    tier_since timestamptz NOT NULL,
    frozen_at timestamptz,
    frozen_reason text,
    updated_at timestamptz NOT NULL,
    CONSTRAINT jastiper_profiles_bio_length CHECK (char_length(bio) <= 500),
    CONSTRAINT jastiper_profiles_tier_range CHECK (tier BETWEEN 1 AND 3)
);

CREATE TABLE org_photos (
    organization_id uuid NOT NULL REFERENCES organizations (id),
    file_id uuid NOT NULL REFERENCES files (id),
    position integer NOT NULL,
    created_at timestamptz NOT NULL,
    PRIMARY KEY (organization_id, file_id),
    CONSTRAINT org_photos_position_range CHECK (position BETWEEN 1 AND 5)
);

CREATE TABLE payment_methods (
    id uuid PRIMARY KEY,
    organization_id uuid NOT NULL REFERENCES organizations (id),
    method text NOT NULL,
    bank_name text NOT NULL DEFAULT '',
    account_number_enc bytea,
    account_holder text NOT NULL DEFAULT '',
    qris_file_id uuid REFERENCES files (id),
    note text NOT NULL DEFAULT '',
    changed_at timestamptz NOT NULL,
    cooling_until timestamptz,
    is_active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL,
    CONSTRAINT payment_methods_method_known CHECK (method IN ('CASH', 'BANK_TRANSFER', 'QRIS')),
    CONSTRAINT payment_methods_bank_complete CHECK (
        method <> 'BANK_TRANSFER' OR (bank_name <> '' AND account_number_enc IS NOT NULL AND account_holder <> '')
    ),
    CONSTRAINT payment_methods_qris_complete CHECK (method <> 'QRIS' OR (qris_file_id IS NOT NULL AND account_holder <> '')),
    CONSTRAINT payment_methods_note_length CHECK (char_length(note) <= 200)
);
CREATE INDEX payment_methods_org_idx ON payment_methods (organization_id) WHERE is_active;

-- +goose Down
DROP TABLE payment_methods;
DROP TABLE org_photos;
DROP TABLE jastiper_profiles;
DROP TABLE consignor_profiles;
DROP TABLE store_accepted_categories;
DROP TABLE store_profiles;
DROP TABLE categories;
DROP TABLE memberships;
DROP TABLE organizations;

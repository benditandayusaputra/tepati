-- +goose Up
CREATE TABLE jastip_sessions (
    id uuid PRIMARY KEY,
    jastiper_org_id uuid NOT NULL REFERENCES organizations (id),
    code text NOT NULL,
    title text NOT NULL,
    description text NOT NULL DEFAULT '',
    timezone text NOT NULL,
    order_deadline timestamptz NOT NULL,
    shop_start timestamptz NOT NULL,
    shop_end timestamptz NOT NULL,
    arrive_from date NOT NULL,
    arrive_to date NOT NULL,
    handover text NOT NULL,
    shipping_model text NOT NULL,
    shipping_flat bigint NOT NULL DEFAULT 0,
    shipping_estimate bigint NOT NULL DEFAULT 0,
    shipping_cap bigint NOT NULL DEFAULT 0,
    fee_model text NOT NULL,
    fee_bps integer NOT NULL DEFAULT 0,
    fee_per_unit bigint NOT NULL DEFAULT 0,
    fee_minimum bigint NOT NULL DEFAULT 0,
    schemes text[] NOT NULL,
    deposit_bps integer NOT NULL DEFAULT 0,
    upfront_hours integer NOT NULL DEFAULT 12,
    approval_minutes integer NOT NULL DEFAULT 60,
    compensation_bps integer NOT NULL DEFAULT 1000,
    order_quota integer NOT NULL,
    unit_quota integer NOT NULL,
    status text NOT NULL,
    terms_document_id uuid REFERENCES documents (id),
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    CONSTRAINT jastip_sessions_status_known CHECK (status IN ('DRAFT', 'OPEN', 'CLOSED', 'SHOPPING', 'DELIVERING', 'COMPLETED', 'CANCELLED')),
    CONSTRAINT jastip_sessions_handover_known CHECK (handover IN ('MEETUP', 'LOCAL_COURIER', 'EXPEDITION')),
    CONSTRAINT jastip_sessions_fee_known CHECK (fee_model IN ('PERCENT', 'PER_UNIT', 'FIXED_PRICE')),
    CONSTRAINT jastip_sessions_shipping_known CHECK (shipping_model IN ('FLAT', 'ACTUAL_CAPPED', 'FREE', 'NONE')),
    CONSTRAINT jastip_sessions_quota_range CHECK (order_quota BETWEEN 1 AND 200 AND unit_quota BETWEEN 1 AND 2000),
    CONSTRAINT jastip_sessions_amounts CHECK (
        shipping_flat >= 0 AND shipping_estimate >= 0 AND shipping_cap >= 0 AND fee_per_unit >= 0 AND fee_minimum BETWEEN 0 AND 100000
    )
);
CREATE UNIQUE INDEX jastip_sessions_code_key ON jastip_sessions (code);
CREATE INDEX jastip_sessions_jastiper_idx ON jastip_sessions (jastiper_org_id, created_at DESC);

CREATE TABLE jastip_catalog_items (
    id uuid PRIMARY KEY,
    session_id uuid NOT NULL REFERENCES jastip_sessions (id),
    name text NOT NULL,
    place text NOT NULL DEFAULT '',
    estimate bigint NOT NULL,
    per_buyer_limit integer NOT NULL DEFAULT 100,
    created_at timestamptz NOT NULL,
    CONSTRAINT jastip_catalog_items_name_length CHECK (char_length(name) BETWEEN 2 AND 80),
    CONSTRAINT jastip_catalog_items_estimate_range CHECK (estimate BETWEEN 1 AND 100000000)
);
CREATE INDEX jastip_catalog_items_session_idx ON jastip_catalog_items (session_id, created_at);

CREATE TABLE jastip_orders (
    id uuid PRIMARY KEY,
    session_id uuid NOT NULL REFERENCES jastip_sessions (id),
    buyer_user_id uuid NOT NULL REFERENCES users (id),
    number text NOT NULL,
    status text NOT NULL,
    scheme text NOT NULL,
    address text NOT NULL DEFAULT '',
    estimate_total bigint NOT NULL,
    max_total bigint NOT NULL,
    upfront bigint NOT NULL,
    upfront_due_at timestamptz,
    agreed_at timestamptz NOT NULL,
    bill_number text,
    bill_goods bigint,
    bill_fee bigint,
    bill_shipping bigint,
    bill_total bigint,
    bill_issued_at timestamptz,
    bill_approved_at timestamptz,
    courier text NOT NULL DEFAULT '',
    tracking text NOT NULL DEFAULT '',
    shipped_at timestamptz,
    received_at timestamptz,
    refund_due_at timestamptz,
    refund_overdue_at timestamptz,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    CONSTRAINT jastip_orders_status_known CHECK (status IN ('AGREED', 'ACTIVE', 'BILLED', 'FULFILLING', 'COMPLETED', 'EXPIRED', 'CANCELLED')),
    CONSTRAINT jastip_orders_scheme_known CHECK (scheme IN ('DEPOSIT', 'FULL_UPFRONT', 'PAY_ON_HANDOVER'))
);
CREATE UNIQUE INDEX jastip_orders_number_key ON jastip_orders (number);
CREATE INDEX jastip_orders_session_idx ON jastip_orders (session_id, status);
CREATE INDEX jastip_orders_buyer_idx ON jastip_orders (buyer_user_id, created_at DESC);

CREATE TABLE jastip_order_lines (
    id uuid PRIMARY KEY,
    order_id uuid NOT NULL REFERENCES jastip_orders (id),
    catalog_item_id uuid REFERENCES jastip_catalog_items (id),
    position integer NOT NULL,
    name text NOT NULL,
    qty integer NOT NULL,
    estimate bigint NOT NULL,
    cap bigint NOT NULL,
    status text NOT NULL,
    bought_qty integer NOT NULL DEFAULT 0,
    line_total bigint NOT NULL DEFAULT 0,
    approval_total bigint,
    approval_due_at timestamptz,
    receipt_file_id uuid REFERENCES files (id),
    note text NOT NULL DEFAULT '',
    updated_at timestamptz NOT NULL,
    CONSTRAINT jastip_order_lines_status_known CHECK (status IN (
        'PENDING', 'AWAITING_APPROVAL', 'BOUGHT', 'UNAVAILABLE', 'DECLINED_BY_BUYER', 'CANCELLED'
    )),
    CONSTRAINT jastip_order_lines_qty_range CHECK (qty BETWEEN 1 AND 100 AND bought_qty BETWEEN 0 AND qty),
    CONSTRAINT jastip_order_lines_cap CHECK (cap >= estimate AND line_total >= 0)
);
CREATE UNIQUE INDEX jastip_order_lines_position_key ON jastip_order_lines (order_id, position);

CREATE TABLE jastip_payments (
    id uuid PRIMARY KEY,
    order_id uuid NOT NULL REFERENCES jastip_orders (id),
    kind text NOT NULL,
    amount bigint NOT NULL,
    method text NOT NULL,
    proof_file_id uuid REFERENCES files (id),
    status text NOT NULL,
    recorded_by uuid NOT NULL REFERENCES users (id),
    reviewed_at timestamptz,
    created_at timestamptz NOT NULL,
    CONSTRAINT jastip_payments_kind_known CHECK (kind IN ('PAYMENT', 'REFUND')),
    CONSTRAINT jastip_payments_status_known CHECK (status IN ('PENDING_CONFIRMATION', 'CONFIRMED', 'REJECTED')),
    CONSTRAINT jastip_payments_method_known CHECK (method IN ('CASH', 'BANK_TRANSFER', 'QRIS')),
    CONSTRAINT jastip_payments_amount_positive CHECK (amount > 0)
);
CREATE INDEX jastip_payments_order_idx ON jastip_payments (order_id, created_at);

CREATE TABLE jastip_reviews (
    order_id uuid PRIMARY KEY REFERENCES jastip_orders (id),
    rating integer NOT NULL,
    comment text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL,
    CONSTRAINT jastip_reviews_rating_range CHECK (rating BETWEEN 1 AND 5),
    CONSTRAINT jastip_reviews_comment_length CHECK (char_length(comment) <= 500)
);

-- +goose Down
DROP TABLE jastip_reviews;
DROP TABLE jastip_payments;
DROP TABLE jastip_order_lines;
DROP TABLE jastip_orders;
DROP TABLE jastip_catalog_items;
DROP TABLE jastip_sessions;

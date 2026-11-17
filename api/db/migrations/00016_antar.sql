-- +goose Up
CREATE TABLE delivery_plans (
    id uuid PRIMARY KEY,
    number text NOT NULL,
    partnership_id uuid NOT NULL REFERENCES partnerships (id),
    consignor_org_id uuid NOT NULL REFERENCES organizations (id),
    store_org_id uuid NOT NULL REFERENCES organizations (id),
    source text NOT NULL,
    status text NOT NULL,
    window_start timestamptz NOT NULL,
    window_end timestamptz NOT NULL,
    proposed_start timestamptz,
    proposed_end timestamptz,
    expected_items text NOT NULL DEFAULT '',
    note text NOT NULL DEFAULT '',
    answer_by timestamptz,
    decline_reason text NOT NULL DEFAULT '',
    cancel_reason text NOT NULL DEFAULT '',
    is_short_notice boolean NOT NULL DEFAULT false,
    is_late boolean NOT NULL DEFAULT false,
    closure_id uuid REFERENCES store_closures (id),
    drop_id uuid REFERENCES drops (id),
    created_by uuid REFERENCES users (id),
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    CONSTRAINT delivery_plans_source_known CHECK (source IN ('REQUEST', 'STANDING')),
    CONSTRAINT delivery_plans_status_known CHECK (status IN (
        'REQUESTED', 'RESCHEDULE_PROPOSED', 'CONFIRMED', 'DECLINED', 'UNANSWERED', 'CANCELLED', 'CANCELLED_BY_CLOSURE',
        'FULFILLED', 'FAILED_STORE', 'NO_SHOW'
    )),
    CONSTRAINT delivery_plans_window_order CHECK (window_end > window_start),
    CONSTRAINT delivery_plans_proposal_order CHECK (proposed_start IS NULL OR proposed_end > proposed_start),
    CONSTRAINT delivery_plans_text_length CHECK (
        char_length(expected_items) <= 200 AND char_length(note) <= 500 AND char_length(decline_reason) <= 200
        AND char_length(cancel_reason) <= 200
    )
);
CREATE UNIQUE INDEX delivery_plans_number_key ON delivery_plans (consignor_org_id, number);
CREATE UNIQUE INDEX delivery_plans_standing_day_key ON delivery_plans (partnership_id, window_start) WHERE source = 'STANDING';
CREATE INDEX delivery_plans_store_idx ON delivery_plans (store_org_id, window_start);
CREATE INDEX delivery_plans_consignor_idx ON delivery_plans (consignor_org_id, window_start);
ALTER TABLE delivery_plans ADD CONSTRAINT delivery_plans_no_overlap
    EXCLUDE USING gist (partnership_id WITH =, tstzrange(window_start, window_end, '[)') WITH &&)
    WHERE (status IN ('REQUESTED', 'RESCHEDULE_PROPOSED', 'CONFIRMED'));

CREATE TABLE failed_deliveries (
    id uuid PRIMARY KEY,
    plan_id uuid REFERENCES delivery_plans (id),
    partnership_id uuid NOT NULL REFERENCES partnerships (id),
    reason text NOT NULL,
    photo_file_id uuid NOT NULL REFERENCES files (id),
    distance_bucket text NOT NULL,
    status text NOT NULL,
    fee_amount bigint NOT NULL,
    recorded_by uuid NOT NULL REFERENCES users (id),
    recorded_at timestamptz NOT NULL,
    seal_id uuid NOT NULL REFERENCES seals (id),
    CONSTRAINT failed_deliveries_reason_known CHECK (reason IN ('STORE_CLOSED', 'REFUSED_CONFIRMED_PLAN')),
    CONSTRAINT failed_deliveries_status_known CHECK (status IN ('RECORDED', 'DISPUTED', 'CHARGED', 'WAIVED')),
    CONSTRAINT failed_deliveries_bucket_known CHECK (distance_bucket IN ('NEAR', 'MID', 'FAR', 'UNKNOWN')),
    CONSTRAINT failed_deliveries_fee_range CHECK (fee_amount BETWEEN 0 AND 50000)
);
CREATE INDEX failed_deliveries_partnership_idx ON failed_deliveries (partnership_id, recorded_at);

ALTER TABLE disputes DROP CONSTRAINT disputes_subject_known;
ALTER TABLE disputes ADD CONSTRAINT disputes_subject_known
    CHECK (subject_type IN ('DROP', 'COUNT', 'SETTLEMENT', 'PAYMENT', 'FAILED_DELIVERY', 'NO_SHOW'));

CREATE TABLE push_subscriptions (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users (id),
    endpoint text NOT NULL,
    p256dh text NOT NULL,
    auth text NOT NULL,
    user_agent text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL,
    last_success_at timestamptz,
    CONSTRAINT push_subscriptions_endpoint_https CHECK (endpoint LIKE 'https://%' OR endpoint LIKE 'http://127.0.0.1:%'),
    CONSTRAINT push_subscriptions_lengths CHECK (char_length(endpoint) <= 1000 AND char_length(p256dh) <= 200 AND char_length(auth) <= 100)
);
CREATE UNIQUE INDEX push_subscriptions_endpoint_key ON push_subscriptions (endpoint);
CREATE INDEX push_subscriptions_user_idx ON push_subscriptions (user_id);

ALTER TABLE notifications ADD COLUMN delivered_at timestamptz, ADD COLUMN pushed_at timestamptz;

-- +goose Down
ALTER TABLE notifications DROP COLUMN pushed_at, DROP COLUMN delivered_at;
DROP TABLE push_subscriptions;
ALTER TABLE disputes DROP CONSTRAINT disputes_subject_known;
DROP TABLE failed_deliveries;
DROP TABLE delivery_plans;

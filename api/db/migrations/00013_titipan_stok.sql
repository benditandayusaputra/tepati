-- +goose Up
CREATE TABLE drops (
    id uuid PRIMARY KEY,
    number text NOT NULL,
    partnership_id uuid NOT NULL REFERENCES partnerships (id),
    agreement_id uuid NOT NULL REFERENCES agreements (id),
    store_org_id uuid NOT NULL REFERENCES organizations (id),
    recorder_side text NOT NULL,
    recorder_org_id uuid NOT NULL REFERENCES organizations (id),
    status text NOT NULL,
    delivery_method text,
    courier_name text NOT NULL DEFAULT '',
    courier_service text NOT NULL DEFAULT '',
    courier_ref text NOT NULL DEFAULT '',
    dispatched_at timestamptz,
    arrived_at timestamptz,
    arrival_method text,
    arrival_distance_bucket text,
    occurred_at timestamptz NOT NULL,
    received_at timestamptz NOT NULL,
    recorded_by uuid NOT NULL REFERENCES users (id),
    confirmed_by uuid REFERENCES users (id),
    confirmed_at timestamptz,
    confirm_method text,
    cancelled_at timestamptz,
    cancel_reason text NOT NULL DEFAULT '',
    idempotency_key text NOT NULL,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    CONSTRAINT drops_recorder_side_known CHECK (recorder_side IN ('STORE', 'CONSIGNOR')),
    CONSTRAINT drops_status_known CHECK (status IN (
        'RECORDED', 'IN_TRANSIT', 'ARRIVED', 'CONFIRMED', 'DISPUTED', 'RESOLVED', 'CANCELLED', 'FAILED'
    )),
    CONSTRAINT drops_delivery_method_known CHECK (delivery_method IS NULL OR delivery_method IN ('SELF', 'COURIER')),
    CONSTRAINT drops_arrival_method_known CHECK (
        arrival_method IS NULL OR arrival_method IN ('STORE_SCAN', 'CONSIGNOR_PHOTO', 'COURIER_PHOTO')
    ),
    CONSTRAINT drops_distance_bucket_known CHECK (
        arrival_distance_bucket IS NULL OR arrival_distance_bucket IN ('NEAR', 'MID', 'FAR', 'UNKNOWN')
    ),
    CONSTRAINT drops_confirm_method_known CHECK (confirm_method IS NULL OR confirm_method IN ('MANUAL', 'AUTO', 'IN_PERSON')),
    CONSTRAINT drops_courier_length CHECK (
        char_length(courier_name) <= 80 AND char_length(courier_service) <= 80 AND char_length(courier_ref) <= 80
    ),
    CONSTRAINT drops_idempotency_length CHECK (char_length(idempotency_key) BETWEEN 8 AND 80)
);
CREATE UNIQUE INDEX drops_number_key ON drops (store_org_id, number);
CREATE UNIQUE INDEX drops_idempotency_key ON drops (recorder_org_id, idempotency_key);
CREATE INDEX drops_partnership_idx ON drops (partnership_id, occurred_at DESC);

CREATE TABLE drop_items (
    id uuid PRIMARY KEY,
    drop_id uuid NOT NULL REFERENCES drops (id),
    product_id uuid NOT NULL REFERENCES products (id),
    agreement_item_id uuid NOT NULL REFERENCES agreement_items (id),
    expiry_date date,
    qty_declared integer NOT NULL,
    qty_received integer,
    condition text,
    pricing_model text NOT NULL,
    retail_price bigint NOT NULL,
    deposit_price bigint,
    commission_bps integer,
    stocked_at timestamptz,
    CONSTRAINT drop_items_qty_range CHECK (
        qty_declared BETWEEN 1 AND 10000 AND (qty_received IS NULL OR qty_received BETWEEN 0 AND qty_declared)
    ),
    CONSTRAINT drop_items_condition_known CHECK (
        condition IS NULL OR condition IN ('GOOD', 'PACKAGING_DAMAGED', 'WET', 'CRUSHED', 'OTHER')
    ),
    CONSTRAINT drop_items_model_terms CHECK (
        (pricing_model = 'FIXED_DEPOSIT' AND deposit_price IS NOT NULL AND commission_bps IS NULL)
        OR (pricing_model = 'COMMISSION' AND commission_bps IS NOT NULL AND deposit_price IS NULL)
    )
);
CREATE UNIQUE INDEX drop_items_product_key ON drop_items (drop_id, product_id);

CREATE TABLE stock_movements (
    id uuid PRIMARY KEY,
    partnership_id uuid NOT NULL REFERENCES partnerships (id),
    product_id uuid NOT NULL REFERENCES products (id),
    drop_item_id uuid NOT NULL REFERENCES drop_items (id),
    type text NOT NULL,
    qty integer NOT NULL,
    occurred_at timestamptz NOT NULL,
    source_type text NOT NULL,
    source_id uuid NOT NULL,
    source_number text NOT NULL,
    created_at timestamptz NOT NULL,
    CONSTRAINT stock_movements_type_known CHECK (type IN ('RECEIVE', 'SALE', 'RETURN', 'DISPOSAL', 'ADJUSTMENT')),
    CONSTRAINT stock_movements_sign CHECK (
        (type = 'RECEIVE' AND qty > 0) OR (type IN ('SALE', 'RETURN', 'DISPOSAL') AND qty < 0) OR (type = 'ADJUSTMENT' AND qty <> 0)
    )
);
CREATE INDEX stock_movements_partnership_idx ON stock_movements (partnership_id, product_id, occurred_at);
CREATE INDEX stock_movements_batch_idx ON stock_movements (drop_item_id);

CREATE TABLE drop_events (
    id uuid PRIMARY KEY,
    drop_id uuid NOT NULL REFERENCES drops (id),
    kind text NOT NULL,
    at timestamptz NOT NULL,
    by_user uuid REFERENCES users (id),
    payload jsonb NOT NULL DEFAULT '{}',
    seal_id uuid NOT NULL REFERENCES seals (id),
    CONSTRAINT drop_events_kind_known CHECK (kind IN (
        'CREATED', 'DISPATCH_PHOTO', 'COURIER_HANDOVER', 'ARRIVED', 'RECEIPT', 'RETURNED_BY_CONSIGNOR',
        'DISPUTED', 'CONFIRMED', 'CANCELLED', 'FAILED'
    ))
);
CREATE INDEX drop_events_drop_idx ON drop_events (drop_id, at);

CREATE TABLE drop_evidence (
    id uuid PRIMARY KEY,
    drop_id uuid NOT NULL REFERENCES drops (id),
    stage text NOT NULL,
    file_id uuid NOT NULL REFERENCES files (id),
    received_at timestamptz NOT NULL,
    distance_bucket text,
    by_user uuid NOT NULL REFERENCES users (id),
    CONSTRAINT drop_evidence_stage_known CHECK (stage IN ('DISPATCH', 'COURIER_HANDOVER', 'ARRIVAL', 'RECEIPT', 'FAILED'))
);
CREATE INDEX drop_evidence_drop_idx ON drop_evidence (drop_id, received_at);

CREATE TABLE disputes (
    id uuid PRIMARY KEY,
    number text NOT NULL,
    subject_type text NOT NULL,
    subject_id uuid NOT NULL,
    partnership_id uuid NOT NULL REFERENCES partnerships (id),
    claimant_side text NOT NULL,
    respondent_side text NOT NULL,
    reason text NOT NULL,
    note text NOT NULL DEFAULT '',
    proposal jsonb NOT NULL DEFAULT '{}',
    status text NOT NULL DEFAULT 'OPEN',
    opened_by uuid REFERENCES users (id),
    created_at timestamptz NOT NULL,
    resolved_at timestamptz,
    CONSTRAINT disputes_subject_known CHECK (subject_type IN ('DROP', 'COUNT', 'SETTLEMENT', 'PAYMENT')),
    CONSTRAINT disputes_sides_known CHECK (
        claimant_side IN ('STORE', 'CONSIGNOR') AND respondent_side IN ('STORE', 'CONSIGNOR') AND claimant_side <> respondent_side
    ),
    CONSTRAINT disputes_status_known CHECK (status IN ('OPEN', 'RESOLVED', 'UNRESOLVED'))
);
CREATE UNIQUE INDEX disputes_number_key ON disputes (number);
CREATE UNIQUE INDEX disputes_one_open_per_subject_key ON disputes (subject_type, subject_id) WHERE status = 'OPEN';
CREATE INDEX disputes_partnership_idx ON disputes (partnership_id) WHERE status = 'OPEN';

-- +goose StatementBegin
CREATE FUNCTION reject_change() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP = 'DELETE' AND current_setting('tepati.demo_reset', true) = 'on' THEN
        RETURN OLD;
    END IF;
    RAISE EXCEPTION '% is append only', TG_TABLE_NAME USING ERRCODE = 'restrict_violation';
END
$$;
-- +goose StatementEnd

CREATE TRIGGER drop_events_append_only BEFORE UPDATE OR DELETE ON drop_events
FOR EACH ROW EXECUTE FUNCTION reject_change();
CREATE TRIGGER stock_movements_append_only BEFORE UPDATE OR DELETE ON stock_movements
FOR EACH ROW EXECUTE FUNCTION reject_change();

-- +goose Down
DROP TRIGGER stock_movements_append_only ON stock_movements;
DROP TRIGGER drop_events_append_only ON drop_events;
DROP FUNCTION reject_change();
DROP TABLE disputes;
DROP TABLE drop_evidence;
DROP TABLE drop_events;
DROP TABLE stock_movements;
DROP TABLE drop_items;
DROP TABLE drops;

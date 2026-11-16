-- +goose Up
CREATE EXTENSION IF NOT EXISTS btree_gist;

CREATE TABLE counts (
    id uuid PRIMARY KEY,
    number text NOT NULL,
    partnership_id uuid NOT NULL REFERENCES partnerships (id),
    agreement_id uuid NOT NULL REFERENCES agreements (id),
    store_org_id uuid NOT NULL REFERENCES organizations (id),
    recorder_side text NOT NULL,
    recorder_org_id uuid NOT NULL REFERENCES organizations (id),
    status text NOT NULL,
    note_kind text NOT NULL,
    occurred_at timestamptz NOT NULL,
    received_at timestamptz NOT NULL,
    recorded_by uuid NOT NULL REFERENCES users (id),
    confirmed_by uuid REFERENCES users (id),
    confirmed_at timestamptz,
    confirm_method text,
    idempotency_key text NOT NULL,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    CONSTRAINT counts_recorder_side_known CHECK (recorder_side IN ('STORE', 'CONSIGNOR')),
    CONSTRAINT counts_status_known CHECK (status IN ('RECORDED', 'CONFIRMED', 'DISPUTED', 'RESOLVED')),
    CONSTRAINT counts_note_kind_known CHECK (note_kind IN ('STORE_CLOSING', 'PICKUP', 'BEFORE_NEW_DROP', 'FINAL_RETURN', 'OTHER')),
    CONSTRAINT counts_confirm_method_known CHECK (confirm_method IS NULL OR confirm_method IN ('MANUAL', 'AUTO', 'IN_PERSON')),
    CONSTRAINT counts_idempotency_length CHECK (char_length(idempotency_key) BETWEEN 8 AND 80)
);
CREATE UNIQUE INDEX counts_number_key ON counts (store_org_id, number);
CREATE UNIQUE INDEX counts_idempotency_key ON counts (recorder_org_id, idempotency_key);
CREATE INDEX counts_partnership_idx ON counts (partnership_id, occurred_at DESC);

CREATE TABLE count_lines (
    id uuid PRIMARY KEY,
    count_id uuid NOT NULL REFERENCES counts (id),
    product_id uuid NOT NULL REFERENCES products (id),
    recorded_qty integer NOT NULL,
    remaining_qty integer NOT NULL,
    returned_qty integer NOT NULL,
    sold_qty integer NOT NULL,
    return_reason text,
    return_note text NOT NULL DEFAULT '',
    CONSTRAINT count_lines_qty_range CHECK (
        remaining_qty BETWEEN 0 AND recorded_qty AND returned_qty BETWEEN 0 AND remaining_qty
        AND sold_qty = recorded_qty - remaining_qty
    ),
    CONSTRAINT count_lines_reason_known CHECK (return_reason IS NULL OR return_reason IN (
        'UNSOLD', 'EXPIRED', 'NEAR_EXPIRY', 'DAMAGED_PRODUCT', 'RECALL', 'DISPOSED', 'EXPIRED_STORE_FAULT', 'OTHER'
    )),
    CONSTRAINT count_lines_reason_required CHECK (returned_qty = 0 OR return_reason IS NOT NULL)
);
CREATE UNIQUE INDEX count_lines_product_key ON count_lines (count_id, product_id);

CREATE TABLE settlements (
    id uuid PRIMARY KEY,
    number text NOT NULL,
    partnership_id uuid NOT NULL REFERENCES partnerships (id),
    consignor_org_id uuid NOT NULL REFERENCES organizations (id),
    kind text NOT NULL,
    parent_id uuid REFERENCES settlements (id),
    schedule text NOT NULL,
    period_start timestamptz NOT NULL,
    period_end timestamptz NOT NULL,
    status text NOT NULL,
    gross_amount bigint NOT NULL,
    store_share_amount bigint NOT NULL,
    consignor_share_amount bigint NOT NULL,
    credit_applied bigint NOT NULL DEFAULT 0,
    charges_total bigint NOT NULL DEFAULT 0,
    amount_due bigint NOT NULL,
    paid_total bigint NOT NULL DEFAULT 0,
    due_date date NOT NULL,
    issued_at timestamptz NOT NULL,
    paid_at timestamptz,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    CONSTRAINT settlements_kind_known CHECK (kind IN ('REGULAR', 'REPLACEMENT', 'SUPPLEMENTARY', 'FINAL')),
    CONSTRAINT settlements_schedule_known CHECK (schedule IN ('ON_COUNT', 'WEEKLY', 'MONTHLY')),
    CONSTRAINT settlements_status_known CHECK (status IN ('ISSUED', 'PARTIALLY_PAID', 'PAID', 'DISPUTED', 'REPLACED', 'VOID')),
    CONSTRAINT settlements_period_order CHECK (period_end >= period_start),
    CONSTRAINT settlements_amounts CHECK (
        gross_amount = store_share_amount + consignor_share_amount AND credit_applied >= 0 AND charges_total >= 0
        AND amount_due = consignor_share_amount + charges_total - credit_applied AND amount_due >= 0 AND paid_total >= 0
    )
);
CREATE UNIQUE INDEX settlements_number_key ON settlements (consignor_org_id, number);
CREATE INDEX settlements_partnership_idx ON settlements (partnership_id, issued_at DESC);
ALTER TABLE settlements ADD CONSTRAINT settlements_regular_periods_disjoint
    EXCLUDE USING gist (partnership_id WITH =, tstzrange(period_start, period_end, '[)') WITH &&)
    WHERE (kind = 'REGULAR');

CREATE TABLE sale_allocations (
    id uuid PRIMARY KEY,
    partnership_id uuid NOT NULL REFERENCES partnerships (id),
    count_line_id uuid NOT NULL REFERENCES count_lines (id),
    drop_item_id uuid NOT NULL REFERENCES drop_items (id),
    kind text NOT NULL DEFAULT 'SALE',
    qty integer NOT NULL,
    gross_amount bigint NOT NULL,
    store_share_amount bigint NOT NULL,
    consignor_share_amount bigint NOT NULL,
    occurred_at timestamptz NOT NULL,
    settlement_id uuid REFERENCES settlements (id),
    held_by_dispute_id uuid REFERENCES disputes (id),
    store_fault boolean NOT NULL DEFAULT false,
    CONSTRAINT sale_allocations_kind_known CHECK (kind IN ('SALE', 'CORRECTION', 'VALUE_ADJUSTMENT')),
    CONSTRAINT sale_allocations_amounts CHECK (gross_amount = store_share_amount + consignor_share_amount)
);
CREATE INDEX sale_allocations_unsettled_idx ON sale_allocations (partnership_id, occurred_at) WHERE settlement_id IS NULL;
CREATE INDEX sale_allocations_settlement_idx ON sale_allocations (settlement_id);

CREATE TABLE return_allocations (
    id uuid PRIMARY KEY,
    count_line_id uuid NOT NULL REFERENCES count_lines (id),
    drop_item_id uuid NOT NULL REFERENCES drop_items (id),
    qty integer NOT NULL,
    reason text NOT NULL,
    CONSTRAINT return_allocations_qty_positive CHECK (qty > 0)
);

CREATE TABLE settlement_adjustments (
    id uuid PRIMARY KEY,
    settlement_id uuid NOT NULL REFERENCES settlements (id),
    kind text NOT NULL,
    amount bigint NOT NULL,
    by_user uuid NOT NULL REFERENCES users (id),
    created_at timestamptz NOT NULL,
    CONSTRAINT settlement_adjustments_kind_known CHECK (kind IN ('WRITE_OFF', 'CREDIT_APPLIED')),
    CONSTRAINT settlement_adjustments_write_off_limit CHECK (amount > 0 AND (kind <> 'WRITE_OFF' OR amount <= 500))
);

CREATE TABLE partnership_credits (
    id uuid PRIMARY KEY,
    partnership_id uuid NOT NULL REFERENCES partnerships (id),
    kind text NOT NULL,
    amount bigint NOT NULL,
    source_id uuid NOT NULL,
    created_at timestamptz NOT NULL,
    CONSTRAINT partnership_credits_kind_known CHECK (kind IN ('OVERPAYMENT', 'NEGATIVE_CORRECTION', 'APPLIED', 'REFUNDED')),
    CONSTRAINT partnership_credits_sign CHECK (
        (kind IN ('OVERPAYMENT', 'NEGATIVE_CORRECTION') AND amount > 0) OR (kind IN ('APPLIED', 'REFUNDED') AND amount < 0)
    )
);
CREATE INDEX partnership_credits_partnership_idx ON partnership_credits (partnership_id);

CREATE TABLE payments (
    id uuid PRIMARY KEY,
    settlement_id uuid NOT NULL REFERENCES settlements (id),
    partnership_id uuid NOT NULL REFERENCES partnerships (id),
    direction text NOT NULL DEFAULT 'STORE_TO_CONSIGNOR',
    amount bigint NOT NULL,
    method text NOT NULL,
    paid_on date NOT NULL,
    proof_file_id uuid REFERENCES files (id),
    status text NOT NULL,
    confirm_method text,
    rejection_reason text,
    rejection_note text NOT NULL DEFAULT '',
    recorded_by uuid NOT NULL REFERENCES users (id),
    recorder_side text NOT NULL,
    reviewed_by uuid REFERENCES users (id),
    reviewed_at timestamptz,
    idempotency_key text NOT NULL,
    created_at timestamptz NOT NULL,
    CONSTRAINT payments_direction_known CHECK (direction IN ('STORE_TO_CONSIGNOR', 'CONSIGNOR_TO_STORE')),
    CONSTRAINT payments_amount_positive CHECK (amount > 0),
    CONSTRAINT payments_method_known CHECK (method IN ('CASH', 'BANK_TRANSFER', 'QRIS')),
    CONSTRAINT payments_status_known CHECK (status IN ('PENDING_CONFIRMATION', 'CONFIRMED', 'REJECTED')),
    CONSTRAINT payments_confirm_method_known CHECK (confirm_method IS NULL OR confirm_method IN ('MANUAL', 'AUTO', 'IN_PERSON', 'SELF_RECORDED')),
    CONSTRAINT payments_rejection_known CHECK (rejection_reason IS NULL OR rejection_reason IN (
        'AMOUNT_WRONG', 'NOT_RECEIVED', 'WRONG_ACCOUNT', 'PROOF_UNREADABLE', 'OTHER'
    )),
    CONSTRAINT payments_recorder_side_known CHECK (recorder_side IN ('STORE', 'CONSIGNOR'))
);
CREATE UNIQUE INDEX payments_idempotency_key ON payments (settlement_id, idempotency_key);
CREATE INDEX payments_settlement_idx ON payments (settlement_id, created_at);

CREATE TABLE settlement_charges (
    id uuid PRIMARY KEY,
    settlement_id uuid REFERENCES settlements (id),
    partnership_id uuid NOT NULL REFERENCES partnerships (id),
    kind text NOT NULL,
    source_id uuid NOT NULL,
    amount bigint NOT NULL,
    created_at timestamptz NOT NULL,
    CONSTRAINT settlement_charges_kind_known CHECK (kind IN ('FAILED_DELIVERY_FEE')),
    CONSTRAINT settlement_charges_amount_range CHECK (amount BETWEEN 1 AND 50000)
);
CREATE UNIQUE INDEX settlement_charges_source_key ON settlement_charges (source_id);

-- +goose Down
DROP TABLE settlement_charges;
DROP TABLE payments;
DROP TABLE partnership_credits;
DROP TABLE settlement_adjustments;
DROP TABLE return_allocations;
DROP TABLE sale_allocations;
DROP TABLE settlements;
DROP TABLE count_lines;
DROP TABLE counts;

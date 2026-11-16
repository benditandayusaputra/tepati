-- +goose Up
ALTER TABLE partnerships
    ADD COLUMN show_on_public boolean NOT NULL DEFAULT false,
    ADD COLUMN ending_requested_by uuid REFERENCES organizations (id),
    ADD COLUMN ending_requested_at timestamptz,
    ADD COLUMN ending_effective_on date,
    ADD COLUMN end_reason text NOT NULL DEFAULT '',
    ADD COLUMN agreement_document_id uuid REFERENCES documents (id),
    ADD CONSTRAINT partnerships_end_reason_length CHECK (char_length(end_reason) <= 500),
    ADD CONSTRAINT partnerships_ending_complete CHECK (
        status <> 'ENDING' OR (ending_requested_by IS NOT NULL AND ending_effective_on IS NOT NULL)
    );

ALTER TABLE agreements
    ADD COLUMN source_document_id uuid REFERENCES documents (id),
    ADD COLUMN settlement_schedule text NOT NULL DEFAULT 'ON_COUNT',
    ADD COLUMN payment_term_days integer NOT NULL DEFAULT 0,
    ADD COLUMN count_rhythm text NOT NULL DEFAULT 'EACH_VISIT',
    ADD COLUMN standing_weekdays integer[] NOT NULL DEFAULT '{}',
    ADD COLUMN standing_window_start integer,
    ADD COLUMN standing_window_end integer,
    ADD COLUMN note text NOT NULL DEFAULT '',
    ADD CONSTRAINT agreements_schedule_known CHECK (settlement_schedule IN ('ON_COUNT', 'WEEKLY', 'MONTHLY')),
    ADD CONSTRAINT agreements_term_range CHECK (payment_term_days BETWEEN 0 AND 30),
    ADD CONSTRAINT agreements_rhythm_known CHECK (count_rhythm IN ('DAILY', 'EACH_VISIT', 'WEEKLY')),
    ADD CONSTRAINT agreements_standing_weekdays_range CHECK (standing_weekdays <@ ARRAY[0, 1, 2, 3, 4, 5, 6]),
    ADD CONSTRAINT agreements_standing_window CHECK (
        (standing_window_start IS NULL AND standing_window_end IS NULL AND cardinality(standing_weekdays) = 0)
        OR (standing_window_start BETWEEN 0 AND 1439 AND standing_window_end BETWEEN standing_window_start + 1 AND 1440)
    ),
    ADD CONSTRAINT agreements_note_length CHECK (char_length(note) <= 500);

CREATE TABLE agreement_items (
    id uuid PRIMARY KEY,
    agreement_id uuid NOT NULL REFERENCES agreements (id),
    product_id uuid NOT NULL REFERENCES products (id),
    pricing_model text NOT NULL,
    retail_price bigint NOT NULL,
    deposit_price bigint,
    commission_bps integer,
    is_discontinued boolean NOT NULL DEFAULT false,
    CONSTRAINT agreement_items_model_terms CHECK (
        (pricing_model = 'FIXED_DEPOSIT' AND deposit_price BETWEEN 0 AND retail_price AND commission_bps IS NULL)
        OR (pricing_model = 'COMMISSION' AND commission_bps BETWEEN 0 AND 5000 AND deposit_price IS NULL)
    ),
    CONSTRAINT agreement_items_retail_range CHECK (retail_price BETWEEN 0 AND 100000000)
);
CREATE UNIQUE INDEX agreement_items_product_key ON agreement_items (agreement_id, product_id);

CREATE TABLE proposals (
    id uuid PRIMARY KEY,
    number text NOT NULL,
    kind text NOT NULL,
    consignor_org_id uuid NOT NULL REFERENCES organizations (id),
    store_org_id uuid NOT NULL REFERENCES organizations (id),
    from_org_id uuid NOT NULL REFERENCES organizations (id),
    awaiting_org_id uuid NOT NULL REFERENCES organizations (id),
    partnership_id uuid REFERENCES partnerships (id),
    ledger_id uuid NOT NULL,
    status text NOT NULL,
    current_revision_no integer NOT NULL,
    expires_at timestamptz NOT NULL,
    decision_reason text NOT NULL DEFAULT '',
    decided_at timestamptz,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    CONSTRAINT proposals_kind_known CHECK (kind IN ('NEW', 'ADD_PRODUCT')),
    CONSTRAINT proposals_status_known CHECK (status IN ('OPEN', 'ACCEPTED', 'DECLINED', 'WITHDRAWN', 'EXPIRED')),
    CONSTRAINT proposals_parties_distinct CHECK (consignor_org_id <> store_org_id),
    CONSTRAINT proposals_awaiting_party CHECK (awaiting_org_id IN (consignor_org_id, store_org_id) AND awaiting_org_id <> from_org_id),
    CONSTRAINT proposals_reason_length CHECK (char_length(decision_reason) <= 500)
);
CREATE UNIQUE INDEX proposals_number_key ON proposals (number);
CREATE UNIQUE INDEX proposals_one_open_per_pair_key ON proposals (consignor_org_id, store_org_id, kind) WHERE status = 'OPEN';
CREATE INDEX proposals_consignor_idx ON proposals (consignor_org_id, updated_at DESC);
CREATE INDEX proposals_store_idx ON proposals (store_org_id, updated_at DESC);

CREATE TABLE proposal_revisions (
    id uuid PRIMARY KEY,
    proposal_id uuid NOT NULL REFERENCES proposals (id),
    revision_no integer NOT NULL,
    author_org_id uuid NOT NULL REFERENCES organizations (id),
    author_user_id uuid NOT NULL REFERENCES users (id),
    settlement_schedule text NOT NULL,
    payment_term_days integer NOT NULL,
    count_rhythm text NOT NULL,
    standing_weekdays integer[] NOT NULL DEFAULT '{}',
    standing_window_start integer,
    standing_window_end integer,
    notice_cutoff_days integer NOT NULL,
    notice_cutoff_time integer NOT NULL,
    failed_delivery_fee bigint NOT NULL,
    note text NOT NULL DEFAULT '',
    message text NOT NULL DEFAULT '',
    author_identity jsonb NOT NULL,
    target_identity jsonb NOT NULL,
    offer_document_id uuid NOT NULL REFERENCES documents (id),
    created_at timestamptz NOT NULL,
    CONSTRAINT proposal_revisions_message_length CHECK (char_length(message) <= 500)
);
CREATE UNIQUE INDEX proposal_revisions_number_key ON proposal_revisions (proposal_id, revision_no);

CREATE TABLE proposal_items (
    id uuid PRIMARY KEY,
    revision_id uuid NOT NULL REFERENCES proposal_revisions (id),
    product_id uuid NOT NULL REFERENCES products (id),
    action text NOT NULL DEFAULT 'ADD',
    pricing_model text NOT NULL,
    retail_price bigint NOT NULL,
    deposit_price bigint,
    commission_bps integer,
    CONSTRAINT proposal_items_action_known CHECK (action IN ('ADD')),
    CONSTRAINT proposal_items_model_terms CHECK (
        (pricing_model = 'FIXED_DEPOSIT' AND deposit_price BETWEEN 0 AND retail_price AND commission_bps IS NULL)
        OR (pricing_model = 'COMMISSION' AND commission_bps BETWEEN 0 AND 5000 AND deposit_price IS NULL)
    ),
    CONSTRAINT proposal_items_retail_range CHECK (retail_price BETWEEN 0 AND 100000000)
);
CREATE UNIQUE INDEX proposal_items_product_key ON proposal_items (revision_id, product_id);

-- +goose Down
DROP TABLE proposal_items;
DROP TABLE proposal_revisions;
DROP TABLE proposals;
DROP TABLE agreement_items;
ALTER TABLE agreements
    DROP COLUMN source_document_id, DROP COLUMN settlement_schedule, DROP COLUMN payment_term_days,
    DROP COLUMN count_rhythm, DROP COLUMN standing_weekdays, DROP COLUMN standing_window_start,
    DROP COLUMN standing_window_end, DROP COLUMN note;
ALTER TABLE partnerships
    DROP COLUMN show_on_public, DROP COLUMN ending_requested_by, DROP COLUMN ending_requested_at,
    DROP COLUMN ending_effective_on, DROP COLUMN end_reason, DROP COLUMN agreement_document_id;

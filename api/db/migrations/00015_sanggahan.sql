-- +goose Up
ALTER TABLE disputes DROP CONSTRAINT disputes_status_known;
UPDATE disputes SET status = 'RESOLVED_ACCEPTED' WHERE status = 'RESOLVED';
UPDATE disputes SET status = 'CLOSED_UNRESOLVED' WHERE status = 'UNRESOLVED';
ALTER TABLE disputes ADD CONSTRAINT disputes_status_known CHECK (status IN (
    'OPEN', 'COUNTERED', 'ESCALATED', 'RESOLVED_ACCEPTED', 'RESOLVED_DEEMED', 'RESOLVED_SUPERSEDED', 'RESOLVED_JOINT_COUNT',
    'CLOSED_UNRESOLVED', 'WITHDRAWN'
));
DROP INDEX disputes_one_open_per_subject_key;
DROP INDEX disputes_partnership_idx;
ALTER TABLE disputes
    ADD COLUMN subject_number text NOT NULL DEFAULT '',
    ADD COLUMN is_bounded boolean NOT NULL DEFAULT false,
    ADD COLUMN proposed_by_side text,
    ADD COLUMN claimant_proposals integer NOT NULL DEFAULT 1,
    ADD COLUMN respondent_proposals integer NOT NULL DEFAULT 0,
    ADD COLUMN respond_by timestamptz,
    ADD COLUMN escalated_at timestamptz,
    ADD COLUMN resolution_seal_id uuid REFERENCES seals (id),
    ADD COLUMN updated_at timestamptz,
    ADD CONSTRAINT disputes_proposals_range CHECK (claimant_proposals >= 0 AND respondent_proposals >= 0),
    ADD CONSTRAINT disputes_proposed_by_known CHECK (proposed_by_side IS NULL OR proposed_by_side IN ('STORE', 'CONSIGNOR'));
UPDATE disputes SET proposed_by_side = claimant_side, updated_at = created_at;
CREATE UNIQUE INDEX disputes_one_active_per_subject_key ON disputes (subject_type, subject_id)
    WHERE status IN ('OPEN', 'COUNTERED', 'ESCALATED');
CREATE INDEX disputes_partnership_idx ON disputes (partnership_id, created_at DESC);

CREATE TABLE dispute_rounds (
    id uuid PRIMARY KEY,
    dispute_id uuid NOT NULL REFERENCES disputes (id),
    seq integer NOT NULL,
    side text,
    action text NOT NULL,
    proposal jsonb NOT NULL DEFAULT '{}',
    note text NOT NULL DEFAULT '',
    evidence_file_ids uuid[] NOT NULL DEFAULT '{}',
    by_user uuid REFERENCES users (id),
    created_at timestamptz NOT NULL,
    CONSTRAINT dispute_rounds_side_known CHECK (side IS NULL OR side IN ('STORE', 'CONSIGNOR')),
    CONSTRAINT dispute_rounds_action_known CHECK (action IN (
        'PROPOSE', 'ACCEPT', 'MAINTAIN', 'WITHDRAW', 'SILENCE', 'ESCALATION_EXPIRED', 'SUPERSEDE', 'JOINT_COUNT'
    )),
    CONSTRAINT dispute_rounds_evidence_limit CHECK (cardinality(evidence_file_ids) <= 5)
);
CREATE UNIQUE INDEX dispute_rounds_seq_key ON dispute_rounds (dispute_id, seq);

CREATE TABLE corrections (
    id uuid PRIMARY KEY,
    number text NOT NULL,
    dispute_id uuid NOT NULL REFERENCES disputes (id),
    partnership_id uuid NOT NULL REFERENCES partnerships (id),
    store_org_id uuid NOT NULL REFERENCES organizations (id),
    content jsonb NOT NULL,
    seal_id uuid NOT NULL REFERENCES seals (id),
    created_at timestamptz NOT NULL
);
CREATE UNIQUE INDEX corrections_number_key ON corrections (store_org_id, number);
CREATE UNIQUE INDEX corrections_dispute_key ON corrections (dispute_id);

CREATE TRIGGER dispute_rounds_append_only BEFORE UPDATE OR DELETE ON dispute_rounds
    FOR EACH ROW EXECUTE FUNCTION reject_change();
CREATE TRIGGER corrections_append_only BEFORE UPDATE OR DELETE ON corrections
    FOR EACH ROW EXECUTE FUNCTION reject_change();

ALTER TABLE sale_allocations
    ALTER COLUMN count_line_id DROP NOT NULL,
    ALTER COLUMN drop_item_id DROP NOT NULL,
    ADD COLUMN dispute_id uuid REFERENCES disputes (id),
    ADD CONSTRAINT sale_allocations_source CHECK (
        (kind = 'SALE' AND count_line_id IS NOT NULL AND drop_item_id IS NOT NULL)
        OR (kind = 'CORRECTION' AND drop_item_id IS NOT NULL AND dispute_id IS NOT NULL)
        OR (kind = 'VALUE_ADJUSTMENT' AND dispute_id IS NOT NULL AND qty = 0)
    );
CREATE INDEX sale_allocations_dispute_idx ON sale_allocations (dispute_id) WHERE dispute_id IS NOT NULL;
CREATE INDEX sale_allocations_held_idx ON sale_allocations (held_by_dispute_id) WHERE held_by_dispute_id IS NOT NULL;

ALTER TABLE return_allocations
    DROP CONSTRAINT return_allocations_qty_positive,
    ADD COLUMN dispute_id uuid REFERENCES disputes (id),
    ADD CONSTRAINT return_allocations_qty_sign CHECK (qty > 0 OR (qty < 0 AND dispute_id IS NOT NULL));

ALTER TABLE settlements
    ADD COLUMN disputed_since timestamptz,
    ADD COLUMN extended_days integer NOT NULL DEFAULT 0,
    ADD CONSTRAINT settlements_extended_days_range CHECK (extended_days >= 0);

ALTER TABLE drop_events DROP CONSTRAINT drop_events_kind_known;
ALTER TABLE drop_events ADD CONSTRAINT drop_events_kind_known CHECK (kind IN (
    'CREATED', 'DISPATCH_PHOTO', 'COURIER_HANDOVER', 'ARRIVED', 'RECEIPT', 'RETURNED_BY_CONSIGNOR',
    'DISPUTED', 'CONFIRMED', 'CANCELLED', 'FAILED', 'CORRECTED', 'RESOLVED'
));

-- +goose Down
ALTER TABLE drop_events DROP CONSTRAINT drop_events_kind_known;
ALTER TABLE settlements DROP COLUMN extended_days, DROP COLUMN disputed_since;
ALTER TABLE return_allocations DROP CONSTRAINT return_allocations_qty_sign, DROP COLUMN dispute_id;
ALTER TABLE sale_allocations DROP CONSTRAINT sale_allocations_source, DROP COLUMN dispute_id;
DROP TABLE corrections;
DROP TABLE dispute_rounds;
DROP INDEX disputes_partnership_idx;
DROP INDEX disputes_one_active_per_subject_key;
ALTER TABLE disputes DROP CONSTRAINT disputes_status_known;

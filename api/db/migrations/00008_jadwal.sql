-- +goose Up
CREATE TABLE store_hours (
    organization_id uuid NOT NULL REFERENCES organizations (id),
    version integer NOT NULL,
    effective_from date NOT NULL,
    weekday integer NOT NULL,
    open_ranges jsonb NOT NULL,
    receiving_ranges jsonb NOT NULL,
    created_at timestamptz NOT NULL,
    PRIMARY KEY (organization_id, version, weekday),
    CONSTRAINT store_hours_weekday_range CHECK (weekday BETWEEN 0 AND 6),
    CONSTRAINT store_hours_version_positive CHECK (version > 0)
);
CREATE INDEX store_hours_effective_idx ON store_hours (organization_id, effective_from);

CREATE TABLE store_closures (
    id uuid PRIMARY KEY,
    number text NOT NULL,
    organization_id uuid NOT NULL REFERENCES organizations (id),
    kind text NOT NULL,
    starts_at timestamptz NOT NULL,
    ends_at timestamptz NOT NULL,
    reason text NOT NULL DEFAULT '',
    pickup_until timestamptz,
    supersedes_id uuid REFERENCES store_closures (id),
    cancelled_at timestamptz,
    announced_at timestamptz NOT NULL,
    announced_by uuid NOT NULL REFERENCES users (id),
    CONSTRAINT store_closures_kind_known CHECK (kind IN ('PLANNED', 'EMERGENCY', 'FORCE_MAJEURE')),
    CONSTRAINT store_closures_range_valid CHECK (ends_at > starts_at),
    CONSTRAINT store_closures_reason_required CHECK (kind = 'PLANNED' OR char_length(reason) >= 3),
    CONSTRAINT store_closures_reason_length CHECK (char_length(reason) <= 200)
);
CREATE UNIQUE INDEX store_closures_number_key ON store_closures (organization_id, number);
CREATE UNIQUE INDEX store_closures_superseded_once_key ON store_closures (supersedes_id) WHERE supersedes_id IS NOT NULL;
CREATE INDEX store_closures_range_idx ON store_closures (organization_id, ends_at);

-- +goose StatementBegin
CREATE FUNCTION store_closures_reject_change() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP = 'DELETE' AND current_setting('tepati.demo_reset', true) = 'on' THEN
        RETURN OLD;
    END IF;
    RAISE EXCEPTION 'store closures are append-only' USING ERRCODE = 'restrict_violation';
END
$$;
-- +goose StatementEnd

CREATE TRIGGER store_closures_append_only
BEFORE UPDATE OR DELETE ON store_closures
FOR EACH ROW EXECUTE FUNCTION store_closures_reject_change();

CREATE TABLE closure_partnership_status (
    closure_id uuid NOT NULL REFERENCES store_closures (id),
    partnership_id uuid NOT NULL REFERENCES partnerships (id),
    timeliness text NOT NULL,
    PRIMARY KEY (closure_id, partnership_id),
    CONSTRAINT closure_partnership_status_known CHECK (timeliness IN ('ON_TIME', 'LATE', 'AFTER_START', 'NONE'))
);

-- +goose Down
DROP TABLE closure_partnership_status;
DROP TRIGGER store_closures_append_only ON store_closures;
DROP FUNCTION store_closures_reject_change();
DROP TABLE store_closures;
DROP TABLE store_hours;

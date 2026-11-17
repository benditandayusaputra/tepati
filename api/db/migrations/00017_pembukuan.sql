-- +goose Up
CREATE TABLE ledger_books (
    organization_id uuid PRIMARY KEY REFERENCES organizations (id),
    role text NOT NULL,
    started_on date NOT NULL,
    taxpayer_form text NOT NULL,
    depreciation_method text NOT NULL,
    capitalization_threshold bigint NOT NULL,
    target_margin_bps integer NOT NULL,
    created_at timestamptz NOT NULL,
    CONSTRAINT ledger_books_role_known CHECK (role IN ('CONSIGNOR', 'STORE', 'JASTIPER')),
    CONSTRAINT ledger_books_taxpayer_known CHECK (taxpayer_form IN ('INDIVIDUAL', 'SOLE_COMPANY', 'COOPERATIVE', 'OTHER')),
    CONSTRAINT ledger_books_method_known CHECK (depreciation_method IN ('STRAIGHT_LINE', 'DECLINING_BALANCE')),
    CONSTRAINT ledger_books_threshold_range CHECK (capitalization_threshold BETWEEN 0 AND 100000000),
    CONSTRAINT ledger_books_margin_range CHECK (target_margin_bps BETWEEN 0 AND 8000)
);

CREATE TABLE journal_entries (
    id uuid PRIMARY KEY,
    organization_id uuid NOT NULL REFERENCES ledger_books (organization_id),
    number text NOT NULL,
    entry_date date NOT NULL,
    kind text NOT NULL,
    source_type text NOT NULL DEFAULT '',
    source_id uuid,
    source_number text NOT NULL DEFAULT '',
    confirmation text NOT NULL,
    description text NOT NULL,
    reverses_id uuid REFERENCES journal_entries (id),
    created_by uuid REFERENCES users (id),
    created_at timestamptz NOT NULL,
    CONSTRAINT journal_entries_kind_known CHECK (kind IN ('AUTO', 'MANUAL', 'OPENING', 'REVERSAL', 'DEPRECIATION', 'CLOSING')),
    CONSTRAINT journal_entries_confirmation_known CHECK (confirmation IN ('COUNTERPARTY_CONFIRMED', 'SELF_RECORDED')),
    CONSTRAINT journal_entries_description_length CHECK (char_length(description) BETWEEN 1 AND 300)
);
CREATE UNIQUE INDEX journal_entries_number_key ON journal_entries (organization_id, number);
CREATE UNIQUE INDEX journal_entries_auto_source_key ON journal_entries (organization_id, source_type, source_id) WHERE kind IN ('AUTO', 'DEPRECIATION');
CREATE UNIQUE INDEX journal_entries_reversal_key ON journal_entries (reverses_id) WHERE reverses_id IS NOT NULL;
CREATE UNIQUE INDEX journal_entries_opening_key ON journal_entries (organization_id) WHERE kind = 'OPENING';
CREATE INDEX journal_entries_date_idx ON journal_entries (organization_id, entry_date, number);
CREATE INDEX journal_entries_source_idx ON journal_entries (source_type, source_id);

CREATE TABLE journal_lines (
    entry_id uuid NOT NULL REFERENCES journal_entries (id),
    line_no integer NOT NULL,
    account_code text NOT NULL,
    debit bigint NOT NULL DEFAULT 0,
    credit bigint NOT NULL DEFAULT 0,
    partnership_id uuid REFERENCES partnerships (id),
    PRIMARY KEY (entry_id, line_no),
    CONSTRAINT journal_lines_one_side CHECK ((debit > 0 AND credit = 0) OR (credit > 0 AND debit = 0))
);
CREATE INDEX journal_lines_account_idx ON journal_lines (account_code);
CREATE INDEX journal_lines_partnership_idx ON journal_lines (partnership_id) WHERE partnership_id IS NOT NULL;

-- +goose StatementBegin
CREATE FUNCTION journal_entry_must_balance() RETURNS trigger
LANGUAGE plpgsql AS $$
DECLARE
    entry uuid;
    total_debit bigint;
    total_credit bigint;
    line_count integer;
BEGIN
    IF TG_TABLE_NAME = 'journal_lines' THEN
        entry := NEW.entry_id;
    ELSE
        entry := NEW.id;
    END IF;
    SELECT COALESCE(sum(debit), 0), COALESCE(sum(credit), 0), count(*)
    INTO total_debit, total_credit, line_count
    FROM journal_lines WHERE entry_id = entry;
    IF line_count < 2 OR total_debit <> total_credit THEN
        RAISE EXCEPTION 'journal % unbalanced: debit % credit %', entry, total_debit, total_credit
            USING ERRCODE = 'check_violation', CONSTRAINT = 'journal_entries_balanced';
    END IF;
    RETURN NULL;
END
$$;

CREATE FUNCTION journal_lines_reject_change() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP = 'DELETE' AND current_setting('tepati.demo_reset', true) = 'on' THEN
        RETURN OLD;
    END IF;
    RAISE EXCEPTION 'journal lines are append-only' USING ERRCODE = 'restrict_violation';
END
$$;

CREATE FUNCTION journal_entries_allow_confirmation_only() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP = 'DELETE' AND current_setting('tepati.demo_reset', true) = 'on' THEN
        RETURN OLD;
    END IF;
    IF TG_OP = 'UPDATE' AND (to_jsonb(NEW) - 'confirmation') = (to_jsonb(OLD) - 'confirmation') THEN
        RETURN NEW;
    END IF;
    RAISE EXCEPTION 'posted journals are immutable' USING ERRCODE = 'restrict_violation';
END
$$;
-- +goose StatementEnd

CREATE CONSTRAINT TRIGGER journal_lines_balanced
AFTER INSERT ON journal_lines DEFERRABLE INITIALLY DEFERRED
FOR EACH ROW EXECUTE FUNCTION journal_entry_must_balance();

CREATE CONSTRAINT TRIGGER journal_entries_balanced
AFTER INSERT ON journal_entries DEFERRABLE INITIALLY DEFERRED
FOR EACH ROW EXECUTE FUNCTION journal_entry_must_balance();

CREATE TRIGGER journal_lines_append_only
BEFORE UPDATE OR DELETE ON journal_lines
FOR EACH ROW EXECUTE FUNCTION journal_lines_reject_change();

CREATE TRIGGER journal_entries_immutable
BEFORE UPDATE OR DELETE ON journal_entries
FOR EACH ROW EXECUTE FUNCTION journal_entries_allow_confirmation_only();

CREATE TABLE ledger_periods (
    organization_id uuid NOT NULL REFERENCES ledger_books (organization_id),
    month date NOT NULL,
    closed_at timestamptz NOT NULL,
    closed_by uuid NOT NULL REFERENCES users (id),
    PRIMARY KEY (organization_id, month),
    CONSTRAINT ledger_periods_first_day CHECK (extract(day FROM month) = 1)
);

CREATE TABLE materials (
    id uuid PRIMARY KEY,
    organization_id uuid NOT NULL REFERENCES ledger_books (organization_id),
    name text NOT NULL,
    unit text NOT NULL,
    kind text NOT NULL,
    qty bigint NOT NULL DEFAULT 0,
    value bigint NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL,
    CONSTRAINT materials_kind_known CHECK (kind IN ('RAW', 'PACKAGING')),
    CONSTRAINT materials_unit_known CHECK (unit IN ('GRAM', 'MILLILITER', 'PIECE', 'SHEET', 'ITEM')),
    CONSTRAINT materials_name_length CHECK (char_length(name) BETWEEN 2 AND 80),
    CONSTRAINT materials_not_negative CHECK (qty >= 0 AND value >= 0)
);
CREATE UNIQUE INDEX materials_name_key ON materials (organization_id, lower(name));

CREATE TABLE recipes (
    product_id uuid PRIMARY KEY REFERENCES products (id),
    organization_id uuid NOT NULL REFERENCES ledger_books (organization_id),
    yield integer NOT NULL,
    conversion_cost bigint NOT NULL,
    updated_at timestamptz NOT NULL,
    CONSTRAINT recipes_yield_range CHECK (yield BETWEEN 1 AND 10000),
    CONSTRAINT recipes_conversion_range CHECK (conversion_cost BETWEEN 0 AND 100000000)
);

CREATE TABLE recipe_items (
    product_id uuid NOT NULL REFERENCES recipes (product_id),
    material_id uuid NOT NULL REFERENCES materials (id),
    qty bigint NOT NULL,
    is_per_unit boolean NOT NULL,
    PRIMARY KEY (product_id, material_id),
    CONSTRAINT recipe_items_qty_range CHECK (qty BETWEEN 1 AND 100000000)
);

CREATE TABLE productions (
    id uuid PRIMARY KEY,
    organization_id uuid NOT NULL REFERENCES ledger_books (organization_id),
    product_id uuid NOT NULL REFERENCES products (id),
    batches integer NOT NULL,
    actual_yield integer NOT NULL,
    conversion_cost bigint NOT NULL,
    total_cost bigint NOT NULL,
    produced_on date NOT NULL,
    created_by uuid NOT NULL REFERENCES users (id),
    created_at timestamptz NOT NULL,
    CONSTRAINT productions_positive CHECK (batches > 0 AND actual_yield > 0 AND conversion_cost >= 0)
);

CREATE TABLE ledger_product_costs (
    product_id uuid PRIMARY KEY REFERENCES products (id),
    organization_id uuid NOT NULL REFERENCES organizations (id),
    qty bigint NOT NULL,
    value bigint NOT NULL,
    last_unit_cost bigint NOT NULL
);

CREATE TABLE ledger_batch_costs (
    drop_item_id uuid NOT NULL REFERENCES drop_items (id),
    pool text NOT NULL,
    organization_id uuid NOT NULL REFERENCES organizations (id),
    qty bigint NOT NULL,
    value bigint NOT NULL,
    PRIMARY KEY (drop_item_id, pool),
    CONSTRAINT ledger_batch_costs_pool_known CHECK (pool IN ('TRANSIT', 'STORE', 'SOLD', 'DISCARDED', 'RESTOCKED'))
);

CREATE TABLE fixed_assets (
    id uuid PRIMARY KEY,
    organization_id uuid NOT NULL REFERENCES ledger_books (organization_id),
    name text NOT NULL,
    account_code text NOT NULL,
    acquired_on date NOT NULL,
    cost bigint NOT NULL,
    residual bigint NOT NULL,
    useful_months integer NOT NULL,
    method text NOT NULL,
    disposed_on date,
    disposal_proceeds bigint,
    created_at timestamptz NOT NULL,
    CONSTRAINT fixed_assets_account_known CHECK (account_code IN ('1501', '1502', '1503', '1504', '1505')),
    CONSTRAINT fixed_assets_method_known CHECK (method IN ('STRAIGHT_LINE', 'DECLINING_BALANCE')),
    CONSTRAINT fixed_assets_amounts CHECK (cost > 0 AND residual >= 0 AND residual < cost AND useful_months BETWEEN 0 AND 600),
    CONSTRAINT fixed_assets_name_length CHECK (char_length(name) BETWEEN 2 AND 80)
);

-- +goose Down
DROP TABLE fixed_assets;
DROP TABLE ledger_batch_costs;
DROP TABLE ledger_product_costs;
DROP TABLE productions;
DROP TABLE recipe_items;
DROP TABLE recipes;
DROP TABLE materials;
DROP TABLE ledger_periods;
DROP TRIGGER journal_entries_immutable ON journal_entries;
DROP TRIGGER journal_lines_append_only ON journal_lines;
DROP TRIGGER journal_entries_balanced ON journal_entries;
DROP TRIGGER journal_lines_balanced ON journal_lines;
DROP TABLE journal_lines;
DROP TABLE journal_entries;
DROP FUNCTION journal_entries_allow_confirmation_only();
DROP FUNCTION journal_lines_reject_change();
DROP FUNCTION journal_entry_must_balance();
DROP TABLE ledger_books;

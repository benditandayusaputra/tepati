-- +goose Up
CREATE TABLE ledger_accounts (
    organization_id uuid NOT NULL REFERENCES ledger_books (organization_id),
    code text NOT NULL,
    parent_code text,
    name text NOT NULL,
    is_active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (organization_id, code),
    CONSTRAINT ledger_accounts_code_format CHECK (
        (parent_code IS NULL AND code ~ '^[1-8][0-9]{3}$')
        OR (parent_code ~ '^[1-8][0-9]{3}$' AND code ~ ('^' || parent_code || '\.[0-9]{2}$'))
    ),
    CONSTRAINT ledger_accounts_name_length CHECK (char_length(name) BETWEEN 2 AND 80),
    CONSTRAINT ledger_accounts_system_active CHECK (is_active OR parent_code IS NOT NULL)
);

ALTER TABLE ledger_periods
    ADD COLUMN reopened_at timestamptz,
    ADD COLUMN reopened_by uuid REFERENCES users (id),
    ADD COLUMN reopen_reason text,
    ADD CONSTRAINT ledger_periods_reopen_complete CHECK (
        (reopened_at IS NULL AND reopened_by IS NULL AND reopen_reason IS NULL)
        OR (reopened_at IS NOT NULL AND reopened_by IS NOT NULL AND char_length(reopen_reason) BETWEEN 3 AND 500)
    );

CREATE TABLE material_movements (
    id uuid PRIMARY KEY,
    organization_id uuid NOT NULL REFERENCES ledger_books (organization_id),
    material_id uuid NOT NULL REFERENCES materials (id),
    kind text NOT NULL,
    qty bigint NOT NULL,
    value bigint NOT NULL,
    packs bigint,
    pack_content bigint,
    production_id uuid REFERENCES productions (id),
    entry_id uuid REFERENCES journal_entries (id),
    occurred_on date NOT NULL,
    created_at timestamptz NOT NULL,
    CONSTRAINT material_movements_kind_known CHECK (kind IN ('OPENING', 'PURCHASE', 'PRODUCTION_USE', 'STOCKTAKE')),
    CONSTRAINT material_movements_shape CHECK (
        (kind = 'PURCHASE' AND qty > 0 AND value > 0 AND packs > 0 AND pack_content > 0)
        OR (kind = 'PRODUCTION_USE' AND qty < 0 AND value <= 0 AND production_id IS NOT NULL)
        OR kind IN ('OPENING', 'STOCKTAKE')
    )
);
CREATE INDEX material_movements_material_idx ON material_movements (material_id, created_at, id);

INSERT INTO material_movements (id, organization_id, material_id, kind, qty, value, occurred_on, created_at)
SELECT gen_random_uuid(), m.organization_id, m.id, 'OPENING', m.qty, m.value, (now() AT TIME ZONE o.timezone)::date, now()
FROM materials m JOIN organizations o ON o.id = m.organization_id
WHERE m.qty <> 0 OR m.value <> 0;

CREATE TABLE depreciation_lines (
    asset_id uuid NOT NULL REFERENCES fixed_assets (id),
    organization_id uuid NOT NULL REFERENCES ledger_books (organization_id),
    month date NOT NULL,
    amount bigint,
    entry_id uuid NOT NULL REFERENCES journal_entries (id),
    created_at timestamptz NOT NULL,
    PRIMARY KEY (asset_id, month),
    CONSTRAINT depreciation_lines_first_day CHECK (extract(day FROM month) = 1),
    CONSTRAINT depreciation_lines_amount CHECK (amount IS NULL OR amount > 0)
);
CREATE INDEX depreciation_lines_org_idx ON depreciation_lines (organization_id, month);

INSERT INTO depreciation_lines (asset_id, organization_id, month, amount, entry_id, created_at)
SELECT a.id, a.organization_id, date_trunc('month', e.entry_date)::date, NULL, e.id, now()
FROM journal_entries e
JOIN fixed_assets a ON a.organization_id = e.organization_id AND a.created_at <= e.created_at
WHERE e.kind = 'DEPRECIATION' AND date_trunc('month', a.acquired_on) <= date_trunc('month', e.entry_date)
    AND (a.disposed_on IS NULL OR date_trunc('month', a.disposed_on) > date_trunc('month', e.entry_date))
ON CONFLICT DO NOTHING;

CREATE TABLE tax_estimates (
    organization_id uuid NOT NULL REFERENCES ledger_books (organization_id),
    month date NOT NULL,
    gross_revenue bigint NOT NULL,
    cumulative_before bigint NOT NULL,
    taxable_base bigint NOT NULL,
    tax_amount bigint NOT NULL,
    estimate_entry_id uuid NOT NULL REFERENCES journal_entries (id),
    created_at timestamptz NOT NULL,
    paid_on date,
    paid_amount bigint,
    ntpn text,
    payment_entry_id uuid REFERENCES journal_entries (id),
    paid_at timestamptz,
    PRIMARY KEY (organization_id, month),
    CONSTRAINT tax_estimates_first_day CHECK (extract(day FROM month) = 1),
    CONSTRAINT tax_estimates_amounts CHECK (tax_amount > 0 AND taxable_base >= 0 AND cumulative_before >= 0),
    CONSTRAINT tax_estimates_payment_complete CHECK (
        (payment_entry_id IS NULL AND paid_on IS NULL AND paid_amount IS NULL AND ntpn IS NULL AND paid_at IS NULL)
        OR (payment_entry_id IS NOT NULL AND paid_on IS NOT NULL AND paid_amount > 0 AND ntpn ~ '^[0-9A-Z]{16}$'
            AND paid_at IS NOT NULL)
    )
);

-- +goose Down
DROP TABLE tax_estimates;
DROP TABLE depreciation_lines;
DROP TABLE material_movements;
ALTER TABLE ledger_periods DROP CONSTRAINT ledger_periods_reopen_complete,
    DROP COLUMN reopen_reason, DROP COLUMN reopened_by, DROP COLUMN reopened_at;
DROP TABLE ledger_accounts;

-- +goose Up
CREATE TABLE partnerships (
    id uuid PRIMARY KEY,
    consignor_org_id uuid NOT NULL REFERENCES organizations (id),
    store_org_id uuid NOT NULL REFERENCES organizations (id),
    status text NOT NULL,
    started_at timestamptz NOT NULL,
    ended_at timestamptz,
    created_at timestamptz NOT NULL,
    CONSTRAINT partnerships_status_known CHECK (status IN ('ACTIVE', 'ENDING', 'ENDED', 'ENDED_UNRESOLVED')),
    CONSTRAINT partnerships_distinct_parties CHECK (consignor_org_id <> store_org_id)
);
CREATE UNIQUE INDEX partnerships_one_open_per_pair_key ON partnerships (consignor_org_id, store_org_id)
    WHERE status IN ('ACTIVE', 'ENDING');
CREATE INDEX partnerships_store_idx ON partnerships (store_org_id) WHERE status IN ('ACTIVE', 'ENDING');
CREATE INDEX partnerships_consignor_idx ON partnerships (consignor_org_id) WHERE status IN ('ACTIVE', 'ENDING');

CREATE TABLE agreements (
    id uuid PRIMARY KEY,
    partnership_id uuid NOT NULL REFERENCES partnerships (id),
    version integer NOT NULL,
    status text NOT NULL,
    notice_cutoff_days integer NOT NULL DEFAULT 1,
    notice_cutoff_time integer NOT NULL DEFAULT 1020,
    failed_delivery_fee bigint NOT NULL DEFAULT 10000,
    created_at timestamptz NOT NULL,
    CONSTRAINT agreements_status_known CHECK (status IN ('ACTIVE', 'SUPERSEDED')),
    CONSTRAINT agreements_cutoff_allowed CHECK (
        (notice_cutoff_days = 1 AND notice_cutoff_time BETWEEN 720 AND 1200)
        OR (notice_cutoff_days = 2 AND notice_cutoff_time = 1020)
    ),
    CONSTRAINT agreements_failed_delivery_fee_range CHECK (failed_delivery_fee BETWEEN 0 AND 50000)
);
CREATE UNIQUE INDEX agreements_version_key ON agreements (partnership_id, version);
CREATE UNIQUE INDEX agreements_one_active_key ON agreements (partnership_id) WHERE status = 'ACTIVE';

-- +goose Down
DROP TABLE agreements;
DROP TABLE partnerships;

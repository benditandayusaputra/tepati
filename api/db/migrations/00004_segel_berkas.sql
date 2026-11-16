-- +goose Up
CREATE TABLE seals (
    id uuid PRIMARY KEY,
    chain_type text NOT NULL,
    chain_id uuid NOT NULL,
    seq bigint NOT NULL,
    event_type text NOT NULL,
    entity_type text NOT NULL,
    entity_id uuid NOT NULL,
    entity_number text NOT NULL,
    content_hash bytea NOT NULL,
    actor_user_id uuid,
    actor_org_id uuid,
    occurred_at timestamptz NOT NULL,
    prev_hash bytea NOT NULL,
    entry_hash bytea NOT NULL,
    signature bytea NOT NULL,
    key_id text NOT NULL,
    code text NOT NULL,
    CONSTRAINT seals_chain_type_known CHECK (chain_type IN ('PARTNERSHIP', 'JASTIP_SESSION', 'JASTIP_ORDER', 'LEDGER')),
    CONSTRAINT seals_seq_positive CHECK (seq > 0)
);
CREATE UNIQUE INDEX seals_chain_seq_key ON seals (chain_type, chain_id, seq);
CREATE UNIQUE INDEX seals_code_key ON seals (code);
CREATE INDEX seals_entity_idx ON seals (entity_type, entity_id);

-- +goose StatementBegin
CREATE FUNCTION seals_reject_change() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP = 'DELETE' AND current_setting('tepati.demo_reset', true) = 'on' THEN
        RETURN OLD;
    END IF;
    RAISE EXCEPTION 'seals are append-only' USING ERRCODE = 'restrict_violation';
END
$$;
-- +goose StatementEnd

CREATE TRIGGER seals_append_only
BEFORE UPDATE OR DELETE ON seals
FOR EACH ROW EXECUTE FUNCTION seals_reject_change();

CREATE TABLE files (
    id uuid PRIMARY KEY,
    owner_org_id uuid,
    owner_user_id uuid NOT NULL REFERENCES users (id),
    purpose text NOT NULL,
    visibility text NOT NULL,
    content_type text NOT NULL,
    size_bytes integer NOT NULL,
    storage_key text NOT NULL,
    sha256 bytea NOT NULL,
    dhash bytea,
    source text NOT NULL,
    width integer NOT NULL,
    height integer NOT NULL,
    created_at timestamptz NOT NULL,
    CONSTRAINT files_size_limit CHECK (size_bytes BETWEEN 1 AND 1048576),
    CONSTRAINT files_visibility_known CHECK (visibility IN ('PUBLIC', 'PRIVATE')),
    CONSTRAINT files_source_known CHECK (source IN ('CAMERA', 'GALLERY', 'SYSTEM')),
    CONSTRAINT files_content_type_known CHECK (content_type IN ('image/jpeg', 'image/png', 'application/pdf'))
);
CREATE UNIQUE INDEX files_storage_key_key ON files (storage_key);
CREATE INDEX files_owner_user_idx ON files (owner_user_id, created_at);

CREATE TABLE document_sequences (
    scope_id uuid NOT NULL,
    prefix text NOT NULL,
    period text NOT NULL,
    last_value integer NOT NULL,
    PRIMARY KEY (scope_id, prefix, period),
    CONSTRAINT document_sequences_positive CHECK (last_value > 0)
);

-- +goose Down
DROP TABLE document_sequences;
DROP TABLE files;
DROP TRIGGER seals_append_only ON seals;
DROP FUNCTION seals_reject_change();
DROP TABLE seals;

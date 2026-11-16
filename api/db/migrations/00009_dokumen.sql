-- +goose Up
CREATE TABLE documents (
    id uuid PRIMARY KEY,
    number text NOT NULL,
    kind text NOT NULL,
    template_code text NOT NULL,
    template_version integer NOT NULL,
    ledger_type text NOT NULL,
    ledger_id uuid NOT NULL,
    offerer_org_id uuid NOT NULL REFERENCES organizations (id),
    acceptor_org_id uuid REFERENCES organizations (id),
    offer_canonical text NOT NULL,
    offer_hash bytea NOT NULL,
    acceptance_canonical text,
    acceptance_hash bytea,
    document_hash bytea,
    status text NOT NULL,
    effective_at timestamptz,
    verify_code text NOT NULL,
    pdf_file_id uuid REFERENCES files (id),
    pdf_sha256 bytea,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    CONSTRAINT documents_kind_known CHECK (kind IN (
        'CONSIGNMENT_AGREEMENT', 'CONSIGNMENT_ADDENDUM', 'PARTNERSHIP_TERMINATION', 'JASTIP_SESSION_TERMS',
        'JASTIP_ORDER_AGREEMENT', 'JASTIP_ORDER_CHANGE', 'DISPUTE_RESOLUTION', 'FINANCIAL_STATEMENT'
    )),
    CONSTRAINT documents_status_known CHECK (status IN ('OFFERED', 'EFFECTIVE', 'VOID', 'ENDED', 'EXPIRED')),
    CONSTRAINT documents_ledger_type_known CHECK (ledger_type IN ('PARTNERSHIP', 'JASTIP_SESSION', 'JASTIP_ORDER', 'LEDGER')),
    CONSTRAINT documents_effective_complete CHECK (
        status <> 'EFFECTIVE' OR (document_hash IS NOT NULL AND effective_at IS NOT NULL)
    )
);
CREATE UNIQUE INDEX documents_number_key ON documents (number);
CREATE UNIQUE INDEX documents_verify_code_key ON documents (verify_code);
CREATE INDEX documents_offerer_idx ON documents (offerer_org_id, created_at);
CREATE INDEX documents_acceptor_idx ON documents (acceptor_org_id, created_at);
CREATE INDEX documents_ledger_idx ON documents (ledger_type, ledger_id);

-- +goose StatementBegin
CREATE FUNCTION documents_freeze_offer() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.offer_canonical IS DISTINCT FROM OLD.offer_canonical
        OR NEW.offer_hash IS DISTINCT FROM OLD.offer_hash
        OR NEW.number IS DISTINCT FROM OLD.number
        OR NEW.kind IS DISTINCT FROM OLD.kind THEN
        RAISE EXCEPTION 'offer content is frozen after signing' USING ERRCODE = 'restrict_violation';
    END IF;
    IF OLD.acceptance_canonical IS NOT NULL
        AND NEW.acceptance_canonical IS DISTINCT FROM OLD.acceptance_canonical THEN
        RAISE EXCEPTION 'acceptance is frozen after signing' USING ERRCODE = 'restrict_violation';
    END IF;
    IF OLD.pdf_sha256 IS NOT NULL AND NEW.pdf_sha256 IS DISTINCT FROM OLD.pdf_sha256 THEN
        RAISE EXCEPTION 'official pdf is generated once' USING ERRCODE = 'restrict_violation';
    END IF;
    RETURN NEW;
END
$$;
-- +goose StatementEnd

CREATE TRIGGER documents_offer_frozen
BEFORE UPDATE ON documents
FOR EACH ROW EXECUTE FUNCTION documents_freeze_offer();

CREATE TABLE document_signatures (
    id uuid PRIMARY KEY,
    document_id uuid NOT NULL REFERENCES documents (id),
    part text NOT NULL,
    user_id uuid NOT NULL REFERENCES users (id),
    org_id uuid NOT NULL REFERENCES organizations (id),
    signer_name text NOT NULL,
    signer_title text NOT NULL,
    statement text NOT NULL,
    signed_at timestamptz NOT NULL,
    ip text NOT NULL,
    user_agent text NOT NULL,
    method text NOT NULL,
    seal_id uuid NOT NULL REFERENCES seals (id),
    CONSTRAINT document_signatures_part_known CHECK (part IN ('OFFER', 'ACCEPTANCE', 'PARTY_A', 'PARTY_B')),
    CONSTRAINT document_signatures_method_known CHECK (method IN ('PASSWORD_STEP_UP', 'PASSKEY_STEP_UP'))
);
CREATE UNIQUE INDEX document_signatures_part_key ON document_signatures (document_id, part);

-- +goose Down
DROP TABLE document_signatures;
DROP TRIGGER documents_offer_frozen ON documents;
DROP FUNCTION documents_freeze_offer();
DROP TABLE documents;

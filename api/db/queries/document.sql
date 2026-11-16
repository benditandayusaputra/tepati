-- name: GetOrganizationParty :one
SELECT o.id, o.type, o.name, o.address, o.whatsapp, o.timezone, c.name AS city_name, u.full_name AS owner_name, u.email AS owner_email
FROM organizations o
JOIN cities c ON c.code = o.city_code
JOIN memberships m ON m.organization_id = o.id AND m.role = 'OWNER'
JOIN users u ON u.id = m.user_id
WHERE o.id = @id;

-- name: IsActiveMember :one
SELECT EXISTS (
    SELECT 1 FROM memberships WHERE user_id = @user_id AND organization_id = @organization_id AND is_active
)::boolean;

-- name: GetUserFullName :one
SELECT full_name FROM users WHERE id = @id;

-- name: InsertDocument :exec
INSERT INTO documents (id, number, kind, template_code, template_version, ledger_type, ledger_id, offerer_org_id, acceptor_org_id, offer_canonical, offer_hash, status, verify_code, created_at, updated_at)
VALUES (@id, @number, @kind, @template_code, @template_version, @ledger_type, @ledger_id, @offerer_org_id, @acceptor_org_id, @offer_canonical, @offer_hash, @status, @verify_code, @created_at, @created_at);

-- name: GetDocument :one
SELECT * FROM documents WHERE id = @id;

-- name: GetDocumentByVerifyCode :one
SELECT * FROM documents WHERE verify_code = @verify_code;

-- name: MarkDocumentEffective :exec
UPDATE documents
SET acceptance_canonical = @acceptance_canonical, acceptance_hash = @acceptance_hash, document_hash = @document_hash,
    status = 'EFFECTIVE', effective_at = @effective_at, updated_at = @effective_at
WHERE id = @id AND status = 'OFFERED';

-- name: SetDocumentPDF :exec
UPDATE documents SET pdf_file_id = @pdf_file_id, pdf_sha256 = @pdf_sha256, updated_at = @updated_at WHERE id = @id;

-- name: InsertSignature :exec
INSERT INTO document_signatures (id, document_id, part, user_id, org_id, signer_name, signer_title, statement, signed_at, ip, user_agent, method, seal_id)
VALUES (@id, @document_id, @part, @user_id, @org_id, @signer_name, @signer_title, @statement, @signed_at, @ip, @user_agent, @method, @seal_id);

-- name: ListSignatures :many
SELECT s.*, o.name AS org_name, o.timezone AS org_timezone
FROM document_signatures s JOIN organizations o ON o.id = s.org_id
WHERE s.document_id = @document_id
ORDER BY s.signed_at;

-- name: ListDocumentsOfUser :many
SELECT d.* FROM documents d
WHERE EXISTS (
    SELECT 1 FROM memberships m
    WHERE m.user_id = @user_id AND m.is_active AND m.organization_id IN (d.offerer_org_id, d.acceptor_org_id)
)
ORDER BY d.created_at DESC
LIMIT 100;

-- name: GetOrganizationName :one
SELECT name FROM organizations WHERE id = @id;

-- name: GetFileStorageKey :one
SELECT storage_key FROM files WHERE id = @id;

-- name: MarkDocumentVoid :execrows
UPDATE documents SET status = 'VOID', updated_at = @updated_at WHERE id = @id AND status = 'OFFERED';

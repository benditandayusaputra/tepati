-- name: GetOwnedOrganization :one
SELECT o.id, o.type, o.name, o.timezone FROM organizations o
JOIN memberships m ON m.organization_id = o.id
WHERE m.user_id = @user_id AND m.role = 'OWNER' AND m.is_active;

-- name: GetOrganization :one
SELECT id, type, name, timezone FROM organizations WHERE id = @id AND status = 'ACTIVE';

-- name: GetIdentity :one
SELECT o.name, o.address, o.whatsapp, u.full_name, u.email FROM organizations o
JOIN memberships m ON m.organization_id = o.id AND m.role = 'OWNER' AND m.is_active
JOIN users u ON u.id = m.user_id
WHERE o.id = @id;

-- name: CountNewProposalsSince :one
SELECT count(*) FROM proposals WHERE from_org_id = @from_org_id AND kind = 'NEW' AND created_at >= @since;

-- name: HasRecentDecline :one
SELECT EXISTS (
    SELECT 1 FROM proposals
    WHERE consignor_org_id = @consignor_org_id AND store_org_id = @store_org_id AND status = 'DECLINED'
        AND decided_at > @since AND awaiting_org_id <> @initiator_org_id
);

-- name: HasOpenPartnership :one
SELECT EXISTS (
    SELECT 1 FROM partnerships
    WHERE consignor_org_id = @consignor_org_id AND store_org_id = @store_org_id AND status IN ('ACTIVE', 'ENDING')
);

-- name: GetActivePartnership :one
SELECT p.id, p.status, a.id AS agreement_id, a.version FROM partnerships p
JOIN agreements a ON a.partnership_id = p.id AND a.status = 'ACTIVE'
WHERE p.consignor_org_id = @consignor_org_id AND p.store_org_id = @store_org_id AND p.status = 'ACTIVE';

-- name: ListProductsByID :many
SELECT id, name, sku, unit, shelf_life_days FROM products
WHERE consignor_org_id = @consignor_org_id AND id = ANY(@ids::uuid[]) AND NOT is_archived;

-- name: InsertProposal :exec
INSERT INTO proposals (
    id, number, kind, consignor_org_id, store_org_id, from_org_id, awaiting_org_id, partnership_id, ledger_id,
    status, current_revision_no, expires_at, created_at, updated_at
) VALUES (
    @id, @number, @kind, @consignor_org_id, @store_org_id, @from_org_id, @awaiting_org_id, @partnership_id, @ledger_id,
    'OPEN', 1, @expires_at, @created_at, @created_at
);

-- name: InsertRevision :exec
INSERT INTO proposal_revisions (
    id, proposal_id, revision_no, author_org_id, author_user_id, settlement_schedule, settlement_cutoff_minute, payment_term_days,
    count_rhythm, standing_weekdays, standing_window_start, standing_window_end, notice_cutoff_days, notice_cutoff_time,
    failed_delivery_fee, note, message, author_identity, target_identity, offer_document_id, created_at
) VALUES (
    @id, @proposal_id, @revision_no, @author_org_id, @author_user_id, @settlement_schedule, @settlement_cutoff_minute,
    @payment_term_days, @count_rhythm, @standing_weekdays, @standing_window_start, @standing_window_end, @notice_cutoff_days, @notice_cutoff_time,
    @failed_delivery_fee, @note, @message, @author_identity, @target_identity, @offer_document_id, @created_at
);

-- name: InsertProposalItem :exec
INSERT INTO proposal_items (id, revision_id, product_id, pricing_model, retail_price, deposit_price, commission_bps)
VALUES (@id, @revision_id, @product_id, @pricing_model, @retail_price, @deposit_price, @commission_bps);

-- name: LockProposal :one
SELECT * FROM proposals WHERE id = @id FOR UPDATE;

-- name: GetProposal :one
SELECT p.*, c.name AS consignor_name, s.name AS store_name, s.timezone AS store_timezone FROM proposals p
JOIN organizations c ON c.id = p.consignor_org_id
JOIN organizations s ON s.id = p.store_org_id
WHERE p.id = @id AND @org_id::uuid IN (p.consignor_org_id, p.store_org_id);

-- name: ListRevisions :many
SELECT * FROM proposal_revisions WHERE proposal_id = @proposal_id ORDER BY revision_no;

-- name: ListRevisionItems :many
SELECT i.*, pr.name AS product_name, pr.sku, pr.unit, pr.shelf_life_days FROM proposal_items i
JOIN products pr ON pr.id = i.product_id
WHERE i.revision_id = ANY(@revision_ids::uuid[])
ORDER BY pr.name;

-- name: UpdateProposalTurn :exec
UPDATE proposals SET from_org_id = @from_org_id, awaiting_org_id = @awaiting_org_id,
    current_revision_no = @current_revision_no, expires_at = @expires_at, updated_at = @updated_at
WHERE id = @id;

-- name: DecideProposal :exec
UPDATE proposals SET status = @status, decision_reason = @decision_reason, decided_at = @decided_at,
    partnership_id = COALESCE(sqlc.narg(partnership_id)::uuid, partnership_id), updated_at = @decided_at
WHERE id = @id;

-- name: ListProposalsForOrg :many
SELECT p.id, p.number, p.kind, p.status, p.consignor_org_id, p.store_org_id, p.awaiting_org_id, p.expires_at,
    p.current_revision_no, p.updated_at, c.name AS consignor_name, s.name AS store_name,
    first.author_org_id AS initiator_org_id
FROM proposals p
JOIN organizations c ON c.id = p.consignor_org_id
JOIN organizations s ON s.id = p.store_org_id
JOIN proposal_revisions first ON first.proposal_id = p.id AND first.revision_no = 1
WHERE @org_id::uuid IN (p.consignor_org_id, p.store_org_id)
ORDER BY (p.status = 'OPEN') DESC, p.updated_at DESC
LIMIT 100;

-- name: InsertPartnership :exec
INSERT INTO partnerships (id, consignor_org_id, store_org_id, status, started_at, agreement_document_id, created_at)
VALUES (@id, @consignor_org_id, @store_org_id, 'ACTIVE', @started_at, @agreement_document_id, @started_at);

-- name: SupersedeAgreement :exec
UPDATE agreements SET status = 'SUPERSEDED' WHERE id = @id AND status = 'ACTIVE';

-- name: InsertAgreement :exec
INSERT INTO agreements (
    id, partnership_id, version, status, notice_cutoff_days, notice_cutoff_time, failed_delivery_fee, source_document_id,
    settlement_schedule, settlement_cutoff_minute, payment_term_days, count_rhythm, standing_weekdays, standing_window_start,
    standing_window_end, note, created_at
) VALUES (
    @id, @partnership_id, @version, 'ACTIVE', @notice_cutoff_days, @notice_cutoff_time, @failed_delivery_fee,
    @source_document_id, @settlement_schedule, @settlement_cutoff_minute, @payment_term_days, @count_rhythm, @standing_weekdays,
    @standing_window_start, @standing_window_end, @note, @created_at
);

-- name: InsertAgreementItem :exec
INSERT INTO agreement_items (id, agreement_id, product_id, pricing_model, retail_price, deposit_price, commission_bps)
VALUES (@id, @agreement_id, @product_id, @pricing_model, @retail_price, @deposit_price, @commission_bps);

-- name: ListAgreementItems :many
SELECT * FROM agreement_items WHERE agreement_id = @agreement_id;

-- name: InsertAgreementItemCopy :exec
INSERT INTO agreement_items (id, agreement_id, product_id, pricing_model, retail_price, deposit_price, commission_bps, is_discontinued)
VALUES (@id, @agreement_id, @product_id, @pricing_model, @retail_price, @deposit_price, @commission_bps, @is_discontinued);

-- name: GetActiveAgreement :one
SELECT * FROM agreements WHERE partnership_id = @partnership_id AND status = 'ACTIVE';

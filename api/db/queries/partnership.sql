-- name: GetOwnedOrganization :one
SELECT o.id, o.type, o.name, o.timezone FROM organizations o
JOIN memberships m ON m.organization_id = o.id
WHERE m.user_id = @user_id AND m.role = 'OWNER' AND m.is_active;

-- name: ListPartnerships :many
SELECT p.id, p.status, p.started_at, p.show_on_public, p.ending_effective_on, p.consignor_org_id, p.store_org_id,
    c.name AS consignor_name, s.name AS store_name, s.timezone AS store_timezone,
    COALESCE(c.logo_file_id, (SELECT op.file_id FROM org_photos op WHERE op.organization_id = c.id ORDER BY op.position LIMIT 1)) AS consignor_image_file_id,
    COALESCE(s.logo_file_id, (SELECT op.file_id FROM org_photos op WHERE op.organization_id = s.id ORDER BY op.position LIMIT 1)) AS store_image_file_id,
    COALESCE((SELECT sum(sm.qty) FROM stock_movements sm WHERE sm.partnership_id = p.id), 0)::bigint AS stock_units,
    COALESCE((
        SELECT sum(st.amount_due - st.paid_total) FROM settlements st
        WHERE st.partnership_id = p.id AND st.status IN ('ISSUED', 'PARTIALLY_PAID', 'DISPUTED')
    ), 0)::bigint AS unpaid_amount,
    COALESCE((SELECT sum(pc.amount) FROM partnership_credits pc WHERE pc.partnership_id = p.id), 0)::bigint AS credit_balance,
    (SELECT count(*) FROM disputes d
        WHERE d.partnership_id = p.id AND d.status IN ('OPEN', 'COUNTERED', 'ESCALATED'))::bigint AS open_disputes
FROM partnerships p
JOIN organizations c ON c.id = p.consignor_org_id
JOIN organizations s ON s.id = p.store_org_id
WHERE @org_id::uuid IN (p.consignor_org_id, p.store_org_id)
ORDER BY (p.status IN ('ACTIVE', 'ENDING')) DESC, p.started_at DESC;

-- name: LockPartnership :one
SELECT p.id, p.status, p.consignor_org_id, p.store_org_id, p.ending_requested_by, s.timezone AS store_timezone
FROM partnerships p
JOIN organizations s ON s.id = p.store_org_id
WHERE p.id = @id AND @org_id::uuid IN (p.consignor_org_id, p.store_org_id)
FOR UPDATE OF p;

-- name: ListAgreementVersions :many
SELECT a.id, a.version, a.status, a.created_at, a.settlement_schedule, a.settlement_cutoff_minute, a.payment_term_days,
    a.count_rhythm,
    a.standing_weekdays, a.standing_window_start, a.standing_window_end, a.notice_cutoff_days, a.notice_cutoff_time,
    a.failed_delivery_fee, a.note, d.id AS document_id, d.number AS document_number
FROM agreements a
LEFT JOIN documents d ON d.id = a.source_document_id
WHERE a.partnership_id = @partnership_id
ORDER BY a.version DESC;

-- name: ListAgreementLines :many
SELECT ai.agreement_id, ai.product_id, ai.pricing_model, ai.retail_price, ai.deposit_price, ai.commission_bps,
    ai.is_discontinued, pr.name AS product_name, pr.sku, pr.unit
FROM agreement_items ai
JOIN products pr ON pr.id = ai.product_id
WHERE ai.agreement_id = ANY(@agreement_ids::uuid[])
ORDER BY pr.name;

-- name: ListLedgerDocuments :many
SELECT id, number, kind, status, effective_at, created_at FROM documents
WHERE ledger_type = 'PARTNERSHIP' AND ledger_id = @ledger_id
ORDER BY created_at DESC;

-- name: SetShowOnPublic :exec
UPDATE partnerships SET show_on_public = @show_on_public WHERE id = @id;

-- name: RequestEnding :exec
UPDATE partnerships SET status = 'ENDING', ending_requested_by = @requested_by, ending_requested_at = @requested_at,
    ending_effective_on = @effective_on, end_reason = @reason
WHERE id = @id AND status = 'ACTIVE';

-- name: WithdrawEnding :exec
UPDATE partnerships SET status = 'ACTIVE', ending_requested_by = NULL, ending_requested_at = NULL,
    ending_effective_on = NULL, end_reason = ''
WHERE id = @id AND status = 'ENDING';

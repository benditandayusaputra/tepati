-- name: GetOwnedOrganization :one
SELECT o.id, o.type, o.name FROM organizations o
JOIN memberships m ON m.organization_id = o.id
WHERE m.user_id = @user_id AND m.role = 'OWNER' AND m.is_active;

-- name: LockPartnership :one
SELECT p.id, p.consignor_org_id, p.store_org_id, c.name AS consignor_name, s.name AS store_name, s.timezone AS store_timezone,
    a.settlement_schedule, a.payment_term_days
FROM partnerships p
JOIN organizations c ON c.id = p.consignor_org_id
JOIN organizations s ON s.id = p.store_org_id
JOIN agreements a ON a.partnership_id = p.id AND a.status = 'ACTIVE'
WHERE p.id = @id
FOR UPDATE OF p;

-- name: ListPeriodicPartnerships :many
SELECT p.id FROM partnerships p
JOIN organizations s ON s.id = p.store_org_id
JOIN agreements a ON a.partnership_id = p.id AND a.status = 'ACTIVE'
WHERE p.status IN ('ACTIVE', 'ENDING') AND s.timezone = @timezone AND a.settlement_schedule IN ('WEEKLY', 'MONTHLY')
ORDER BY p.id;

-- name: ListUnsettledAllocations :many
SELECT id, gross_amount, store_share_amount, consignor_share_amount, occurred_at FROM sale_allocations
WHERE partnership_id = @partnership_id AND settlement_id IS NULL AND held_by_dispute_id IS NULL
    AND occurred_at >= @period_from AND occurred_at < @period_until
ORDER BY occurred_at, id
FOR UPDATE;

-- name: LinkAllocations :exec
UPDATE sale_allocations SET settlement_id = @settlement_id WHERE id = ANY(@ids::uuid[]);

-- name: CreditBalance :one
SELECT COALESCE(sum(amount), 0)::bigint FROM partnership_credits WHERE partnership_id = @partnership_id;

-- name: InsertCredit :exec
INSERT INTO partnership_credits (id, partnership_id, kind, amount, source_id, created_at)
VALUES (@id, @partnership_id, @kind, @amount, @source_id, @created_at);

-- name: InsertSettlement :exec
INSERT INTO settlements (
    id, number, partnership_id, consignor_org_id, kind, schedule, period_start, period_end, status, gross_amount,
    store_share_amount, consignor_share_amount, credit_applied, charges_total, amount_due, due_date, issued_at, created_at, updated_at
) VALUES (
    @id, @number, @partnership_id, @consignor_org_id, 'REGULAR', @schedule, @period_start, @period_end, 'ISSUED', @gross_amount,
    @store_share_amount, @consignor_share_amount, @credit_applied, @charges_total, @amount_due, @due_date, @issued_at, @issued_at, @issued_at
);

-- name: GetSettlement :one
SELECT st.*, p.store_org_id, c.name AS consignor_name, s.name AS store_name, s.timezone AS store_timezone
FROM settlements st
JOIN partnerships p ON p.id = st.partnership_id
JOIN organizations c ON c.id = p.consignor_org_id
JOIN organizations s ON s.id = p.store_org_id
WHERE st.id = @id AND @org_id::uuid IN (p.consignor_org_id, p.store_org_id);

-- name: LockSettlement :one
SELECT * FROM settlements WHERE id = @id FOR UPDATE;

-- name: SettlementLines :many
SELECT pr.id AS product_id, pr.name AS product_name, di.pricing_model, di.retail_price, di.deposit_price, di.commission_bps,
    sum(sa.qty)::bigint AS qty, sum(sa.gross_amount)::bigint AS gross_amount,
    sum(sa.store_share_amount)::bigint AS store_amount, sum(sa.consignor_share_amount)::bigint AS consignor_amount
FROM sale_allocations sa
JOIN drop_items di ON di.id = sa.drop_item_id
JOIN products pr ON pr.id = di.product_id
WHERE sa.settlement_id = @settlement_id
GROUP BY pr.id, pr.name, di.pricing_model, di.retail_price, di.deposit_price, di.commission_bps
ORDER BY pr.name;

-- name: SettlementCounts :many
SELECT DISTINCT c.id, c.number, c.occurred_at FROM sale_allocations sa
JOIN count_lines cl ON cl.id = sa.count_line_id
JOIN counts c ON c.id = cl.count_id
WHERE sa.settlement_id = @settlement_id
ORDER BY c.occurred_at;

-- name: ListPayments :many
SELECT * FROM payments WHERE settlement_id = @settlement_id ORDER BY created_at;

-- name: FindPaymentByIdempotency :one
SELECT id FROM payments WHERE settlement_id = @settlement_id AND idempotency_key = @idempotency_key;

-- name: InsertPayment :exec
INSERT INTO payments (
    id, settlement_id, partnership_id, amount, method, paid_on, proof_file_id, status, confirm_method, recorded_by,
    recorder_side, reviewed_by, reviewed_at, idempotency_key, created_at
) VALUES (
    @id, @settlement_id, @partnership_id, @amount, @method, @paid_on, @proof_file_id, @status, @confirm_method, @recorded_by,
    @recorder_side, @reviewed_by, @reviewed_at, @idempotency_key, @created_at
);

-- name: LockPayment :one
SELECT * FROM payments WHERE id = @id FOR UPDATE;

-- name: ReviewPayment :exec
UPDATE payments SET status = @status, confirm_method = @confirm_method, rejection_reason = @rejection_reason,
    rejection_note = @rejection_note, reviewed_by = @reviewed_by, reviewed_at = @reviewed_at
WHERE id = @id;

-- name: UpdateSettlementPaid :exec
UPDATE settlements SET paid_total = @paid_total, status = @status, paid_at = @paid_at, updated_at = @updated_at WHERE id = @id;

-- name: InsertAdjustment :exec
INSERT INTO settlement_adjustments (id, settlement_id, kind, amount, by_user, created_at)
VALUES (@id, @settlement_id, @kind, @amount, @by_user, @created_at);

-- name: ListSettlements :many
SELECT st.id, st.number, st.status, st.amount_due, st.paid_total, st.due_date, st.issued_at, st.partnership_id,
    p.store_org_id, c.name AS consignor_name, s.name AS store_name, s.timezone AS store_timezone
FROM settlements st
JOIN partnerships p ON p.id = st.partnership_id
JOIN organizations c ON c.id = p.consignor_org_id
JOIN organizations s ON s.id = p.store_org_id
WHERE @org_id::uuid IN (p.consignor_org_id, p.store_org_id)
    AND (sqlc.narg(partnership_id)::uuid IS NULL OR st.partnership_id = sqlc.narg(partnership_id)::uuid)
ORDER BY st.issued_at DESC
LIMIT 100;

-- name: ListPaymentMethods :many
SELECT method, bank_name, account_holder, cooling_until FROM payment_methods
WHERE organization_id = @organization_id AND is_active
ORDER BY method;

-- name: IsPaymentProof :one
SELECT EXISTS (SELECT 1 FROM files WHERE id = @id AND owner_user_id = @owner_user_id AND purpose = 'PAYMENT_PROOF');

-- name: GetPaymentSettlement :one
SELECT settlement_id FROM payments WHERE id = @id;

-- name: GetSettlementPartnership :one
SELECT partnership_id FROM settlements WHERE id = @id;

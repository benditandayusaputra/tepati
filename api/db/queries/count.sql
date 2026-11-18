-- name: GetOwnedOrganization :one
SELECT o.id, o.type, o.name FROM organizations o
JOIN memberships m ON m.organization_id = o.id
WHERE m.user_id = @user_id AND m.role = 'OWNER' AND m.is_active;

-- name: LockPartnership :one
SELECT p.id, p.status, p.consignor_org_id, p.store_org_id, c.name AS consignor_name, s.name AS store_name,
    s.timezone AS store_timezone, a.id AS agreement_id, a.settlement_schedule
FROM partnerships p
JOIN organizations c ON c.id = p.consignor_org_id
JOIN organizations s ON s.id = p.store_org_id
JOIN agreements a ON a.partnership_id = p.id AND a.status = 'ACTIVE'
WHERE p.id = @id AND @org_id::uuid IN (p.consignor_org_id, p.store_org_id)
FOR UPDATE OF p;

-- name: CountPendingWaybills :one
SELECT count(*) FROM drops WHERE partnership_id = @partnership_id AND status IN ('IN_TRANSIT', 'ARRIVED');

-- name: LockBatches :many
SELECT di.id, di.product_id, di.expiry_date, di.stocked_at, di.pricing_model, di.retail_price, di.deposit_price,
    di.commission_bps, pr.name AS product_name, pr.sku, pr.unit,
    (SELECT COALESCE(sum(sm.qty), 0) FROM stock_movements sm WHERE sm.drop_item_id = di.id)::bigint AS remaining
FROM drop_items di
JOIN drops d ON d.id = di.drop_id
JOIN products pr ON pr.id = di.product_id
WHERE d.partnership_id = @partnership_id AND di.stocked_at IS NOT NULL
ORDER BY di.id
FOR UPDATE OF di;

-- name: ListBatches :many
SELECT di.id, di.product_id, di.expiry_date, di.stocked_at, di.pricing_model, di.retail_price, di.deposit_price,
    di.commission_bps, pr.name AS product_name, pr.sku, pr.unit,
    (SELECT COALESCE(sum(sm.qty), 0) FROM stock_movements sm WHERE sm.drop_item_id = di.id)::bigint AS remaining
FROM drop_items di
JOIN drops d ON d.id = di.drop_id
JOIN products pr ON pr.id = di.product_id
WHERE d.partnership_id = @partnership_id AND di.stocked_at IS NOT NULL
ORDER BY di.id;

-- name: LastDocumentAt :one
SELECT occurred_at FROM (
    SELECT d.occurred_at FROM drops d WHERE d.partnership_id = @partnership_id::uuid AND d.status <> 'CANCELLED'
    UNION ALL
    SELECT c.occurred_at FROM counts c WHERE c.partnership_id = @partnership_id::uuid
) documents
ORDER BY occurred_at DESC
LIMIT 1;

-- name: FindCountByIdempotency :one
SELECT id FROM counts WHERE recorder_org_id = @recorder_org_id AND idempotency_key = @idempotency_key;

-- name: InsertCount :exec
INSERT INTO counts (
    id, number, partnership_id, agreement_id, store_org_id, recorder_side, recorder_org_id, status, note_kind,
    occurred_at, received_at, recorded_by, idempotency_key, created_at, updated_at
) VALUES (
    @id, @number, @partnership_id, @agreement_id, @store_org_id, @recorder_side, @recorder_org_id, 'RECORDED', @note_kind,
    @occurred_at, @received_at, @recorded_by, @idempotency_key, @received_at, @received_at
);

-- name: InsertCountLine :exec
INSERT INTO count_lines (id, count_id, product_id, recorded_qty, remaining_qty, returned_qty, sold_qty, return_reason, return_note)
VALUES (@id, @count_id, @product_id, @recorded_qty, @remaining_qty, @returned_qty, @sold_qty, @return_reason, @return_note);

-- name: InsertSaleAllocation :exec
INSERT INTO sale_allocations (
    id, partnership_id, count_line_id, drop_item_id, qty, gross_amount, store_share_amount, consignor_share_amount,
    occurred_at, store_fault
) VALUES (
    @id, @partnership_id, @count_line_id, @drop_item_id, @qty, @gross_amount, @store_share_amount, @consignor_share_amount,
    @occurred_at, @store_fault
);

-- name: InsertReturnAllocation :exec
INSERT INTO return_allocations (id, count_line_id, drop_item_id, qty, reason)
VALUES (@id, @count_line_id, @drop_item_id, @qty, @reason);

-- name: InsertStockMovement :exec
INSERT INTO stock_movements (id, partnership_id, product_id, drop_item_id, type, qty, occurred_at, source_type, source_id, source_number, created_at)
VALUES (@id, @partnership_id, @product_id, @drop_item_id, @type, @qty, @occurred_at, 'COUNT', @source_id, @source_number, @created_at);

-- name: GetCountOwners :one
SELECT partnership_id, store_org_id FROM counts WHERE id = @id;

-- name: LockCount :one
SELECT * FROM counts WHERE id = @id FOR UPDATE;

-- name: GetCount :one
SELECT c.*, p.consignor_org_id, co.name AS consignor_name, s.name AS store_name, s.timezone AS store_timezone
FROM counts c
JOIN partnerships p ON p.id = c.partnership_id
JOIN organizations co ON co.id = p.consignor_org_id
JOIN organizations s ON s.id = p.store_org_id
WHERE c.id = @id AND @org_id::uuid IN (p.consignor_org_id, p.store_org_id);

-- name: ListCountLines :many
SELECT cl.*, pr.name AS product_name, pr.sku, pr.unit,
    COALESCE((SELECT sum(sa.gross_amount) FROM sale_allocations sa WHERE sa.count_line_id = cl.id), 0)::bigint AS gross_amount,
    COALESCE((SELECT sum(sa.store_share_amount) FROM sale_allocations sa WHERE sa.count_line_id = cl.id), 0)::bigint AS store_amount,
    COALESCE((SELECT sum(sa.consignor_share_amount) FROM sale_allocations sa WHERE sa.count_line_id = cl.id), 0)::bigint AS consignor_amount
FROM count_lines cl
JOIN products pr ON pr.id = cl.product_id
WHERE cl.count_id = @count_id
ORDER BY pr.name;

-- name: CountSettlement :one
SELECT st.id, st.number,
    EXISTS (SELECT 1 FROM payments pay WHERE pay.settlement_id = st.id AND pay.status = 'CONFIRMED') AS has_confirmed_payment
FROM settlements st
WHERE st.id IN (
    SELECT sa.settlement_id FROM sale_allocations sa JOIN count_lines cl ON cl.id = sa.count_line_id WHERE cl.count_id = @count_id
) AND st.status NOT IN ('REPLACED', 'VOID')
ORDER BY st.issued_at
LIMIT 1;

-- name: UpdateCountStatus :exec
UPDATE counts SET status = @status, confirmed_by = COALESCE(sqlc.narg(confirmed_by)::uuid, confirmed_by),
    confirmed_at = COALESCE(sqlc.narg(confirmed_at)::timestamptz, confirmed_at),
    confirm_method = COALESCE(sqlc.narg(confirm_method)::text, confirm_method), updated_at = @updated_at
WHERE id = @id;

-- name: HoldCountAllocations :many
UPDATE sale_allocations SET held_by_dispute_id = @dispute_id
WHERE count_line_id IN (SELECT id FROM count_lines WHERE count_id = @count_id)
RETURNING settlement_id;

-- name: ReleaseHeldAllocations :many
UPDATE sale_allocations SET held_by_dispute_id = NULL WHERE held_by_dispute_id = @dispute_id RETURNING id;

-- name: ListLineReturns :many
SELECT ra.drop_item_id, ra.qty, di.product_id, di.pricing_model, di.retail_price, di.deposit_price, di.commission_bps
FROM return_allocations ra
JOIN drop_items di ON di.id = ra.drop_item_id
WHERE ra.count_line_id = @count_line_id AND ra.qty > 0
ORDER BY ra.id;

-- name: ListLineSales :many
SELECT sa.drop_item_id, sa.qty, di.product_id, di.pricing_model, di.retail_price, di.deposit_price, di.commission_bps
FROM sale_allocations sa
JOIN drop_items di ON di.id = sa.drop_item_id
WHERE sa.count_line_id = @count_line_id AND sa.kind = 'SALE' AND NOT sa.store_fault
ORDER BY sa.id DESC;

-- name: InsertCorrectionAllocation :exec
INSERT INTO sale_allocations (
    id, partnership_id, count_line_id, drop_item_id, kind, qty, gross_amount, store_share_amount, consignor_share_amount,
    occurred_at, store_fault, dispute_id
) VALUES (
    @id, @partnership_id, @count_line_id, @drop_item_id, 'CORRECTION', @qty, @gross_amount, @store_share_amount,
    @consignor_share_amount, @occurred_at, @store_fault, @dispute_id
);

-- name: InsertReturnCorrection :exec
INSERT INTO return_allocations (id, count_line_id, drop_item_id, qty, reason, dispute_id)
VALUES (@id, @count_line_id, @drop_item_id, @qty, @reason, @dispute_id);

-- name: InsertCorrectionMovement :exec
INSERT INTO stock_movements (id, partnership_id, product_id, drop_item_id, type, qty, occurred_at, source_type, source_id, source_number, created_at)
VALUES (@id, @partnership_id, @product_id, @drop_item_id, @type, @qty, @occurred_at, 'CORRECTION', @source_id, @source_number, @created_at);

-- name: ListCounts :many
SELECT c.id, c.number, c.status, c.recorder_side, c.occurred_at, c.partnership_id, co.name AS consignor_name, s.name AS store_name,
    p.consignor_org_id, s.timezone AS store_timezone,
    COALESCE((SELECT sum(cl.sold_qty) FROM count_lines cl WHERE cl.count_id = c.id), 0)::bigint AS sold_qty
FROM counts c
JOIN partnerships p ON p.id = c.partnership_id
JOIN organizations co ON co.id = p.consignor_org_id
JOIN organizations s ON s.id = p.store_org_id
WHERE @org_id::uuid IN (p.consignor_org_id, p.store_org_id)
    AND (sqlc.narg(partnership_id)::uuid IS NULL OR c.partnership_id = sqlc.narg(partnership_id)::uuid)
    AND (@status::text = '' OR c.status = @status::text)
    AND (@query::text = '' OR c.number ILIKE '%' || @query::text || '%'
        OR (CASE WHEN p.consignor_org_id = @org_id::uuid THEN s.name ELSE co.name END) ILIKE '%' || @query::text || '%')
    AND (sqlc.narg(from_date)::date IS NULL OR (c.occurred_at AT TIME ZONE s.timezone)::date >= sqlc.narg(from_date)::date)
    AND (sqlc.narg(to_date)::date IS NULL OR (c.occurred_at AT TIME ZONE s.timezone)::date <= sqlc.narg(to_date)::date)
    AND (sqlc.narg(after_at)::timestamptz IS NULL
        OR (c.occurred_at, c.id) < (sqlc.narg(after_at)::timestamptz, sqlc.narg(after_id)::uuid))
ORDER BY c.occurred_at DESC, c.id DESC
LIMIT @row_limit;

-- name: StoreFaultClosures :many
SELECT DISTINCT di.product_id, sc.number FROM drop_items di
JOIN drops d ON d.id = di.drop_id
JOIN products pr ON pr.id = di.product_id
JOIN organizations s ON s.id = d.store_org_id
JOIN store_closures sc ON sc.organization_id = d.store_org_id AND sc.cancelled_at IS NULL AND sc.pickup_until IS NULL
JOIN closure_partnership_status cps ON cps.closure_id = sc.id AND cps.partnership_id = d.partnership_id
WHERE d.partnership_id = @partnership_id AND pr.is_perishable AND di.expiry_date IS NOT NULL
    AND sc.kind <> 'FORCE_MAJEURE' AND cps.timeliness IN ('LATE', 'AFTER_START', 'NONE')
    AND NOT EXISTS (SELECT 1 FROM store_closures newer WHERE newer.supersedes_id = sc.id)
    AND di.expiry_date BETWEEN (sc.starts_at AT TIME ZONE s.timezone)::date AND (sc.ends_at AT TIME ZONE s.timezone)::date;

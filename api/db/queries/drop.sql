-- name: GetOwnedOrganization :one
SELECT o.id, o.type, o.name FROM organizations o
JOIN memberships m ON m.organization_id = o.id
WHERE m.user_id = @user_id AND m.role = 'OWNER' AND m.is_active;

-- name: LockPartnership :one
SELECT p.id, p.status, p.consignor_org_id, p.store_org_id, c.name AS consignor_name, s.name AS store_name,
    s.timezone AS store_timezone, (s.location IS NOT NULL)::boolean AS has_store_location,
    COALESCE(ST_Y(s.location::geometry), 0)::float8 AS store_latitude, COALESCE(ST_X(s.location::geometry), 0)::float8 AS store_longitude,
    a.id AS agreement_id, a.version AS agreement_version
FROM partnerships p
JOIN organizations c ON c.id = p.consignor_org_id
JOIN organizations s ON s.id = p.store_org_id
JOIN agreements a ON a.partnership_id = p.id AND a.status = 'ACTIVE'
WHERE p.id = @id AND @org_id::uuid IN (p.consignor_org_id, p.store_org_id)
FOR UPDATE OF p;

-- name: ListAgreementTerms :many
SELECT ai.id AS agreement_item_id, ai.product_id, ai.pricing_model, ai.retail_price, ai.deposit_price, ai.commission_bps,
    ai.is_discontinued, pr.name AS product_name, pr.sku, pr.unit, pr.shelf_life_days
FROM agreement_items ai
JOIN products pr ON pr.id = ai.product_id
WHERE ai.agreement_id = @agreement_id
ORDER BY pr.name;

-- name: LastCountAt :one
SELECT occurred_at FROM counts WHERE partnership_id = @partnership_id ORDER BY occurred_at DESC LIMIT 1;

-- name: FindDropByIdempotency :one
SELECT id FROM drops WHERE recorder_org_id = @recorder_org_id AND idempotency_key = @idempotency_key;

-- name: ListFiles :many
SELECT id, source, owner_user_id, purpose FROM files WHERE id = ANY(@ids::uuid[]);

-- name: InsertDrop :exec
INSERT INTO drops (
    id, number, partnership_id, agreement_id, store_org_id, recorder_side, recorder_org_id, status, delivery_method,
    courier_name, courier_service, courier_ref, dispatched_at, occurred_at, received_at, recorded_by, idempotency_key,
    created_at, updated_at
) VALUES (
    @id, @number, @partnership_id, @agreement_id, @store_org_id, @recorder_side, @recorder_org_id, @status, @delivery_method,
    @courier_name, @courier_service, @courier_ref, @dispatched_at, @occurred_at, @received_at, @recorded_by, @idempotency_key,
    @received_at, @received_at
);

-- name: InsertDropItem :exec
INSERT INTO drop_items (
    id, drop_id, product_id, agreement_item_id, expiry_date, qty_declared, qty_received, condition, pricing_model,
    retail_price, deposit_price, commission_bps, stocked_at
) VALUES (
    @id, @drop_id, @product_id, @agreement_item_id, @expiry_date, @qty_declared, @qty_received, @condition, @pricing_model,
    @retail_price, @deposit_price, @commission_bps, @stocked_at
);

-- name: InsertStockMovement :exec
INSERT INTO stock_movements (id, partnership_id, product_id, drop_item_id, type, qty, occurred_at, source_type, source_id, source_number, created_at)
VALUES (@id, @partnership_id, @product_id, @drop_item_id, @type, @qty, @occurred_at, @source_type, @source_id, @source_number, @created_at);

-- name: InsertDropEvent :exec
INSERT INTO drop_events (id, drop_id, kind, at, by_user, payload, seal_id)
VALUES (@id, @drop_id, @kind, @at, @by_user, @payload, @seal_id);

-- name: InsertDropEvidence :exec
INSERT INTO drop_evidence (id, drop_id, stage, file_id, received_at, distance_bucket, by_user)
VALUES (@id, @drop_id, @stage, @file_id, @received_at, @distance_bucket, @by_user);

-- name: LockDrop :one
SELECT * FROM drops WHERE id = @id FOR UPDATE;

-- name: GetDrop :one
SELECT d.*, p.consignor_org_id, c.name AS consignor_name, s.name AS store_name, s.timezone AS store_timezone,
    COALESCE(cu.full_name, '')::text AS confirmed_by_name
FROM drops d
JOIN partnerships p ON p.id = d.partnership_id
JOIN organizations c ON c.id = p.consignor_org_id
JOIN organizations s ON s.id = p.store_org_id
LEFT JOIN users cu ON cu.id = d.confirmed_by
WHERE d.id = @id AND @org_id::uuid IN (p.consignor_org_id, p.store_org_id);

-- name: ListDropItems :many
SELECT di.*, pr.name AS product_name, pr.sku, pr.unit FROM drop_items di
JOIN products pr ON pr.id = di.product_id
WHERE di.drop_id = @drop_id
ORDER BY pr.name;

-- name: ListDropEvents :many
SELECT e.id, e.kind, e.at, e.payload, s.code AS seal_code FROM drop_events e
JOIN seals s ON s.id = e.seal_id
WHERE e.drop_id = @drop_id
ORDER BY e.at, e.id;

-- name: ListDropEvidence :many
SELECT id, stage, file_id, received_at, distance_bucket FROM drop_evidence WHERE drop_id = @drop_id ORDER BY received_at, id;

-- name: UpdateDropStatus :exec
UPDATE drops SET status = @status, confirmed_by = COALESCE(sqlc.narg(confirmed_by)::uuid, confirmed_by),
    confirmed_at = COALESCE(sqlc.narg(confirmed_at)::timestamptz, confirmed_at),
    confirm_method = COALESCE(sqlc.narg(confirm_method)::text, confirm_method),
    cancelled_at = COALESCE(sqlc.narg(cancelled_at)::timestamptz, cancelled_at),
    cancel_reason = COALESCE(sqlc.narg(cancel_reason)::text, cancel_reason), updated_at = @updated_at
WHERE id = @id;

-- name: MarkDropArrived :exec
UPDATE drops SET status = 'ARRIVED', arrived_at = @arrived_at, arrival_method = @arrival_method,
    arrival_distance_bucket = @arrival_distance_bucket, updated_at = @arrived_at
WHERE id = @id AND status = 'IN_TRANSIT';

-- name: SetItemReceived :exec
UPDATE drop_items SET qty_received = @qty_received, condition = @condition, stocked_at = @stocked_at WHERE id = @id;

-- name: HasStockMovedOut :one
SELECT EXISTS (
    SELECT 1 FROM stock_movements sm JOIN drop_items di ON di.id = sm.drop_item_id
    WHERE di.drop_id = @drop_id AND sm.type IN ('SALE', 'RETURN', 'DISPOSAL')
);

-- name: ListDrops :many
SELECT d.id, d.number, d.status, d.recorder_side, d.occurred_at, d.partnership_id, d.delivery_method,
    c.name AS consignor_name, s.name AS store_name, p.consignor_org_id, s.timezone AS store_timezone,
    (SELECT COALESCE(sum(di.qty_declared), 0) FROM drop_items di WHERE di.drop_id = d.id)::bigint AS qty_declared
FROM drops d
JOIN partnerships p ON p.id = d.partnership_id
JOIN organizations c ON c.id = p.consignor_org_id
JOIN organizations s ON s.id = p.store_org_id
WHERE @org_id::uuid IN (p.consignor_org_id, p.store_org_id)
    AND (sqlc.narg(partnership_id)::uuid IS NULL OR d.partnership_id = sqlc.narg(partnership_id)::uuid)
    AND (@status::text = '' OR d.status = @status::text)
    AND (@query::text = '' OR d.number ILIKE '%' || @query::text || '%'
        OR (CASE WHEN p.consignor_org_id = @org_id::uuid THEN s.name ELSE c.name END) ILIKE '%' || @query::text || '%')
    AND (sqlc.narg(from_date)::date IS NULL OR (d.occurred_at AT TIME ZONE s.timezone)::date >= sqlc.narg(from_date)::date)
    AND (sqlc.narg(to_date)::date IS NULL OR (d.occurred_at AT TIME ZONE s.timezone)::date <= sqlc.narg(to_date)::date)
    AND (sqlc.narg(after_at)::timestamptz IS NULL
        OR (d.occurred_at, d.id) < (sqlc.narg(after_at)::timestamptz, sqlc.narg(after_id)::uuid))
ORDER BY d.occurred_at DESC, d.id DESC
LIMIT @row_limit;

-- name: GetDropPartnership :one
SELECT partnership_id, store_org_id FROM drops WHERE id = @id;

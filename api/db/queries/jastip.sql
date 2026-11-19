-- name: GetOwnedOrganization :one
SELECT o.id, o.type, o.name, o.timezone FROM organizations o
JOIN memberships m ON m.organization_id = o.id
WHERE m.user_id = @user_id AND m.role = 'OWNER' AND m.is_active;

-- name: JastiperStanding :one
SELECT COALESCE(p.tier, 1)::integer AS tier, p.frozen_at
FROM organizations o LEFT JOIN jastiper_profiles p ON p.organization_id = o.id
WHERE o.id = @organization_id;

-- name: FreezeJastiper :exec
INSERT INTO jastiper_profiles (organization_id, tier_since, frozen_at, frozen_reason, updated_at)
VALUES (@organization_id, @at, @at, @reason, @at)
ON CONFLICT (organization_id) DO UPDATE SET frozen_at = COALESCE(jastiper_profiles.frozen_at, EXCLUDED.frozen_at),
    frozen_reason = EXCLUDED.frozen_reason, updated_at = EXCLUDED.updated_at;

-- name: UnfreezeJastiper :exec
UPDATE jastiper_profiles SET frozen_at = NULL, frozen_reason = NULL, updated_at = @at WHERE organization_id = @organization_id;

-- name: InsertSession :exec
INSERT INTO jastip_sessions (id, jastiper_org_id, code, title, description, timezone, order_deadline, shop_start, shop_end,
    arrive_from, arrive_to, handover, shipping_model, shipping_flat, shipping_estimate, shipping_cap, fee_model, fee_bps,
    fee_per_unit, fee_minimum, schemes, deposit_bps, approval_minutes, compensation_bps, order_quota, unit_quota, status,
    created_at, updated_at)
VALUES (@id, @jastiper_org_id, @code, @title, @description, @timezone, @order_deadline, @shop_start, @shop_end,
    @arrive_from, @arrive_to, @handover, @shipping_model, @shipping_flat, @shipping_estimate, @shipping_cap, @fee_model, @fee_bps,
    @fee_per_unit, @fee_minimum, @schemes, @deposit_bps, @approval_minutes, @compensation_bps, @order_quota, @unit_quota, 'DRAFT',
    @created_at, @created_at);

-- name: OpenSession :exec
UPDATE jastip_sessions SET status = 'OPEN', terms_document_id = @terms_document_id, updated_at = @updated_at WHERE id = @id;

-- name: GetSession :one
SELECT sqlc.embed(s), o.name AS jastiper_name FROM jastip_sessions s JOIN organizations o ON o.id = s.jastiper_org_id
WHERE s.id = @id;

-- name: GetSessionByCode :one
SELECT sqlc.embed(s), o.name AS jastiper_name, o.slug AS jastiper_slug FROM jastip_sessions s JOIN organizations o ON o.id = s.jastiper_org_id
WHERE s.code = @code;

-- name: LockSession :one
SELECT sqlc.embed(s), o.name AS jastiper_name FROM jastip_sessions s JOIN organizations o ON o.id = s.jastiper_org_id
WHERE s.id = @id FOR UPDATE OF s;

-- name: SessionsOf :many
SELECT sqlc.embed(s), o.name AS jastiper_name FROM jastip_sessions s JOIN organizations o ON o.id = s.jastiper_org_id
WHERE s.jastiper_org_id = @jastiper_org_id ORDER BY s.created_at DESC;

-- name: InsertCatalogItem :exec
INSERT INTO jastip_catalog_items (id, session_id, name, place, estimate, per_buyer_limit, created_at)
VALUES (@id, @session_id, @name, @place, @estimate, @per_buyer_limit, @created_at);

-- name: CatalogItems :many
SELECT id, name, place, estimate, per_buyer_limit FROM jastip_catalog_items WHERE session_id = @session_id ORDER BY created_at, id;

-- name: QuotaUsage :one
SELECT count(DISTINCT o.id)::integer AS orders,
    COALESCE(sum(l.qty) FILTER (WHERE l.status <> 'CANCELLED'), 0)::integer AS units
FROM jastip_orders o JOIN jastip_order_lines l ON l.order_id = o.id
WHERE o.session_id = @session_id AND o.status IN ('AGREED', 'ACTIVE', 'BILLED', 'FULFILLING', 'COMPLETED');

-- name: HeldFunds :one
SELECT COALESCE(sum(CASE WHEN p.kind = 'PAYMENT' AND p.status IN ('PENDING_CONFIRMATION', 'CONFIRMED') THEN p.amount
    WHEN p.kind = 'REFUND' AND p.status = 'CONFIRMED' THEN -p.amount ELSE 0 END), 0)::bigint AS held
FROM jastip_payments p
JOIN jastip_orders o ON o.id = p.order_id
JOIN jastip_sessions s ON s.id = o.session_id
WHERE s.jastiper_org_id = @jastiper_org_id AND o.received_at IS NULL AND o.status NOT IN ('COMPLETED', 'EXPIRED')
    AND NOT (o.status = 'DEFAULTED' AND o.refund_due_at IS NULL);

-- name: BuyerOpenOrders :one
SELECT count(*)::integer FROM jastip_orders
WHERE session_id = @session_id AND buyer_user_id = @buyer_user_id AND status IN ('AGREED', 'ACTIVE', 'BILLED', 'FULFILLING');

-- name: InsertOrder :exec
INSERT INTO jastip_orders (id, session_id, buyer_user_id, number, status, scheme, address, estimate_total, max_total, upfront,
    upfront_due_at, agreed_at, created_at, updated_at)
VALUES (@id, @session_id, @buyer_user_id, @number, @status, @scheme, @address, @estimate_total, @max_total, @upfront,
    @upfront_due_at, @agreed_at, @agreed_at, @agreed_at);

-- name: InsertOrderLine :exec
INSERT INTO jastip_order_lines (id, order_id, catalog_item_id, position, name, qty, estimate, cap, status, updated_at)
VALUES (@id, @order_id, @catalog_item_id, @position, @name, @qty, @estimate, @cap, 'PENDING', @updated_at);

-- name: GetOrder :one
SELECT sqlc.embed(o), sqlc.embed(s), j.name AS jastiper_name, u.full_name AS buyer_name
FROM jastip_orders o
JOIN jastip_sessions s ON s.id = o.session_id
JOIN organizations j ON j.id = s.jastiper_org_id
JOIN users u ON u.id = o.buyer_user_id
WHERE o.id = @id;

-- name: LockOrder :one
SELECT sqlc.embed(o), sqlc.embed(s), j.name AS jastiper_name, u.full_name AS buyer_name
FROM jastip_orders o
JOIN jastip_sessions s ON s.id = o.session_id
JOIN organizations j ON j.id = s.jastiper_org_id
JOIN users u ON u.id = o.buyer_user_id
WHERE o.id = @id FOR UPDATE OF o;

-- name: OrderLines :many
SELECT * FROM jastip_order_lines WHERE order_id = @order_id ORDER BY position;

-- name: LockLine :one
SELECT * FROM jastip_order_lines WHERE id = @id FOR UPDATE;

-- name: UpdateLine :exec
UPDATE jastip_order_lines SET status = @status, bought_qty = @bought_qty, line_total = @line_total, cap = @cap,
    approval_total = @approval_total, approval_due_at = @approval_due_at, receipt_file_id = @receipt_file_id, note = @note,
    updated_at = @updated_at
WHERE id = @id;

-- name: UpdateOrderStatus :exec
UPDATE jastip_orders SET status = @status, updated_at = @updated_at WHERE id = @id;

-- name: IssueBill :exec
UPDATE jastip_orders SET status = 'BILLED', bill_number = @bill_number, bill_goods = @bill_goods, bill_fee = @bill_fee,
    bill_shipping = @bill_shipping, bill_total = @bill_total, bill_issued_at = @issued_at, updated_at = @issued_at
WHERE id = @id;

-- name: ApproveBill :exec
UPDATE jastip_orders SET status = 'FULFILLING', bill_approved_at = @approved_at, refund_due_at = @refund_due_at,
    updated_at = @approved_at
WHERE id = @id;

-- name: ShipOrder :exec
UPDATE jastip_orders SET courier = @courier, tracking = @tracking, shipped_at = @shipped_at, updated_at = @shipped_at WHERE id = @id;

-- name: ReceiveOrder :exec
UPDATE jastip_orders SET received_at = @received_at, status = @status, updated_at = @received_at WHERE id = @id;

-- name: SettleRefund :exec
UPDATE jastip_orders SET refund_due_at = NULL, refund_overdue_at = NULL, status = @status, updated_at = @at WHERE id = @id;

-- name: MarkRefundOverdue :exec
UPDATE jastip_orders SET refund_overdue_at = @at, updated_at = @at WHERE id = @id AND refund_overdue_at IS NULL;

-- name: OverdueRefunds :one
SELECT count(*)::integer FROM jastip_orders o JOIN jastip_sessions s ON s.id = o.session_id
WHERE s.jastiper_org_id = @jastiper_org_id AND o.refund_overdue_at IS NOT NULL;

-- name: OrdersOfSession :many
SELECT o.id, o.number, o.status, o.estimate_total, o.bill_total, u.full_name AS buyer_name, o.created_at
FROM jastip_orders o JOIN users u ON u.id = o.buyer_user_id
WHERE o.session_id = @session_id ORDER BY o.created_at;

-- name: ActiveOrdersOfSession :many
SELECT id FROM jastip_orders WHERE session_id = @session_id AND status = 'ACTIVE' ORDER BY id;

-- name: InsertPayment :exec
INSERT INTO jastip_payments (id, order_id, kind, amount, method, proof_file_id, status, recorded_by, created_at)
VALUES (@id, @order_id, @kind, @amount, @method, @proof_file_id, 'PENDING_CONFIRMATION', @recorded_by, @created_at);

-- name: OrderPayments :many
SELECT id, kind, amount, method, proof_file_id, status, reject_reason, created_at, reviewed_at FROM jastip_payments
WHERE order_id = @order_id ORDER BY created_at, id;

-- name: LockPayment :one
SELECT id, order_id, kind, amount, method, status FROM jastip_payments WHERE id = @id FOR UPDATE;

-- name: ReviewPayment :exec
UPDATE jastip_payments SET status = @status, reviewed_at = @reviewed_at WHERE id = @id;

-- name: InsertReview :exec
INSERT INTO jastip_reviews (order_id, rating, comment, created_at) VALUES (@order_id, @rating, @comment, @created_at);

-- name: GetReview :one
SELECT rating, comment, created_at, reply, replied_at FROM jastip_reviews WHERE order_id = @order_id;

-- name: PublicJastiper :one
SELECT o.id, o.name, o.slug, c.name AS city_name, COALESCE(p.bio, '')::text AS bio, COALESCE(p.tier, 1)::integer AS tier,
    p.frozen_at, o.whatsapp, o.logo_file_id, o.created_at,
    ARRAY(SELECT op.file_id FROM org_photos op WHERE op.organization_id = o.id ORDER BY op.position)::uuid[] AS photo_file_ids,
    ST_Y(COALESCE(o.location_public, c.center)::geometry)::float8 AS latitude,
    ST_X(COALESCE(o.location_public, c.center)::geometry)::float8 AS longitude
FROM organizations o
JOIN cities c ON c.code = o.city_code
LEFT JOIN jastiper_profiles p ON p.organization_id = o.id
WHERE o.slug = @slug AND o.type = 'JASTIPER' AND o.status = 'ACTIVE';

-- name: OpenSessions :many
WITH usage AS (
    SELECT q.session_id, count(DISTINCT q.id)::integer AS orders_taken,
        COALESCE(sum(l.qty) FILTER (WHERE l.status <> 'CANCELLED'), 0)::integer AS units_taken
    FROM jastip_orders q
    JOIN jastip_sessions qs ON qs.id = q.session_id AND qs.status = 'OPEN'
    JOIN jastip_order_lines l ON l.order_id = q.id
    WHERE q.status IN ('AGREED', 'ACTIVE', 'BILLED', 'FULFILLING', 'COMPLETED')
    GROUP BY q.session_id
)
SELECT sqlc.embed(s), o.name AS jastiper_name, COALESCE(p.tier, 1)::integer AS tier,
    COALESCE(u.orders_taken, 0)::integer AS orders_taken,
    ci.name AS city_name,
    ST_Y(COALESCE(o.location_public, ci.center)::geometry)::float8 AS latitude,
    ST_X(COALESCE(o.location_public, ci.center)::geometry)::float8 AS longitude,
    (ARRAY(SELECT op.file_id FROM org_photos op WHERE op.organization_id = o.id ORDER BY op.position)
        || ARRAY_REMOVE(ARRAY[o.logo_file_id], NULL))::uuid[] AS photo_file_ids,
    COALESCE(
        CASE WHEN @has_origin::boolean THEN ST_Distance(
            COALESCE(o.location_public, ci.center),
            ST_SetSRID(ST_MakePoint(@origin_longitude::float8, @origin_latitude::float8), 4326)::geography
        ) END,
        -1
    )::float8 AS distance_m
FROM jastip_sessions s
JOIN organizations o ON o.id = s.jastiper_org_id
JOIN cities ci ON ci.code = o.city_code
LEFT JOIN jastiper_profiles p ON p.organization_id = o.id
LEFT JOIN usage u ON u.session_id = s.id
WHERE s.status = 'OPEN' AND s.order_deadline > @now AND o.status = 'ACTIVE' AND p.frozen_at IS NULL
    AND COALESCE(u.orders_taken, 0) < s.order_quota AND COALESCE(u.units_taken, 0) < s.unit_quota
    AND (@jastiper_org_id::uuid = '00000000-0000-0000-0000-000000000000'::uuid OR s.jastiper_org_id = @jastiper_org_id::uuid)
    AND (sqlc.narg(handover)::text IS NULL OR s.handover = sqlc.narg(handover)::text)
    AND (NOT @deposit_only::boolean OR 'DEPOSIT' = ANY(s.schemes))
    AND COALESCE(p.tier, 1) >= @min_tier::integer
    AND (sqlc.narg(arrive_by)::date IS NULL OR s.arrive_to <= sqlc.narg(arrive_by)::date)
    AND (@query::text = '' OR s.title ILIKE '%' || @query::text || '%' OR s.description ILIKE '%' || @query::text || '%'
        OR o.name ILIKE '%' || @query::text || '%' OR ci.name ILIKE '%' || @query::text || '%'
        OR EXISTS (
            SELECT 1 FROM jastip_catalog_items ci2 WHERE ci2.session_id = s.id AND ci2.name ILIKE '%' || @query::text || '%'
        ))
ORDER BY
    CASE WHEN @sort::text = 'distance' AND @has_origin::boolean THEN ST_Distance(
        COALESCE(o.location_public, ci.center),
        ST_SetSRID(ST_MakePoint(@origin_longitude::float8, @origin_latitude::float8), 4326)::geography
    ) END,
    CASE WHEN @sort::text = 'arrival' THEN s.arrive_to END,
    CASE WHEN @sort::text = 'tier' THEN COALESCE(p.tier, 1) END DESC,
    s.order_deadline, s.id
LIMIT 50;

-- name: SummarySessions :many
SELECT s.id, s.code, s.title, s.status, s.order_deadline, s.order_quota,
    count(DISTINCT o.id)::bigint AS orders,
    COALESCE(sum(l.qty) FILTER (WHERE l.status NOT IN ('CANCELLED', 'DECLINED_BY_BUYER')), 0)::bigint AS units_ordered,
    COALESCE(sum(l.bought_qty) FILTER (WHERE l.status = 'BOUGHT'), 0)::bigint AS units_bought
FROM jastip_sessions s
LEFT JOIN jastip_orders o ON o.session_id = s.id AND o.status IN ('AGREED', 'ACTIVE', 'BILLED', 'FULFILLING', 'COMPLETED')
LEFT JOIN jastip_order_lines l ON l.order_id = o.id
WHERE s.jastiper_org_id = @jastiper_org_id AND s.status IN ('OPEN', 'CLOSED', 'SHOPPING', 'DELIVERING')
GROUP BY s.id, s.code, s.title, s.status, s.order_deadline, s.order_quota
ORDER BY s.order_deadline, s.code;

-- name: RefundObligationOrders :many
SELECT o.id FROM jastip_orders o
JOIN jastip_sessions s ON s.id = o.session_id
WHERE s.jastiper_org_id = @jastiper_org_id
    AND (o.refund_due_at IS NOT NULL OR (o.status IN ('EXPIRED', 'CANCELLED') AND (
        SELECT COALESCE(sum(CASE WHEN p.kind = 'PAYMENT' AND p.status IN ('PENDING_CONFIRMATION', 'CONFIRMED') THEN p.amount
            WHEN p.kind = 'REFUND' AND p.status = 'CONFIRMED' THEN -p.amount ELSE 0 END), 0)
        FROM jastip_payments p WHERE p.order_id = o.id) > 0))
ORDER BY o.refund_due_at NULLS LAST, o.number;

-- name: JastiperMoney :one
SELECT
    (SELECT COALESCE(sum(CASE WHEN p.kind = 'PAYMENT' THEN p.amount ELSE -p.amount END), 0)
        FROM jastip_payments p
        JOIN jastip_orders o ON o.id = p.order_id
        JOIN jastip_sessions s ON s.id = o.session_id
        WHERE s.jastiper_org_id = @jastiper_org_id AND p.status = 'CONFIRMED'
            AND COALESCE(p.reviewed_at, p.created_at) >= @from_at::timestamptz
            AND COALESCE(p.reviewed_at, p.created_at) < @to_at::timestamptz
    )::bigint AS money_received,
    (SELECT COALESCE(sum(o.bill_fee), 0)
        FROM jastip_orders o
        JOIN jastip_sessions s ON s.id = o.session_id
        WHERE s.jastiper_org_id = @jastiper_org_id AND o.status = 'COMPLETED'
            AND o.received_at >= @from_at::timestamptz AND o.received_at < @to_at::timestamptz
    )::bigint AS fee_earned;

-- name: DailyOrders :many
SELECT (o.agreed_at AT TIME ZONE @timezone::text)::date AS day, count(*)::bigint AS orders,
    COALESCE(sum(COALESCE(o.bill_total, o.estimate_total)), 0)::bigint AS amount
FROM jastip_orders o
JOIN jastip_sessions s ON s.id = o.session_id
WHERE s.jastiper_org_id = @jastiper_org_id AND o.status NOT IN ('EXPIRED', 'CANCELLED')
    AND o.agreed_at >= @from_at::timestamptz AND o.agreed_at < @to_at::timestamptz
GROUP BY 1
ORDER BY 1;

-- name: BuyerHeldFunds :many
SELECT j.id AS jastiper_org_id, j.name AS jastiper_name,
    sum(CASE WHEN p.kind = 'PAYMENT' AND p.status IN ('PENDING_CONFIRMATION', 'CONFIRMED') THEN p.amount
        WHEN p.kind = 'REFUND' AND p.status = 'CONFIRMED' THEN -p.amount ELSE 0 END)::bigint AS held
FROM jastip_orders o
JOIN jastip_sessions s ON s.id = o.session_id
JOIN organizations j ON j.id = s.jastiper_org_id
JOIN jastip_payments p ON p.order_id = o.id
WHERE o.buyer_user_id = @buyer_user_id AND o.received_at IS NULL AND o.status NOT IN ('COMPLETED', 'EXPIRED')
    AND NOT (o.status = 'DEFAULTED' AND o.refund_due_at IS NULL)
GROUP BY j.id, j.name
HAVING sum(CASE WHEN p.kind = 'PAYMENT' AND p.status IN ('PENDING_CONFIRMATION', 'CONFIRMED') THEN p.amount
    WHEN p.kind = 'REFUND' AND p.status = 'CONFIRMED' THEN -p.amount ELSE 0 END) > 0
ORDER BY held DESC, j.name;

-- name: BuyerOrdersWithStatus :many
SELECT o.id, o.number, o.status, o.estimate_total, o.bill_total, o.agreed_at, o.bill_issued_at, o.shipped_at, o.received_at,
    s.title AS session_title, j.name AS jastiper_name
FROM jastip_orders o
JOIN jastip_sessions s ON s.id = o.session_id
JOIN organizations j ON j.id = s.jastiper_org_id
WHERE o.buyer_user_id = @buyer_user_id AND o.status = ANY(@statuses::text[])
ORDER BY o.agreed_at DESC, o.number;

-- name: BuyerSpent :one
SELECT COALESCE(sum(CASE WHEN p.kind = 'PAYMENT' THEN p.amount ELSE -p.amount END), 0)::bigint AS spent
FROM jastip_payments p
JOIN jastip_orders o ON o.id = p.order_id
WHERE o.buyer_user_id = @buyer_user_id AND p.status = 'CONFIRMED'
    AND COALESCE(p.reviewed_at, p.created_at) >= @from_at::timestamptz
    AND COALESCE(p.reviewed_at, p.created_at) < @to_at::timestamptz;

-- name: SessionReport :many
WITH activity AS (
    SELECT o.session_id, o.status, o.bill_goods, o.bill_fee, o.bill_shipping, o.default_compensation,
        (o.status = 'DEFAULTED' AND o.ended_at >= @from_at::timestamptz AND o.ended_at < @to_at::timestamptz)::boolean AS is_defaulted_in_range,
        (o.agreed_at >= @from_at::timestamptz AND o.agreed_at < @to_at::timestamptz)::boolean AS is_agreed_in_range,
        (o.status = 'COMPLETED' AND o.received_at >= @from_at::timestamptz AND o.received_at < @to_at::timestamptz)::boolean AS is_completed_in_range
    FROM jastip_orders o
    JOIN jastip_sessions s ON s.id = o.session_id
    WHERE s.jastiper_org_id = @jastiper_org_id
), per_session AS (
    SELECT a.session_id,
        count(*) FILTER (WHERE a.is_agreed_in_range) AS orders,
        count(*) FILTER (WHERE a.is_agreed_in_range AND a.status IN ('AGREED', 'ACTIVE', 'BILLED', 'FULFILLING')) AS running_orders,
        count(*) FILTER (WHERE a.is_agreed_in_range AND a.status = 'COMPLETED') AS completed_orders,
        count(*) FILTER (WHERE a.is_agreed_in_range AND a.status = 'CANCELLED') AS cancelled_orders,
        count(*) FILTER (WHERE a.is_agreed_in_range AND a.status = 'EXPIRED') AS expired_orders,
        count(*) FILTER (WHERE a.is_agreed_in_range AND a.status = 'DEFAULTED') AS defaulted_orders,
        count(*) FILTER (WHERE a.is_completed_in_range) AS received_orders,
        sum(a.bill_goods) FILTER (WHERE a.is_completed_in_range) AS goods_amount,
        sum(a.bill_fee) FILTER (WHERE a.is_completed_in_range) AS fee_amount,
        sum(a.bill_shipping) FILTER (WHERE a.is_completed_in_range) AS shipping_amount,
        sum(a.default_compensation) FILTER (WHERE a.is_defaulted_in_range) AS compensation_amount
    FROM activity a
    GROUP BY a.session_id
), refunds AS (
    SELECT o.session_id, sum(p.amount) AS amount
    FROM jastip_payments p
    JOIN jastip_orders o ON o.id = p.order_id
    JOIN jastip_sessions s ON s.id = o.session_id
    WHERE s.jastiper_org_id = @jastiper_org_id AND p.kind = 'REFUND' AND p.status = 'CONFIRMED'
        AND COALESCE(p.reviewed_at, p.created_at) >= @from_at::timestamptz
        AND COALESCE(p.reviewed_at, p.created_at) < @to_at::timestamptz
    GROUP BY o.session_id
)
SELECT s.id, s.code, s.title, s.status,
    COALESCE(ps.orders, 0)::bigint AS orders,
    COALESCE(ps.running_orders, 0)::bigint AS running_orders,
    COALESCE(ps.completed_orders, 0)::bigint AS completed_orders,
    COALESCE(ps.cancelled_orders, 0)::bigint AS cancelled_orders,
    COALESCE(ps.expired_orders, 0)::bigint AS expired_orders,
    COALESCE(ps.defaulted_orders, 0)::bigint AS defaulted_orders,
    COALESCE(ps.goods_amount, 0)::bigint AS goods_amount,
    COALESCE(ps.fee_amount, 0)::bigint AS fee_amount,
    COALESCE(ps.shipping_amount, 0)::bigint AS shipping_amount,
    COALESCE(ps.compensation_amount, 0)::bigint AS compensation_amount,
    COALESCE(r.amount, 0)::bigint AS refund_amount
FROM jastip_sessions s
LEFT JOIN per_session ps ON ps.session_id = s.id
LEFT JOIN refunds r ON r.session_id = s.id
WHERE s.jastiper_org_id = @jastiper_org_id
    AND (COALESCE(ps.orders, 0) > 0 OR COALESCE(ps.received_orders, 0) > 0 OR r.amount IS NOT NULL
        OR COALESCE(ps.compensation_amount, 0) > 0)
ORDER BY s.order_deadline DESC, s.code;

-- name: BuyerSpendingByJastiper :many
SELECT j.id AS jastiper_org_id, j.name AS jastiper_name,
    COALESCE(sum(p.amount) FILTER (WHERE p.kind = 'PAYMENT'), 0)::bigint AS paid_amount,
    COALESCE(sum(p.amount) FILTER (WHERE p.kind = 'REFUND'), 0)::bigint AS refunded_amount
FROM jastip_payments p
JOIN jastip_orders o ON o.id = p.order_id
JOIN jastip_sessions s ON s.id = o.session_id
JOIN organizations j ON j.id = s.jastiper_org_id
WHERE o.buyer_user_id = @buyer_user_id AND p.status = 'CONFIRMED'
    AND COALESCE(p.reviewed_at, p.created_at) >= @from_at::timestamptz
    AND COALESCE(p.reviewed_at, p.created_at) < @to_at::timestamptz
GROUP BY j.id, j.name
ORDER BY j.name;

-- name: BuyerSpendingByMonth :many
SELECT to_char(COALESCE(p.reviewed_at, p.created_at) AT TIME ZONE @timezone::text, 'YYYY-MM')::text AS month,
    COALESCE(sum(p.amount) FILTER (WHERE p.kind = 'PAYMENT'), 0)::bigint AS paid_amount,
    COALESCE(sum(p.amount) FILTER (WHERE p.kind = 'REFUND'), 0)::bigint AS refunded_amount
FROM jastip_payments p
JOIN jastip_orders o ON o.id = p.order_id
WHERE o.buyer_user_id = @buyer_user_id AND p.status = 'CONFIRMED'
    AND COALESCE(p.reviewed_at, p.created_at) >= @from_at::timestamptz
    AND COALESCE(p.reviewed_at, p.created_at) < @to_at::timestamptz
GROUP BY 1
ORDER BY 1;

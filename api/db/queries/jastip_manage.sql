-- name: UpdateDraftSession :exec
UPDATE jastip_sessions SET title = @title, description = @description, order_deadline = @order_deadline,
    shop_start = @shop_start, shop_end = @shop_end, arrive_from = @arrive_from, arrive_to = @arrive_to,
    handover = @handover, shipping_model = @shipping_model, shipping_flat = @shipping_flat,
    shipping_estimate = @shipping_estimate, shipping_cap = @shipping_cap, fee_model = @fee_model, fee_bps = @fee_bps,
    fee_per_unit = @fee_per_unit, fee_minimum = @fee_minimum, schemes = @schemes, deposit_bps = @deposit_bps,
    approval_minutes = @approval_minutes, compensation_bps = @compensation_bps, order_quota = @order_quota,
    unit_quota = @unit_quota, updated_at = @updated_at
WHERE id = @id AND status = 'DRAFT';

-- name: AdjustSession :exec
UPDATE jastip_sessions SET description = @description, order_deadline = @order_deadline, order_quota = @order_quota,
    unit_quota = @unit_quota, status = @status, updated_at = @updated_at
WHERE id = @id;

-- name: SetSessionStatus :exec
UPDATE jastip_sessions SET status = @status, updated_at = @updated_at WHERE id = @id;

-- name: LockCatalogItem :one
SELECT id, session_id, name, place, estimate, per_buyer_limit, created_at FROM jastip_catalog_items
WHERE id = @id FOR UPDATE;

-- name: UpdateCatalogItem :exec
UPDATE jastip_catalog_items SET name = @name, place = @place, estimate = @estimate, per_buyer_limit = @per_buyer_limit
WHERE id = @id;

-- name: DeleteCatalogItem :exec
DELETE FROM jastip_catalog_items WHERE id = @id;

-- name: SessionHasPurchases :one
SELECT EXISTS (
    SELECT 1 FROM jastip_orders o
    LEFT JOIN jastip_order_lines l ON l.order_id = o.id
    WHERE o.session_id = @session_id AND o.status NOT IN ('EXPIRED', 'CANCELLED')
        AND (o.status IN ('BILLED', 'FULFILLING', 'COMPLETED') OR l.status IN ('BOUGHT', 'AWAITING_APPROVAL'))
)::boolean AS has_purchases;

-- name: EndOrder :exec
UPDATE jastip_orders SET status = @status, cancel_code = sqlc.narg(cancel_code), cancel_note = @cancel_note,
    ended_at = @ended_at, default_fee = @default_fee, default_compensation = @default_compensation,
    refund_due_at = COALESCE(sqlc.narg(refund_due_at), refund_due_at), updated_at = @ended_at
WHERE id = @id;

-- name: RejectPayment :exec
UPDATE jastip_payments SET status = 'REJECTED', reject_reason = @reject_reason, reviewed_at = @reviewed_at WHERE id = @id;

-- name: UpdateReview :exec
UPDATE jastip_reviews SET rating = @rating, comment = @comment WHERE order_id = @order_id;

-- name: ReplyReview :exec
UPDATE jastip_reviews SET reply = @reply, replied_at = @replied_at WHERE order_id = @order_id AND replied_at IS NULL;

-- name: OrdersOfJastiper :many
SELECT o.id, o.number, o.status, o.estimate_total, o.bill_total, o.agreed_at, o.refund_due_at,
    (o.refund_overdue_at IS NOT NULL)::boolean AS is_refund_overdue,
    s.id AS session_id, s.title AS session_title, u.full_name AS buyer_name,
    (SELECT count(*) FROM jastip_payments p
        WHERE p.order_id = o.id AND p.kind = 'PAYMENT' AND p.status = 'PENDING_CONFIRMATION')::integer AS pending_payments,
    (SELECT COALESCE(sum(CASE WHEN p.kind = 'PAYMENT' AND p.status IN ('PENDING_CONFIRMATION', 'CONFIRMED') THEN p.amount
            WHEN p.kind = 'REFUND' AND p.status = 'CONFIRMED' THEN -p.amount ELSE 0 END), 0)
        FROM jastip_payments p
        WHERE p.order_id = o.id AND o.received_at IS NULL AND o.status NOT IN ('COMPLETED', 'EXPIRED')
            AND NOT (o.status = 'DEFAULTED' AND o.refund_due_at IS NULL))::bigint AS held
FROM jastip_orders o
JOIN jastip_sessions s ON s.id = o.session_id
JOIN users u ON u.id = o.buyer_user_id
WHERE s.jastiper_org_id = @jastiper_org_id
ORDER BY o.agreed_at DESC, o.number;

-- name: ShoppingLines :many
SELECT l.id, l.order_id, o.number AS order_number, o.status AS order_status, u.full_name AS buyer_name,
    COALESCE(c.place, '')::text AS place, l.name, l.qty, l.cap, l.status, l.bought_qty, l.line_total,
    l.approval_total, l.approval_due_at, l.note
FROM jastip_order_lines l
JOIN jastip_orders o ON o.id = l.order_id
JOIN users u ON u.id = o.buyer_user_id
LEFT JOIN jastip_catalog_items c ON c.id = l.catalog_item_id
WHERE o.session_id = @session_id AND o.status IN ('ACTIVE', 'BILLED', 'FULFILLING', 'COMPLETED')
ORDER BY COALESCE(c.place, ''), l.name, o.number, l.position;

-- name: JastiperPayments :many
SELECT p.id, p.order_id, o.number AS order_number, u.full_name AS buyer_name, s.title AS session_title,
    p.kind, p.amount, p.method, p.status, p.proof_file_id, p.reject_reason, p.created_at, p.reviewed_at
FROM jastip_payments p
JOIN jastip_orders o ON o.id = p.order_id
JOIN jastip_sessions s ON s.id = o.session_id
JOIN users u ON u.id = o.buyer_user_id
WHERE s.jastiper_org_id = @jastiper_org_id
ORDER BY p.created_at DESC, p.id;

-- name: JastiperReviews :many
SELECT r.rating, r.comment, r.reply, r.created_at, r.replied_at
FROM jastip_reviews r
JOIN jastip_orders o ON o.id = r.order_id
JOIN jastip_sessions s ON s.id = o.session_id
WHERE s.jastiper_org_id = @jastiper_org_id
ORDER BY r.created_at DESC
LIMIT 10;

-- name: JastiperRating :one
SELECT count(*)::integer AS reviews, COALESCE(sum(r.rating), 0)::integer AS stars
FROM jastip_reviews r
JOIN jastip_orders o ON o.id = r.order_id
JOIN jastip_sessions s ON s.id = o.session_id
WHERE s.jastiper_org_id = @jastiper_org_id;

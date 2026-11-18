-- name: GetOwnedOrganization :one
SELECT o.id, o.type, o.timezone FROM organizations o
JOIN memberships m ON m.organization_id = o.id
WHERE m.user_id = @user_id AND m.role = 'OWNER' AND m.is_active;

-- name: SalesTotals :one
SELECT COALESCE(sum(sa.qty), 0)::bigint AS units_sold,
    COALESCE(sum(sa.gross_amount), 0)::bigint AS gross_amount,
    COALESCE(sum(sa.store_share_amount), 0)::bigint AS store_share_amount,
    COALESCE(sum(sa.consignor_share_amount), 0)::bigint AS consignor_share_amount
FROM sale_allocations sa
JOIN partnerships p ON p.id = sa.partnership_id
WHERE @org_id::uuid IN (p.consignor_org_id, p.store_org_id)
    AND sa.occurred_at >= @from_at::timestamptz AND sa.occurred_at < @to_at::timestamptz;

-- name: PartnerStock :one
SELECT
    (SELECT count(*) FROM partnerships p
        WHERE @org_id::uuid IN (p.consignor_org_id, p.store_org_id) AND p.status IN ('ACTIVE', 'ENDING'))::bigint AS active_partners,
    (SELECT COALESCE(sum(sm.qty), 0) FROM stock_movements sm
        JOIN partnerships p ON p.id = sm.partnership_id
        WHERE @org_id::uuid IN (p.consignor_org_id, p.store_org_id))::bigint AS units_on_hand;

-- name: DailySales :many
SELECT (sa.occurred_at AT TIME ZONE @timezone::text)::date AS day,
    sum(sa.qty)::bigint AS units_sold,
    sum(sa.gross_amount)::bigint AS gross_amount,
    sum(CASE WHEN p.store_org_id = @org_id::uuid THEN sa.store_share_amount ELSE sa.consignor_share_amount END)::bigint AS own_share_amount
FROM sale_allocations sa
JOIN partnerships p ON p.id = sa.partnership_id
WHERE @org_id::uuid IN (p.consignor_org_id, p.store_org_id)
    AND sa.occurred_at >= @from_at::timestamptz AND sa.occurred_at < @to_at::timestamptz
GROUP BY 1
ORDER BY 1;

-- name: TopProducts :many
SELECT pr.id AS product_id, pr.name AS product_name,
    sum(sa.qty)::bigint AS units_sold,
    sum(sa.gross_amount)::bigint AS gross_amount,
    sum(CASE WHEN p.store_org_id = @org_id::uuid THEN sa.store_share_amount ELSE sa.consignor_share_amount END)::bigint AS own_share_amount
FROM sale_allocations sa
JOIN partnerships p ON p.id = sa.partnership_id
JOIN drop_items di ON di.id = sa.drop_item_id
JOIN products pr ON pr.id = di.product_id
WHERE @org_id::uuid IN (p.consignor_org_id, p.store_org_id)
    AND sa.occurred_at >= @from_at::timestamptz AND sa.occurred_at < @to_at::timestamptz
GROUP BY pr.id, pr.name
ORDER BY sum(sa.gross_amount) DESC, pr.name
LIMIT @row_limit;

-- name: TopPartners :many
WITH sales AS (
    SELECT CASE WHEN p.store_org_id = @org_id::uuid THEN p.consignor_org_id ELSE p.store_org_id END AS partner_org_id,
        sa.qty, sa.gross_amount,
        CASE WHEN p.store_org_id = @org_id::uuid THEN sa.store_share_amount ELSE sa.consignor_share_amount END AS own_share
    FROM sale_allocations sa
    JOIN partnerships p ON p.id = sa.partnership_id
    WHERE @org_id::uuid IN (p.consignor_org_id, p.store_org_id)
        AND sa.occurred_at >= @from_at::timestamptz AND sa.occurred_at < @to_at::timestamptz
)
SELECT o.id AS partner_org_id, o.name AS partner_name,
    sum(s.qty)::bigint AS units_sold,
    sum(s.gross_amount)::bigint AS gross_amount,
    sum(s.own_share)::bigint AS own_share_amount
FROM sales s
JOIN organizations o ON o.id = s.partner_org_id
GROUP BY o.id, o.name
ORDER BY sum(s.gross_amount) DESC, o.name
LIMIT @row_limit;

-- name: OpenSettlements :many
SELECT st.id, st.number, st.status, st.partnership_id, st.due_date,
    (st.amount_due - st.paid_total)::bigint AS unpaid_amount,
    s.timezone AS store_timezone,
    (CASE WHEN p.store_org_id = @org_id::uuid THEN c.name ELSE s.name END)::text AS partner_name
FROM settlements st
JOIN partnerships p ON p.id = st.partnership_id
JOIN organizations c ON c.id = p.consignor_org_id
JOIN organizations s ON s.id = p.store_org_id
WHERE @org_id::uuid IN (p.consignor_org_id, p.store_org_id)
    AND st.status IN ('ISSUED', 'PARTIALLY_PAID', 'DISPUTED')
ORDER BY st.due_date, st.number;

-- name: HasBook :one
SELECT EXISTS (SELECT 1 FROM ledger_books WHERE organization_id = @org_id)::boolean;

-- name: AccountTotals :many
SELECT l.account_code, COALESCE(sum(l.debit), 0)::bigint AS debit, COALESCE(sum(l.credit), 0)::bigint AS credit
FROM journal_lines l
JOIN journal_entries e ON e.id = l.entry_id
WHERE e.organization_id = @org_id AND e.entry_date BETWEEN @from_date::date AND @to_date::date
GROUP BY l.account_code
ORDER BY l.account_code;

-- name: ExpiringBatches :many
SELECT di.id, di.product_id, d.partnership_id, pr.name AS product_name, pr.shelf_life_days, pr.is_perishable, di.expiry_date::date AS expiry_date,
    (CASE WHEN p.store_org_id = @org_id::uuid THEN c.name ELSE s.name END)::text AS partner_name,
    s.timezone AS store_timezone,
    rem.remaining,
    reopen.starts_at AS store_closes_at,
    reopen.ends_at AS store_reopens_at
FROM drop_items di
JOIN drops d ON d.id = di.drop_id
JOIN partnerships p ON p.id = d.partnership_id
JOIN products pr ON pr.id = di.product_id
JOIN organizations c ON c.id = p.consignor_org_id
JOIN organizations s ON s.id = p.store_org_id
CROSS JOIN LATERAL (
    SELECT COALESCE(sum(sm.qty), 0)::bigint AS remaining FROM stock_movements sm WHERE sm.drop_item_id = di.id
) rem
LEFT JOIN store_closures reopen ON reopen.id = (
    SELECT sc.id FROM store_closures sc
    WHERE sc.organization_id = p.store_org_id AND sc.cancelled_at IS NULL AND sc.ends_at > @now_at::timestamptz
        AND NOT EXISTS (SELECT 1 FROM store_closures newer WHERE newer.supersedes_id = sc.id)
    ORDER BY sc.starts_at
    LIMIT 1
)
WHERE @org_id::uuid IN (p.consignor_org_id, p.store_org_id) AND p.status IN ('ACTIVE', 'ENDING')
    AND di.stocked_at IS NOT NULL AND di.expiry_date IS NOT NULL AND rem.remaining > 0
ORDER BY di.expiry_date, pr.name;

-- name: ProductRunways :many
SELECT p.id AS partnership_id, pr.id AS product_id, pr.name AS product_name,
    (CASE WHEN p.store_org_id = @org_id::uuid THEN c.name ELSE s.name END)::text AS partner_name,
    COALESCE(sum(sm.qty), 0)::bigint AS remaining,
    COALESCE(-sum(sm.qty) FILTER (WHERE sm.type = 'SALE' AND sm.occurred_at >= @since_at::timestamptz), 0)::bigint AS recently_sold,
    (min(min(sm.occurred_at)) OVER (PARTITION BY p.id))::timestamptz AS partnership_first_moved_at,
    (p.status = 'ENDING')::boolean AS is_ending
FROM stock_movements sm
JOIN partnerships p ON p.id = sm.partnership_id
JOIN products pr ON pr.id = sm.product_id
JOIN organizations c ON c.id = p.consignor_org_id
JOIN organizations s ON s.id = p.store_org_id
WHERE @org_id::uuid IN (p.consignor_org_id, p.store_org_id) AND p.status IN ('ACTIVE', 'ENDING')
GROUP BY p.id, pr.id, pr.name, c.name, s.name
ORDER BY pr.name, partner_name;

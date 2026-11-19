-- name: GetOwnedOrganization :one
SELECT o.id, o.type, o.timezone FROM organizations o
JOIN memberships m ON m.organization_id = o.id
WHERE m.user_id = @user_id AND m.role = 'OWNER' AND m.is_active;

-- name: PartnershipBatches :many
SELECT di.id, di.product_id, pr.name AS product_name, pr.sku, pr.unit, pr.shelf_life_days, di.expiry_date, di.stocked_at,
    d.id AS drop_id, d.number AS drop_number,
    (SELECT COALESCE(sum(sm.qty), 0) FROM stock_movements sm WHERE sm.drop_item_id = di.id)::bigint AS remaining
FROM drop_items di
JOIN drops d ON d.id = di.drop_id
JOIN partnerships p ON p.id = d.partnership_id
JOIN products pr ON pr.id = di.product_id
WHERE d.partnership_id = @partnership_id AND @org_id::uuid IN (p.consignor_org_id, p.store_org_id) AND di.stocked_at IS NOT NULL
ORDER BY pr.name, di.expiry_date NULLS LAST, di.stocked_at;

-- name: CombinedStock :many
SELECT pr.id AS product_id, pr.name AS product_name, pr.unit, pr.photo_file_id, p.id AS partnership_id,
    (CASE WHEN p.consignor_org_id = @org_id::uuid THEN s.name ELSE c.name END)::text AS partner_name,
    COALESCE(sum(sm.qty), 0)::bigint AS units,
    pr.shelf_life_days,
    COALESCE(to_char(min(held.expiry_date), 'YYYY-MM-DD'), '')::text AS nearest_expiry
FROM stock_movements sm
JOIN partnerships p ON p.id = sm.partnership_id
JOIN products pr ON pr.id = sm.product_id
JOIN organizations c ON c.id = p.consignor_org_id
JOIN organizations s ON s.id = p.store_org_id
LEFT JOIN drop_items held ON held.id = sm.drop_item_id
    AND (SELECT COALESCE(sum(b.qty), 0) FROM stock_movements b WHERE b.drop_item_id = held.id) > 0
WHERE @org_id::uuid IN (p.consignor_org_id, p.store_org_id)
GROUP BY pr.id, pr.name, pr.unit, pr.photo_file_id, pr.shelf_life_days, p.id, p.consignor_org_id, s.name, c.name
HAVING sum(sm.qty) > 0
ORDER BY pr.name, partner_name;

-- name: StockCard :many
SELECT sm.type, sm.qty, sm.occurred_at, sm.source_type, sm.source_id, sm.source_number
FROM stock_movements sm
JOIN partnerships p ON p.id = sm.partnership_id
WHERE sm.partnership_id = @partnership_id AND sm.product_id = @product_id AND @org_id::uuid IN (p.consignor_org_id, p.store_org_id)
ORDER BY sm.occurred_at, sm.created_at;

-- name: IsPartnershipParty :one
SELECT EXISTS (
    SELECT 1 FROM partnerships p WHERE p.id = @partnership_id AND @org_id::uuid IN (p.consignor_org_id, p.store_org_id)
)::boolean;

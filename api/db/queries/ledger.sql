-- name: GetOwnedOrganization :one
SELECT o.id, o.type, o.name, o.timezone FROM organizations o
JOIN memberships m ON m.organization_id = o.id
WHERE m.user_id = @user_id AND m.role = 'OWNER' AND m.is_active;

-- name: GetBook :one
SELECT b.organization_id, b.role, b.started_on, b.taxpayer_form, b.depreciation_method, b.capitalization_threshold,
    b.target_margin_bps, o.timezone, o.name
FROM ledger_books b JOIN organizations o ON o.id = b.organization_id
WHERE b.organization_id = @organization_id;

-- name: InsertBook :exec
INSERT INTO ledger_books (organization_id, role, started_on, taxpayer_form, depreciation_method, capitalization_threshold,
    target_margin_bps, created_at)
VALUES (@organization_id, @role, @started_on, @taxpayer_form, @depreciation_method, @capitalization_threshold,
    @target_margin_bps, @created_at);

-- name: HasAutoEntry :one
SELECT EXISTS (
    SELECT 1 FROM journal_entries
    WHERE organization_id = @organization_id AND source_type = @source_type AND source_id = @source_id AND kind IN ('AUTO', 'DEPRECIATION')
);

-- name: InsertEntry :exec
INSERT INTO journal_entries (id, organization_id, number, entry_date, kind, source_type, source_id, source_number,
    confirmation, description, reverses_id, created_by, created_at)
VALUES (@id, @organization_id, @number, @entry_date, @kind, @source_type, @source_id, @source_number,
    @confirmation, @description, @reverses_id, @created_by, @created_at);

-- name: InsertLine :exec
INSERT INTO journal_lines (entry_id, line_no, account_code, debit, credit, partnership_id)
VALUES (@entry_id, @line_no, @account_code, @debit, @credit, @partnership_id);

-- name: ConfirmSource :exec
UPDATE journal_entries SET confirmation = 'COUNTERPARTY_CONFIRMED'
WHERE source_type = @source_type AND source_id = @source_id AND confirmation = 'SELF_RECORDED';

-- name: LockedMonths :many
SELECT month FROM ledger_periods WHERE organization_id = @organization_id ORDER BY month;

-- name: InsertPeriod :exec
INSERT INTO ledger_periods (organization_id, month, closed_at, closed_by) VALUES (@organization_id, @month, @closed_at, @closed_by);

-- name: ListEntries :many
SELECT e.id, e.number, e.entry_date, e.kind, e.source_type, e.source_number, e.confirmation, e.description, e.reverses_id,
    EXISTS (SELECT 1 FROM journal_entries r WHERE r.reverses_id = e.id)::boolean AS is_reversed
FROM journal_entries e
WHERE e.organization_id = @organization_id AND e.entry_date BETWEEN @from_date AND @to_date
ORDER BY e.entry_date DESC, e.number DESC
LIMIT 200;

-- name: GetEntry :one
SELECT e.id, e.number, e.entry_date, e.kind, e.source_type, e.source_number, e.confirmation, e.description, e.reverses_id,
    EXISTS (SELECT 1 FROM journal_entries r WHERE r.reverses_id = e.id)::boolean AS is_reversed
FROM journal_entries e
WHERE e.id = @id AND e.organization_id = @organization_id;

-- name: EntryLines :many
SELECT l.entry_id, l.line_no, l.account_code, l.debit, l.credit, l.partnership_id
FROM journal_lines l
WHERE l.entry_id = ANY(@entry_ids::uuid[])
ORDER BY l.entry_id, l.line_no;

-- name: AccountTotals :many
SELECT l.account_code, COALESCE(sum(l.debit), 0)::bigint AS debit, COALESCE(sum(l.credit), 0)::bigint AS credit
FROM journal_lines l JOIN journal_entries e ON e.id = l.entry_id
WHERE e.organization_id = @organization_id AND e.entry_date BETWEEN @from_date AND @to_date
GROUP BY l.account_code
ORDER BY l.account_code;

-- name: RevenueByConfirmation :one
SELECT
    COALESCE(sum(l.credit - l.debit) FILTER (WHERE e.confirmation = 'COUNTERPARTY_CONFIRMED'), 0)::bigint AS confirmed,
    COALESCE(sum(l.credit - l.debit), 0)::bigint AS total
FROM journal_lines l JOIN journal_entries e ON e.id = l.entry_id
WHERE e.organization_id = @organization_id AND e.entry_date BETWEEN @from_date AND @to_date
    AND l.account_code LIKE '4%';

-- name: AccountLedger :many
SELECT e.id, e.number, e.entry_date, e.description, l.debit, l.credit
FROM journal_lines l JOIN journal_entries e ON e.id = l.entry_id
WHERE e.organization_id = @organization_id AND l.account_code = @account_code
    AND e.entry_date BETWEEN @from_date AND @to_date
ORDER BY e.entry_date, e.number, l.line_no;

-- name: PartnerTotals :many
SELECT l.partnership_id, l.account_code, COALESCE(sum(l.debit - l.credit), 0)::bigint AS net
FROM journal_lines l JOIN journal_entries e ON e.id = l.entry_id
WHERE e.organization_id = @organization_id AND l.partnership_id IS NOT NULL
    AND e.entry_date BETWEEN @from_date AND @to_date
GROUP BY l.partnership_id, l.account_code;

-- name: PartnerNames :many
SELECT p.id, CASE WHEN p.consignor_org_id = @organization_id THEN s.name ELSE c.name END::text AS name
FROM partnerships p
JOIN organizations s ON s.id = p.store_org_id
JOIN organizations c ON c.id = p.consignor_org_id
WHERE p.consignor_org_id = @organization_id OR p.store_org_id = @organization_id;

-- name: DropForLedger :one
SELECT d.id, d.number, d.recorder_side, d.store_org_id, p.consignor_org_id, d.partnership_id, d.occurred_at,
    d.dispatched_at, d.status
FROM drops d JOIN partnerships p ON p.id = d.partnership_id
WHERE d.id = @id;

-- name: DropItemsForLedger :many
SELECT di.id, di.product_id, di.qty_declared, COALESCE(di.qty_received, 0)::integer AS qty_received, pr.is_perishable
FROM drop_items di JOIN products pr ON pr.id = di.product_id
WHERE di.drop_id = @drop_id
ORDER BY di.id;

-- name: CountForLedger :one
SELECT c.id, c.number, c.occurred_at, c.partnership_id, p.store_org_id, p.consignor_org_id
FROM counts c JOIN partnerships p ON p.id = c.partnership_id
WHERE c.id = @id;

-- name: CountSales :many
SELECT sa.drop_item_id, sa.qty, sa.gross_amount, sa.store_share_amount, sa.consignor_share_amount, sa.store_fault
FROM sale_allocations sa JOIN count_lines cl ON cl.id = sa.count_line_id
WHERE cl.count_id = @count_id AND sa.kind = 'SALE';

-- name: CountReturns :many
SELECT ra.drop_item_id, ra.qty, ra.reason, pr.is_perishable
FROM return_allocations ra
JOIN count_lines cl ON cl.id = ra.count_line_id
JOIN products pr ON pr.id = cl.product_id
WHERE cl.count_id = @count_id AND ra.dispute_id IS NULL;

-- name: DisputeForLedger :one
SELECT d.id, d.number, d.partnership_id, p.store_org_id, p.consignor_org_id, d.updated_at
FROM disputes d JOIN partnerships p ON p.id = d.partnership_id
WHERE d.id = @id;

-- name: CorrectionSales :many
SELECT drop_item_id, qty, gross_amount, store_share_amount, consignor_share_amount, store_fault
FROM sale_allocations WHERE dispute_id = @dispute_id AND kind IN ('CORRECTION', 'VALUE_ADJUSTMENT');

-- name: CorrectionReturns :many
SELECT ra.drop_item_id, ra.qty, ra.reason, pr.is_perishable
FROM return_allocations ra
JOIN drop_items di ON di.id = ra.drop_item_id
JOIN products pr ON pr.id = di.product_id
WHERE ra.dispute_id = @dispute_id;

-- name: BatchProducts :many
SELECT di.id, di.product_id FROM drop_items di WHERE di.id = ANY(@ids::uuid[]);

-- name: PaymentForLedger :one
SELECT pa.id, pa.amount, pa.method, pa.direction, pa.status, pa.paid_on, pa.partnership_id, st.number,
    p.store_org_id, p.consignor_org_id
FROM payments pa
JOIN settlements st ON st.id = pa.settlement_id
JOIN partnerships p ON p.id = pa.partnership_id
WHERE pa.id = @id;

-- name: FailedChargeForLedger :one
SELECT fd.id, fd.fee_amount, fd.status, fd.partnership_id, p.store_org_id, p.consignor_org_id, fd.recorded_at
FROM failed_deliveries fd JOIN partnerships p ON p.id = fd.partnership_id
WHERE fd.id = @id;

-- name: LockBatchCosts :many
SELECT drop_item_id, pool, qty, value FROM ledger_batch_costs
WHERE drop_item_id = ANY(@ids::uuid[])
ORDER BY drop_item_id, pool
FOR UPDATE;

-- name: UpsertBatchCost :exec
INSERT INTO ledger_batch_costs (drop_item_id, pool, organization_id, qty, value)
VALUES (@drop_item_id, @pool, @organization_id, @qty, @value)
ON CONFLICT (drop_item_id, pool) DO UPDATE SET qty = EXCLUDED.qty, value = EXCLUDED.value;

-- name: LockProductCost :one
SELECT product_id, qty, value, last_unit_cost FROM ledger_product_costs WHERE product_id = @product_id FOR UPDATE;

-- name: UpsertProductCost :exec
INSERT INTO ledger_product_costs (product_id, organization_id, qty, value, last_unit_cost)
VALUES (@product_id, @organization_id, @qty, @value, @last_unit_cost)
ON CONFLICT (product_id) DO UPDATE SET qty = EXCLUDED.qty, value = EXCLUDED.value, last_unit_cost = EXCLUDED.last_unit_cost;

-- name: NegativeProducts :many
SELECT pr.name, pc.qty FROM ledger_product_costs pc JOIN products pr ON pr.id = pc.product_id
WHERE pc.organization_id = @organization_id AND pc.qty < 0 ORDER BY pr.name;

-- name: ProductCosts :many
SELECT pr.id, pr.name, COALESCE(pc.qty, 0)::bigint AS qty, COALESCE(pc.value, 0)::bigint AS value,
    COALESCE(pc.last_unit_cost, 0)::bigint AS last_unit_cost, (r.product_id IS NOT NULL)::boolean AS has_recipe
FROM products pr
LEFT JOIN ledger_product_costs pc ON pc.product_id = pr.id
LEFT JOIN recipes r ON r.product_id = pr.id
WHERE pr.consignor_org_id = @organization_id AND NOT pr.is_archived
ORDER BY pr.name;

-- name: ProductOwner :one
SELECT consignor_org_id, name FROM products WHERE id = @id;

-- name: InsertMaterial :exec
INSERT INTO materials (id, organization_id, name, unit, kind, created_at)
VALUES (@id, @organization_id, @name, @unit, @kind, @created_at);

-- name: ListMaterials :many
SELECT id, name, unit, kind, qty, value FROM materials WHERE organization_id = @organization_id ORDER BY name;

-- name: LockMaterial :one
SELECT id, name, unit, kind, qty, value FROM materials WHERE id = @id AND organization_id = @organization_id FOR UPDATE;

-- name: UpdateMaterialStock :exec
UPDATE materials SET qty = @qty, value = @value WHERE id = @id;

-- name: UpsertRecipe :exec
INSERT INTO recipes (product_id, organization_id, yield, conversion_cost, updated_at)
VALUES (@product_id, @organization_id, @yield, @conversion_cost, @updated_at)
ON CONFLICT (product_id) DO UPDATE SET yield = EXCLUDED.yield, conversion_cost = EXCLUDED.conversion_cost,
    updated_at = EXCLUDED.updated_at;

-- name: DeleteRecipeItems :exec
DELETE FROM recipe_items WHERE product_id = @product_id;

-- name: InsertRecipeItem :exec
INSERT INTO recipe_items (product_id, material_id, qty, is_per_unit) VALUES (@product_id, @material_id, @qty, @is_per_unit);

-- name: GetRecipe :one
SELECT product_id, yield, conversion_cost FROM recipes WHERE product_id = @product_id AND organization_id = @organization_id;

-- name: RecipeItems :many
SELECT ri.material_id, ri.qty, ri.is_per_unit, m.name, m.unit, m.kind, m.qty AS stock_qty, m.value AS stock_value
FROM recipe_items ri JOIN materials m ON m.id = ri.material_id
WHERE ri.product_id = @product_id
ORDER BY m.name;

-- name: InsertProduction :exec
INSERT INTO productions (id, organization_id, product_id, batches, actual_yield, conversion_cost, total_cost, produced_on,
    created_by, created_at)
VALUES (@id, @organization_id, @product_id, @batches, @actual_yield, @conversion_cost, @total_cost, @produced_on,
    @created_by, @created_at);

-- name: InsertAsset :exec
INSERT INTO fixed_assets (id, organization_id, name, account_code, acquired_on, cost, residual, useful_months, method, created_at)
VALUES (@id, @organization_id, @name, @account_code, @acquired_on, @cost, @residual, @useful_months, @method, @created_at);

-- name: ListAssets :many
SELECT id, name, account_code, acquired_on, cost, residual, useful_months, method, disposed_on, disposal_proceeds
FROM fixed_assets WHERE organization_id = @organization_id ORDER BY acquired_on, name;

-- name: LockAsset :one
SELECT id, name, account_code, acquired_on, cost, residual, useful_months, method, disposed_on, disposal_proceeds
FROM fixed_assets WHERE id = @id AND organization_id = @organization_id FOR UPDATE;

-- name: DisposeAsset :exec
UPDATE fixed_assets SET disposed_on = @disposed_on, disposal_proceeds = @disposal_proceeds WHERE id = @id;

-- name: DepreciationPosted :one
SELECT EXISTS (
    SELECT 1 FROM journal_entries WHERE organization_id = @organization_id AND kind = 'DEPRECIATION' AND entry_date = @entry_date
);

-- name: BooksForDepreciation :many
SELECT b.organization_id FROM ledger_books b JOIN organizations o ON o.id = b.organization_id WHERE o.timezone = @timezone;

-- name: JastipPaymentForLedger :one
SELECT p.id, p.kind, p.amount, p.method, p.status, o.number, s.jastiper_org_id
FROM jastip_payments p
JOIN jastip_orders o ON o.id = p.order_id
JOIN jastip_sessions s ON s.id = o.session_id
WHERE p.id = @id;

-- name: JastipLineForLedger :one
SELECT l.id, l.line_total, l.status, o.number, s.jastiper_org_id, s.fee_model
FROM jastip_order_lines l
JOIN jastip_orders o ON o.id = l.order_id
JOIN jastip_sessions s ON s.id = o.session_id
WHERE l.id = @id;

-- name: JastipOrderForLedger :one
SELECT o.id, o.number, COALESCE(o.bill_goods, 0)::bigint AS goods, COALESCE(o.bill_fee, 0)::bigint AS fee,
    COALESCE(o.bill_shipping, 0)::bigint AS shipping, s.shipping_model, s.jastiper_org_id
FROM jastip_orders o JOIN jastip_sessions s ON s.id = o.session_id
WHERE o.id = @id;

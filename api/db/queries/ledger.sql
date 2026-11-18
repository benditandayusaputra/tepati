-- name: GetOwnedOrganization :one
SELECT o.id, o.type, o.name, o.timezone FROM organizations o
JOIN memberships m ON m.organization_id = o.id
WHERE m.user_id = @user_id AND m.role = 'OWNER' AND m.is_active;

-- name: GetBook :one
SELECT b.organization_id, b.role, b.started_on, b.taxpayer_form, b.depreciation_method, b.capitalization_threshold,
    b.target_margin_bps, o.timezone, o.name, o.address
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
SELECT month FROM ledger_periods WHERE organization_id = @organization_id AND reopened_at IS NULL ORDER BY month;

-- name: ListEntries :many
SELECT e.id, e.number, e.entry_date, e.kind, e.source_type, e.source_number, e.confirmation, e.description, e.reverses_id,
    EXISTS (SELECT 1 FROM journal_entries r WHERE r.reverses_id = e.id)::boolean AS is_reversed
FROM journal_entries e
WHERE e.organization_id = @organization_id AND e.entry_date BETWEEN @from_date AND @to_date
    AND (@query::text = '' OR e.number ILIKE '%' || @query::text || '%'
        OR e.description ILIKE '%' || @query::text || '%' OR e.source_number ILIKE '%' || @query::text || '%')
ORDER BY e.entry_date DESC, e.number DESC
LIMIT @page_limit OFFSET @page_offset;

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
WHERE e.organization_id = @organization_id
    AND (l.account_code = @account_code::text OR l.account_code LIKE @account_code::text || '.%')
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

-- name: ClosePeriod :execrows
INSERT INTO ledger_periods (organization_id, month, closed_at, closed_by)
VALUES (@organization_id, @month, @closed_at, @closed_by)
ON CONFLICT (organization_id, month) DO UPDATE
SET closed_at = EXCLUDED.closed_at, closed_by = EXCLUDED.closed_by,
    reopened_at = NULL, reopened_by = NULL, reopen_reason = NULL
WHERE ledger_periods.reopened_at IS NOT NULL;

-- name: ListPeriods :many
SELECT month, closed_at, reopened_at, reopen_reason FROM ledger_periods
WHERE organization_id = @organization_id ORDER BY month DESC;

-- name: ReopenPeriod :execrows
UPDATE ledger_periods SET reopened_at = @reopened_at, reopened_by = @reopened_by, reopen_reason = @reopen_reason
WHERE ledger_periods.organization_id = @organization_id AND ledger_periods.month = @month AND ledger_periods.reopened_at IS NULL
    AND ledger_periods.month = (SELECT max(lp.month) FROM ledger_periods lp WHERE lp.organization_id = @organization_id AND lp.reopened_at IS NULL);

-- name: OperationalWarnings :one
SELECT
    (SELECT count(*) FROM drops d JOIN partnerships p ON p.id = d.partnership_id
        WHERE d.status = 'IN_TRANSIT' AND @organization_id::uuid IN (p.consignor_org_id, p.store_org_id))::bigint AS goods_in_transit,
    (SELECT count(*) FROM disputes dp JOIN partnerships p ON p.id = dp.partnership_id
        WHERE dp.status IN ('OPEN', 'COUNTERED', 'ESCALATED') AND @organization_id::uuid IN (p.consignor_org_id, p.store_org_id))::bigint AS open_disputes;

-- name: CustomAccounts :many
SELECT code, parent_code, name, is_active FROM ledger_accounts WHERE organization_id = @organization_id ORDER BY code;

-- name: LastSubaccountSuffix :one
SELECT COALESCE(max(split_part(code, '.', 2)::integer), 0)::integer AS last_suffix
FROM ledger_accounts WHERE organization_id = @organization_id AND parent_code = @parent_code::text;

-- name: InsertSubaccount :exec
INSERT INTO ledger_accounts (organization_id, code, parent_code, name, is_active, created_at, updated_at)
VALUES (@organization_id, @code, @parent_code::text, @name, true, @created_at, @created_at);

-- name: SaveAccountName :exec
INSERT INTO ledger_accounts (organization_id, code, parent_code, name, is_active, created_at, updated_at)
VALUES (@organization_id, @code, NULL, @name, true, @updated_at, @updated_at)
ON CONFLICT (organization_id, code) DO UPDATE SET name = EXCLUDED.name, updated_at = EXCLUDED.updated_at;

-- name: DeactivateSubaccount :execrows
UPDATE ledger_accounts SET is_active = false, updated_at = @updated_at
WHERE organization_id = @organization_id AND code = @code AND parent_code IS NOT NULL;

-- name: ActivateSubaccount :execrows
UPDATE ledger_accounts SET is_active = true, updated_at = @updated_at
WHERE organization_id = @organization_id AND code = @code AND parent_code IS NOT NULL;

-- name: PostedDepreciation :many
SELECT asset_id, month FROM depreciation_lines
WHERE organization_id = @organization_id
ORDER BY month, asset_id;

-- name: InsertDepreciationLine :exec
INSERT INTO depreciation_lines (asset_id, organization_id, month, amount, entry_id, created_at)
VALUES (@asset_id, @organization_id, @month, @amount, @entry_id, @created_at);

-- name: CountEntries :one
SELECT count(*)::bigint FROM journal_entries e
WHERE e.organization_id = @organization_id AND e.entry_date BETWEEN @from_date AND @to_date
    AND (@query::text = '' OR e.number ILIKE '%' || @query::text || '%'
        OR e.description ILIKE '%' || @query::text || '%' OR e.source_number ILIKE '%' || @query::text || '%');

-- name: CashEntryLines :many
SELECT e.id AS entry_id, e.kind, l.account_code, l.debit, l.credit
FROM journal_lines l JOIN journal_entries e ON e.id = l.entry_id
WHERE e.organization_id = @organization_id AND e.entry_date BETWEEN @from_date AND @to_date
    AND EXISTS (
        SELECT 1 FROM journal_lines c
        WHERE c.entry_id = e.id AND split_part(c.account_code, '.', 1) = ANY(@cash_accounts::text[])
    )
ORDER BY e.entry_date, e.number, l.line_no;

-- name: OpenItemLines :many
SELECT split_part(l.account_code, '.', 1)::text AS account_code, l.partnership_id, e.source_type, e.source_number,
    e.entry_date, l.debit, l.credit
FROM journal_lines l JOIN journal_entries e ON e.id = l.entry_id
WHERE e.organization_id = @organization_id AND e.entry_date <= @as_of
    AND split_part(l.account_code, '.', 1) = ANY(@accounts::text[])
ORDER BY e.entry_date, e.number, l.line_no;

-- name: MonthlyAccountTotals :many
SELECT date_trunc('month', e.entry_date)::date AS month, l.account_code,
    COALESCE(sum(l.debit), 0)::bigint AS debit, COALESCE(sum(l.credit), 0)::bigint AS credit
FROM journal_lines l JOIN journal_entries e ON e.id = l.entry_id
WHERE e.organization_id = @organization_id AND e.entry_date BETWEEN @from_date AND @to_date
GROUP BY 1, 2
ORDER BY 1, 2;

-- name: DepositsBySession :many
SELECT s.code, s.title, sum(l.credit - l.debit)::bigint AS amount
FROM journal_lines l
JOIN journal_entries e ON e.id = l.entry_id
JOIN jastip_orders o ON o.number = e.source_number
JOIN jastip_sessions s ON s.id = o.session_id AND s.jastiper_org_id = e.organization_id
WHERE e.organization_id = @organization_id AND e.entry_date <= @as_of
    AND e.source_type LIKE 'JASTIP_%' AND split_part(l.account_code, '.', 1) = '2104'
GROUP BY s.code, s.title
HAVING sum(l.credit - l.debit) <> 0
ORDER BY s.code;

-- name: ConsignedGoods :many
SELECT c.name AS consignor_name, sum(sm.qty)::bigint AS units, sum(sm.qty * di.retail_price)::bigint AS retail_value
FROM stock_movements sm
JOIN drop_items di ON di.id = sm.drop_item_id
JOIN partnerships p ON p.id = sm.partnership_id
JOIN organizations c ON c.id = p.consignor_org_id
WHERE p.store_org_id = @organization_id AND sm.occurred_at < @before_at::timestamptz
GROUP BY c.id, c.name
HAVING sum(sm.qty) <> 0
ORDER BY c.name;

-- name: GetAsset :one
SELECT id, name, account_code, acquired_on, cost, residual, useful_months, method, disposed_on, disposal_proceeds
FROM fixed_assets WHERE id = @id AND organization_id = @organization_id;

-- name: GetMaterial :one
SELECT id, name, unit, kind, qty, value FROM materials WHERE id = @id AND organization_id = @organization_id;

-- name: InsertMovement :exec
INSERT INTO material_movements (id, organization_id, material_id, kind, qty, value, packs, pack_content, production_id,
    entry_id, occurred_on, created_at)
VALUES (@id, @organization_id, @material_id, @kind, @qty, @value, @packs, @pack_content, @production_id,
    @entry_id, @occurred_on, @created_at);

-- name: ListMovements :many
SELECT id, kind, qty, value, packs, pack_content, production_id, entry_id, occurred_on
FROM material_movements
WHERE material_id = @material_id AND organization_id = @organization_id
ORDER BY created_at, id;

-- name: TaxRecords :many
SELECT t.month, t.tax_amount, t.paid_on, t.paid_amount, t.ntpn,
    EXISTS (SELECT 1 FROM journal_entries r WHERE r.reverses_id = t.estimate_entry_id)::boolean AS is_estimate_reversed,
    (t.payment_entry_id IS NOT NULL
        AND NOT EXISTS (SELECT 1 FROM journal_entries r WHERE r.reverses_id = t.payment_entry_id))::boolean AS is_paid
FROM tax_estimates t
WHERE t.organization_id = @organization_id AND t.month BETWEEN @from_month AND @to_month
ORDER BY t.month;

-- name: InsertTaxEstimate :exec
INSERT INTO tax_estimates (organization_id, month, gross_revenue, cumulative_before, taxable_base, tax_amount,
    estimate_entry_id, created_at)
VALUES (@organization_id, @month, @gross_revenue, @cumulative_before, @taxable_base, @tax_amount,
    @estimate_entry_id, @created_at);

-- name: MarkTaxPaid :execrows
UPDATE tax_estimates
SET paid_on = @paid_on, paid_amount = @paid_amount, ntpn = @ntpn, payment_entry_id = @payment_entry_id, paid_at = @paid_at
WHERE tax_estimates.organization_id = @organization_id AND tax_estimates.month = @month
    AND (tax_estimates.payment_entry_id IS NULL
        OR EXISTS (SELECT 1 FROM journal_entries r WHERE r.reverses_id = tax_estimates.payment_entry_id));

-- name: JastipEndingForLedger :one
SELECT o.number, s.jastiper_org_id, s.fee_model, o.default_fee, o.default_compensation,
    COALESCE((SELECT sum(l.line_total) FROM jastip_order_lines l
        WHERE l.order_id = o.id AND l.status = 'BOUGHT'), 0)::bigint AS goods_bought
FROM jastip_orders o JOIN jastip_sessions s ON s.id = o.session_id
WHERE o.id = @id;

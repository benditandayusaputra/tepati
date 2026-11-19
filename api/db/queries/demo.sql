-- name: ResetAllData :exec
SELECT demo_reset();

-- name: MarkDemoUser :exec
UPDATE users SET is_demo = true WHERE id = @id;

-- name: MarkDemoOrganization :exec
UPDATE organizations SET is_demo = true WHERE id = @id;

-- name: LatestOpenSettlement :one
SELECT id, (amount_due - paid_total)::bigint AS remaining FROM settlements
WHERE partnership_id = @partnership_id AND status IN ('ISSUED', 'PARTIALLY_PAID')
ORDER BY issued_at DESC, id DESC
LIMIT 1;

-- name: CurrentStock :one
SELECT COALESCE(sum(qty), 0)::integer FROM stock_movements WHERE partnership_id = @partnership_id AND product_id = @product_id;

-- name: DisputeOfSubject :one
SELECT id FROM disputes WHERE subject_id = @subject_id ORDER BY created_at DESC, id DESC LIMIT 1;

-- name: SetProductPhoto :exec
UPDATE products SET photo_file_id = @photo_file_id WHERE id = @id;

-- name: SetProductPrices :exec
UPDATE products SET suggested_retail_price = @retail_price::bigint, suggested_deposit_price = @deposit_price::bigint WHERE id = @id;

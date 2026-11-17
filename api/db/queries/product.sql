-- name: GetOwnedOrganization :one
SELECT o.id, o.type, o.slug, o.name FROM organizations o
JOIN memberships m ON m.organization_id = o.id
WHERE m.user_id = @user_id AND m.role = 'OWNER' AND m.is_active;

-- name: GetCategory :one
SELECT code, name, is_food FROM categories WHERE code = @code;

-- name: CountSkusWithPrefix :one
SELECT count(*) FROM products WHERE consignor_org_id = @consignor_org_id AND sku LIKE @prefix::text || '-%';

-- name: InsertProduct :exec
INSERT INTO products (
    id, consignor_org_id, sku, name, category_code, unit, description, composition, net_content, photo_file_id,
    suggested_retail_price, suggested_deposit_price, shelf_life_days, is_perishable, created_at, updated_at
) VALUES (
    @id, @consignor_org_id, @sku, @name, @category_code, @unit, @description, @composition, @net_content, @photo_file_id,
    @suggested_retail_price, @suggested_deposit_price, @shelf_life_days, @is_perishable, @created_at, @created_at
);

-- name: UpdateProduct :execrows
UPDATE products SET
    sku = @sku, name = @name, category_code = @category_code, unit = @unit, description = @description,
    composition = @composition, net_content = @net_content, photo_file_id = @photo_file_id,
    suggested_retail_price = @suggested_retail_price, suggested_deposit_price = @suggested_deposit_price,
    shelf_life_days = @shelf_life_days, is_perishable = @is_perishable, updated_at = @updated_at
WHERE id = @id AND consignor_org_id = @consignor_org_id;

-- name: SetProductArchived :execrows
UPDATE products SET is_archived = @is_archived, is_seeking_stores = is_seeking_stores AND NOT @is_archived, updated_at = @updated_at
WHERE id = @id AND consignor_org_id = @consignor_org_id;

-- name: SetProductSeeking :execrows
UPDATE products SET is_seeking_stores = @is_seeking_stores, updated_at = @updated_at
WHERE id = @id AND consignor_org_id = @consignor_org_id AND NOT is_archived;

-- name: GetProduct :one
SELECT p.*, c.name AS category_name, o.slug AS consignor_slug FROM products p
JOIN categories c ON c.code = p.category_code
JOIN organizations o ON o.id = p.consignor_org_id
WHERE p.id = @id AND p.consignor_org_id = @consignor_org_id;

-- name: ListProducts :many
SELECT p.*, c.name AS category_name, o.slug AS consignor_slug FROM products p
JOIN categories c ON c.code = p.category_code
JOIN organizations o ON o.id = p.consignor_org_id
WHERE p.consignor_org_id = @consignor_org_id
    AND (@include_archived::boolean OR NOT p.is_archived)
    AND (@query::text = '' OR p.name ILIKE '%' || @query::text || '%' OR p.sku ILIKE '%' || @query::text || '%'
        OR word_similarity(@query::text, p.name) > 0.4)
ORDER BY p.is_archived, p.name;

-- name: GetPublicProduct :one
SELECT p.*, c.name AS category_name, o.slug AS consignor_slug, o.name AS consignor_name, o.city_code,
    ci.name AS city_name, cp.nib, cp.distribution_permit, cp.halal_certificate
FROM products p
JOIN categories c ON c.code = p.category_code
JOIN organizations o ON o.id = p.consignor_org_id
JOIN cities ci ON ci.code = o.city_code
LEFT JOIN consignor_profiles cp ON cp.organization_id = o.id
WHERE o.slug = @slug AND p.sku = @sku AND NOT p.is_archived AND o.status = 'ACTIVE';

-- name: ListStoresSellingProduct :many
SELECT DISTINCT s.id, s.name, s.slug, s.address, ci.name AS city_name FROM agreement_items ai
JOIN agreements a ON a.id = ai.agreement_id AND a.status = 'ACTIVE'
JOIN partnerships pa ON pa.id = a.partnership_id AND pa.status IN ('ACTIVE', 'ENDING') AND pa.show_on_public
JOIN organizations s ON s.id = pa.store_org_id AND s.status = 'ACTIVE'
JOIN cities ci ON ci.code = s.city_code
WHERE ai.product_id = @product_id AND NOT ai.is_discontinued
    AND (SELECT COALESCE(sum(m.qty), 0) FROM stock_movements m WHERE m.partnership_id = pa.id AND m.product_id = ai.product_id) > 0
ORDER BY s.name;

-- name: FileIsOwnedBy :one
SELECT EXISTS (
    SELECT 1 FROM files WHERE id = @id AND owner_user_id = @owner_user_id AND purpose = 'PRODUCT_PHOTO'
);

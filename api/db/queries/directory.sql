-- name: GetViewer :one
SELECT o.id, o.type, (o.location IS NOT NULL)::boolean AS has_location,
    COALESCE(ST_Y(o.location::geometry), 0)::float8 AS latitude, COALESCE(ST_X(o.location::geometry), 0)::float8 AS longitude,
    COALESCE(cp.delivery_radius_km, 0)::integer AS delivery_radius_km,
    COALESCE(cp.target_store_kinds, '{}')::text[] AS target_store_kinds,
    ARRAY(
        SELECT DISTINCT p.category_code FROM products p WHERE p.consignor_org_id = o.id AND NOT p.is_archived
    )::text[] AS product_categories
FROM organizations o
JOIN memberships m ON m.organization_id = o.id
LEFT JOIN consignor_profiles cp ON cp.organization_id = o.id
WHERE m.user_id = @user_id AND m.role = 'OWNER' AND m.is_active;

-- name: GetCityCenter :one
SELECT ST_Y(center::geometry)::float8 AS latitude, ST_X(center::geometry)::float8 AS longitude FROM cities WHERE code = @code;

-- name: SearchStores :many
WITH found AS (
    SELECT o.id, o.name, o.slug, o.whatsapp, o.description, o.city_code, ci.name AS city_name, o.logo_file_id, o.last_active_at, o.created_at,
        COALESCE(sp.store_kind, '')::text AS store_kind, sp.commission_min_bps, sp.commission_max_bps,
        sp.accepted_models,
        (o.location_public IS NOT NULL)::boolean AS has_location,
        COALESCE(ST_Y(o.location_public::geometry), 0)::float8 AS latitude,
        COALESCE(ST_X(o.location_public::geometry), 0)::float8 AS longitude,
        ARRAY(SELECT op.file_id FROM org_photos op WHERE op.organization_id = o.id ORDER BY op.position)::uuid[] AS photo_file_ids,
        ARRAY(
            SELECT sac.category_code FROM store_accepted_categories sac WHERE sac.organization_id = o.id ORDER BY sac.category_code
        )::text[] AS categories,
        COALESCE(
            CASE WHEN @has_origin::boolean THEN ST_Distance(
                o.location_public, ST_SetSRID(ST_MakePoint(@origin_longitude::float8, @origin_latitude::float8), 4326)::geography
            ) END,
            -1
        )::float8 AS distance_m,
        (o.id = @viewer_org_id::uuid)::boolean AS is_own,
        EXISTS (
            SELECT 1 FROM partnerships pa
            WHERE pa.store_org_id = o.id AND pa.consignor_org_id = @viewer_org_id::uuid AND pa.status IN ('ACTIVE', 'ENDING')
        )::boolean AS is_partner
    FROM organizations o
    JOIN store_profiles sp ON sp.organization_id = o.id
    JOIN cities ci ON ci.code = o.city_code
    WHERE o.type = 'STORE' AND o.status = 'ACTIVE' AND o.is_listed
        AND (@query::text = '' OR o.name ILIKE '%' || @query::text || '%' OR o.description ILIKE '%' || @query::text || '%'
            OR word_similarity(@query::text, o.name) > 0.35)
        AND (@category::text = '' OR EXISTS (
            SELECT 1 FROM store_accepted_categories sac WHERE sac.organization_id = o.id AND sac.category_code = @category::text
        ))
        AND (@store_kind::text = '' OR sp.store_kind = @store_kind::text)
        AND (@model::text = '' OR @model::text = ANY(sp.accepted_models))
)
SELECT * FROM found
WHERE @radius_m::float8 <= 0 OR (distance_m >= 0 AND distance_m <= @radius_m::float8)
ORDER BY (distance_m < 0), distance_m, city_name, created_at DESC, id
LIMIT @page_size::integer OFFSET @page_offset::integer;

-- name: SearchConsignors :many
WITH found AS (
    SELECT o.id, o.name, o.slug, o.whatsapp, o.description, ci.name AS city_name, o.logo_file_id, o.created_at,
        (o.location_public IS NOT NULL)::boolean AS has_location,
        COALESCE(ST_Y(o.location_public::geometry), 0)::float8 AS latitude,
        COALESCE(ST_X(o.location_public::geometry), 0)::float8 AS longitude,
        (COALESCE(cp.distribution_permit, '') <> '')::boolean AS has_distribution_permit,
        (COALESCE(cp.halal_certificate, '') <> '')::boolean AS has_halal_certificate,
        COALESCE(cp.can_send_samples, false)::boolean AS can_send_samples,
        ARRAY(
            SELECT DISTINCT p.category_code FROM products p WHERE p.consignor_org_id = o.id AND NOT p.is_archived
        )::text[] AS categories,
        ARRAY(
            SELECT p.name FROM products p WHERE p.consignor_org_id = o.id AND NOT p.is_archived
            ORDER BY p.is_seeking_stores DESC, p.name LIMIT 6
        )::text[] AS product_names,
        (SELECT count(*) FROM products p WHERE p.consignor_org_id = o.id AND NOT p.is_archived)::integer AS product_count,
        (SELECT COALESCE(min(p.suggested_retail_price), 0) FROM products p
            WHERE p.consignor_org_id = o.id AND NOT p.is_archived)::bigint AS price_min,
        (SELECT COALESCE(max(p.suggested_retail_price), 0) FROM products p
            WHERE p.consignor_org_id = o.id AND NOT p.is_archived)::bigint AS price_max,
        (
            ARRAY(SELECT op.file_id FROM org_photos op WHERE op.organization_id = o.id ORDER BY op.position)
            || ARRAY(
                SELECT p.photo_file_id FROM products p
                WHERE p.consignor_org_id = o.id AND NOT p.is_archived AND p.photo_file_id IS NOT NULL
                ORDER BY p.is_seeking_stores DESC, p.name LIMIT 4
            )
        )::uuid[] AS photo_file_ids,
        COALESCE(
            CASE WHEN @has_origin::boolean THEN ST_Distance(
                o.location_public, ST_SetSRID(ST_MakePoint(@origin_longitude::float8, @origin_latitude::float8), 4326)::geography
            ) END,
            -1
        )::float8 AS distance_m,
        (o.id = @viewer_org_id::uuid)::boolean AS is_own,
        EXISTS (
            SELECT 1 FROM partnerships pa
            WHERE pa.consignor_org_id = o.id AND pa.store_org_id = @viewer_org_id::uuid AND pa.status IN ('ACTIVE', 'ENDING')
        )::boolean AS is_partner
    FROM organizations o
    JOIN cities ci ON ci.code = o.city_code
    LEFT JOIN consignor_profiles cp ON cp.organization_id = o.id
    WHERE o.type = 'CONSIGNOR' AND o.status = 'ACTIVE' AND o.is_listed
        AND (@query::text = '' OR o.name ILIKE '%' || @query::text || '%' OR o.description ILIKE '%' || @query::text || '%'
            OR word_similarity(@query::text, o.name) > 0.35
            OR EXISTS (
                SELECT 1 FROM products p WHERE p.consignor_org_id = o.id AND NOT p.is_archived AND p.name ILIKE '%' || @query::text || '%'
            ))
        AND (@category::text = '' OR EXISTS (
            SELECT 1 FROM products p WHERE p.consignor_org_id = o.id AND NOT p.is_archived AND p.category_code = @category::text
        ))
        AND (NOT @halal_only::boolean OR COALESCE(cp.halal_certificate, '') <> '')
        AND (NOT @permit_only::boolean OR COALESCE(cp.distribution_permit, '') <> '')
)
SELECT * FROM found
WHERE @radius_m::float8 <= 0 OR (distance_m >= 0 AND distance_m <= @radius_m::float8)
ORDER BY (distance_m < 0), distance_m, city_name, created_at DESC, id
LIMIT @page_size::integer OFFSET @page_offset::integer;

-- name: PublicStore :one
SELECT o.id, o.name, o.slug, o.description, o.address, o.district, ci.name AS city_name,
    o.whatsapp, o.logo_file_id, o.created_at,
    ARRAY(SELECT op.file_id FROM org_photos op WHERE op.organization_id = o.id ORDER BY op.position)::uuid[] AS photo_file_ids,
    (o.location_public IS NOT NULL)::boolean AS has_location,
    COALESCE(ST_Y(o.location_public::geometry), 0)::float8 AS latitude,
    COALESCE(ST_X(o.location_public::geometry), 0)::float8 AS longitude,
    (SELECT count(*) FROM partnerships pa WHERE pa.store_org_id = o.id AND pa.status IN ('ACTIVE', 'ENDING'))::integer AS partner_count,
    COALESCE(sp.store_kind, '')::text AS store_kind, sp.commission_min_bps, sp.commission_max_bps,
    COALESCE(sp.accepted_models, '{}')::text[] AS accepted_models, COALESCE(sp.consignor_requirements, '')::text AS consignor_requirements,
    ARRAY(
        SELECT ca.name FROM store_accepted_categories sac JOIN categories ca ON ca.code = sac.category_code
        WHERE sac.organization_id = o.id ORDER BY ca.position
    )::text[] AS categories
FROM organizations o
LEFT JOIN store_profiles sp ON sp.organization_id = o.id
JOIN cities ci ON ci.code = o.city_code
WHERE o.slug = @slug AND o.type = 'STORE' AND o.status = 'ACTIVE' AND o.is_listed;

-- name: PublicConsignor :one
SELECT o.id, o.name, o.slug, o.description, o.district, ci.name AS city_name,
    (COALESCE(cp.nib, '') <> '')::boolean AS has_nib,
    (COALESCE(cp.distribution_permit, '') <> '')::boolean AS has_distribution_permit,
    (COALESCE(cp.halal_certificate, '') <> '')::boolean AS has_halal_certificate,
    (SELECT count(*) FROM partnerships pa WHERE pa.consignor_org_id = o.id AND pa.status IN ('ACTIVE', 'ENDING'))::integer AS partner_count,
    o.whatsapp, o.logo_file_id, o.created_at,
    ARRAY(SELECT op.file_id FROM org_photos op WHERE op.organization_id = o.id ORDER BY op.position)::uuid[] AS photo_file_ids,
    (o.location_public IS NOT NULL)::boolean AS has_location,
    COALESCE(ST_Y(o.location_public::geometry), 0)::float8 AS latitude,
    COALESCE(ST_X(o.location_public::geometry), 0)::float8 AS longitude,
    COALESCE(cp.can_send_samples, false)::boolean AS can_send_samples,
    COALESCE(cp.delivery_radius_km, 0)::integer AS delivery_radius_km,
    ARRAY(
        SELECT ca.name FROM categories ca
        WHERE EXISTS (SELECT 1 FROM products p WHERE p.consignor_org_id = o.id AND NOT p.is_archived AND p.category_code = ca.code)
        ORDER BY ca.position
    )::text[] AS categories
FROM organizations o
JOIN cities ci ON ci.code = o.city_code
LEFT JOIN consignor_profiles cp ON cp.organization_id = o.id
WHERE o.slug = @slug AND o.type = 'CONSIGNOR' AND o.status = 'ACTIVE' AND o.is_listed;

-- name: PublicProductsOf :many
SELECT p.name, p.sku, p.unit, p.description, p.suggested_retail_price, p.photo_file_id, ca.name AS category_name
FROM products p
JOIN categories ca ON ca.code = p.category_code
WHERE p.consignor_org_id = @consignor_org_id AND NOT p.is_archived
ORDER BY p.is_seeking_stores DESC, p.name, p.sku;

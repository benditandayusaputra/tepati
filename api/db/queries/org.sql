-- name: GetProvince :one
SELECT * FROM provinces WHERE code = @code;

-- name: GetCity :one
SELECT code, province_code, name FROM cities WHERE code = @code;

-- name: ListProvinces :many
SELECT * FROM provinces ORDER BY name;

-- name: ListCitiesOfProvince :many
SELECT code, province_code, name FROM cities WHERE province_code = @province_code ORDER BY name;

-- name: ListCategories :many
SELECT * FROM categories ORDER BY position;

-- name: ListSlugsLike :many
SELECT slug FROM organizations WHERE slug = @base::text OR slug LIKE @base::text || '-%';

-- name: CreateOrganization :exec
INSERT INTO organizations (id, type, name, slug, description, whatsapp, address, province_code, city_code, district, timezone, last_active_at, created_at, updated_at)
VALUES (@id, @type, @name, @slug, @description, @whatsapp, @address, @province_code, @city_code, @district, @timezone, @created_at, @created_at, @created_at);

-- name: CreateMembership :exec
INSERT INTO memberships (organization_id, user_id, role, created_at) VALUES (@organization_id, @user_id, 'OWNER', @created_at);

-- name: GetOwnedOrganization :one
SELECT o.id, o.type, o.name, o.slug, o.description, o.whatsapp, o.address, o.province_code, o.city_code, o.district,
       o.timezone, o.logo_file_id, o.is_listed, o.status,
       COALESCE(ST_Y(o.location::geometry), 0)::float8 AS latitude, COALESCE(ST_X(o.location::geometry), 0)::float8 AS longitude,
       (o.location IS NOT NULL)::boolean AS has_location,
       c.name AS city_name, p.name AS province_name
FROM organizations o
JOIN memberships m ON m.organization_id = o.id AND m.is_active
JOIN cities c ON c.code = o.city_code
JOIN provinces p ON p.code = o.province_code
WHERE m.user_id = @user_id;

-- name: UpdateOrganizationBase :exec
UPDATE organizations
SET name = @name, description = @description, whatsapp = @whatsapp, address = @address,
    province_code = @province_code, city_code = @city_code, district = @district, timezone = @timezone, updated_at = @updated_at
WHERE id = @id;

-- name: SetOrganizationLocation :exec
UPDATE organizations
SET location = ST_SetSRID(ST_MakePoint(@longitude::float8, @latitude::float8), 4326)::geography,
    location_public = ST_SetSRID(ST_MakePoint(@public_longitude::float8, @public_latitude::float8), 4326)::geography,
    updated_at = @updated_at
WHERE id = @id;

-- name: SetOrganizationLogo :exec
UPDATE organizations SET logo_file_id = @logo_file_id, updated_at = @updated_at WHERE id = @id;

-- name: SetOrganizationListed :exec
UPDATE organizations SET is_listed = @is_listed, updated_at = @updated_at WHERE id = @id;

-- name: GetUserFilePurpose :one
SELECT purpose FROM files WHERE id = @id AND owner_user_id = @owner_user_id;

-- name: UpsertStoreProfile :exec
INSERT INTO store_profiles (organization_id, store_kind, accepted_models, commission_min_bps, commission_max_bps, consignor_requirements, updated_at)
VALUES (@organization_id, @store_kind, @accepted_models, @commission_min_bps, @commission_max_bps, @consignor_requirements, @updated_at)
ON CONFLICT (organization_id) DO UPDATE SET
    store_kind = EXCLUDED.store_kind, accepted_models = EXCLUDED.accepted_models,
    commission_min_bps = EXCLUDED.commission_min_bps, commission_max_bps = EXCLUDED.commission_max_bps,
    consignor_requirements = EXCLUDED.consignor_requirements, updated_at = EXCLUDED.updated_at;

-- name: GetStoreProfile :one
SELECT * FROM store_profiles WHERE organization_id = @organization_id;

-- name: DeleteStoreCategories :exec
DELETE FROM store_accepted_categories WHERE organization_id = @organization_id;

-- name: InsertStoreCategory :exec
INSERT INTO store_accepted_categories (organization_id, category_code) VALUES (@organization_id, @category_code);

-- name: ListStoreCategories :many
SELECT category_code FROM store_accepted_categories WHERE organization_id = @organization_id ORDER BY category_code;

-- name: UpsertConsignorProfile :exec
INSERT INTO consignor_profiles (organization_id, delivery_radius_km, delivery_weekdays, target_store_kinds, nib, distribution_permit, halal_certificate, can_send_samples, updated_at)
VALUES (@organization_id, @delivery_radius_km, @delivery_weekdays, @target_store_kinds, @nib, @distribution_permit, @halal_certificate, @can_send_samples, @updated_at)
ON CONFLICT (organization_id) DO UPDATE SET
    delivery_radius_km = EXCLUDED.delivery_radius_km, delivery_weekdays = EXCLUDED.delivery_weekdays,
    target_store_kinds = EXCLUDED.target_store_kinds, nib = EXCLUDED.nib, distribution_permit = EXCLUDED.distribution_permit,
    halal_certificate = EXCLUDED.halal_certificate, can_send_samples = EXCLUDED.can_send_samples, updated_at = EXCLUDED.updated_at;

-- name: GetConsignorProfile :one
SELECT * FROM consignor_profiles WHERE organization_id = @organization_id;

-- name: UpsertJastiperProfile :exec
INSERT INTO jastiper_profiles (organization_id, home_city_code, frequent_city_codes, categories, bio, tier_since, updated_at)
VALUES (@organization_id, @home_city_code, @frequent_city_codes, @categories, @bio, @updated_at, @updated_at)
ON CONFLICT (organization_id) DO UPDATE SET
    home_city_code = EXCLUDED.home_city_code, frequent_city_codes = EXCLUDED.frequent_city_codes,
    categories = EXCLUDED.categories, bio = EXCLUDED.bio, updated_at = EXCLUDED.updated_at;

-- name: GetJastiperProfile :one
SELECT * FROM jastiper_profiles WHERE organization_id = @organization_id;

-- name: ListOrgPhotos :many
SELECT file_id, position FROM org_photos WHERE organization_id = @organization_id ORDER BY position;

-- name: InsertOrgPhoto :exec
INSERT INTO org_photos (organization_id, file_id, position, created_at) VALUES (@organization_id, @file_id, @position, @created_at);

-- name: DeleteOrgPhoto :execrows
DELETE FROM org_photos WHERE organization_id = @organization_id AND file_id = @file_id;

-- name: InsertPaymentMethod :exec
INSERT INTO payment_methods (id, organization_id, method, bank_name, account_number_enc, account_holder, qris_file_id, note, changed_at, cooling_until, created_at)
VALUES (@id, @organization_id, @method, @bank_name, @account_number_enc, @account_holder, @qris_file_id, @note, @changed_at, @cooling_until, @changed_at);

-- name: ListActivePaymentMethods :many
SELECT * FROM payment_methods WHERE organization_id = @organization_id AND is_active ORDER BY created_at;

-- name: DeactivatePaymentMethod :execrows
UPDATE payment_methods SET is_active = false WHERE id = @id AND organization_id = @organization_id AND is_active;

-- name: GetOwnerContact :one
SELECT u.id, u.email, u.full_name, u.email_verified_at, u.is_demo
FROM users u JOIN memberships m ON m.user_id = u.id AND m.role = 'OWNER'
WHERE m.organization_id = @organization_id;

-- name: CountActiveProducts :one
SELECT count(*) FROM products WHERE consignor_org_id = @consignor_org_id AND NOT is_archived;

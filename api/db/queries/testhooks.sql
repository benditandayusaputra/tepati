-- name: InsertPartnership :exec
INSERT INTO partnerships (id, consignor_org_id, store_org_id, status, started_at, created_at)
VALUES (@id, @consignor_org_id, @store_org_id, 'ACTIVE', @created_at, @created_at);

-- name: InsertAgreement :exec
INSERT INTO agreements (id, partnership_id, version, status, notice_cutoff_days, notice_cutoff_time, created_at)
VALUES (@id, @partnership_id, 1, 'ACTIVE', @notice_cutoff_days, @notice_cutoff_time, @created_at);

-- name: InsertProduct :exec
INSERT INTO products (id, consignor_org_id, sku, name, category_code, unit, shelf_life_days, is_perishable, created_at, updated_at)
VALUES (@id, @consignor_org_id, @sku, @name, @category_code, @unit, @shelf_life_days, @is_perishable, @created_at, @created_at);

-- name: InsertAgreementItem :exec
INSERT INTO agreement_items (id, agreement_id, product_id, pricing_model, retail_price, deposit_price, commission_bps)
VALUES (@id, @agreement_id, @product_id, @pricing_model, @retail_price, @deposit_price, @commission_bps);

-- name: SetAgreementSchedule :exec
UPDATE agreements SET settlement_schedule = @settlement_schedule, payment_term_days = @payment_term_days
WHERE partnership_id = @partnership_id AND status = 'ACTIVE';

-- name: SetDailySchedule :exec
UPDATE agreements SET settlement_schedule = 'DAILY', settlement_cutoff_minute = @settlement_cutoff_minute
WHERE partnership_id = @partnership_id AND status = 'ACTIVE';

-- name: ActiveAgreementID :one
SELECT id FROM agreements WHERE partnership_id = @partnership_id AND status = 'ACTIVE';

-- name: SetOrganizationLocation :exec
UPDATE organizations
SET location = ST_SetSRID(ST_MakePoint(@longitude::float8, @latitude::float8), 4326)::geography,
    location_public = ST_SetSRID(ST_MakePoint(@longitude::float8, @latitude::float8), 4326)::geography,
    is_listed = @is_listed
WHERE id = @id;

-- name: InsertStoreProfile :exec
INSERT INTO store_profiles (organization_id, store_kind, accepted_models, updated_at)
VALUES (@organization_id, @store_kind, '{FIXED_DEPOSIT,COMMISSION}', @updated_at)
ON CONFLICT (organization_id) DO NOTHING;

-- name: InsertStoreCategory :exec
INSERT INTO store_accepted_categories (organization_id, category_code) VALUES (@organization_id, @category_code)
ON CONFLICT DO NOTHING;

-- name: PartnershipParties :one
SELECT store_org_id, consignor_org_id FROM partnerships WHERE id = @id;

-- name: OrganizationOwner :one
SELECT user_id FROM memberships WHERE organization_id = @organization_id AND role = 'OWNER' AND is_active LIMIT 1;

-- name: GetOwnedStoreRef :one
SELECT o.id, o.type, o.timezone, o.name
FROM organizations o JOIN memberships m ON m.organization_id = o.id AND m.is_active
WHERE m.user_id = @user_id;

-- name: GetOrganizationRef :one
SELECT id, type, timezone, name FROM organizations WHERE id = @id;

-- name: GetOrganizationRefBySlug :one
SELECT id, type, timezone, name FROM organizations WHERE slug = @slug AND status = 'ACTIVE';

-- name: LatestHoursVersion :one
SELECT COALESCE(MAX(version), 0)::integer FROM store_hours WHERE organization_id = @organization_id;

-- name: InsertStoreHours :exec
INSERT INTO store_hours (organization_id, version, effective_from, weekday, open_ranges, receiving_ranges, created_at)
VALUES (@organization_id, @version, @effective_from, @weekday, @open_ranges, @receiving_ranges, @created_at);

-- name: ListStoreHours :many
SELECT version, effective_from, weekday, open_ranges, receiving_ranges
FROM store_hours WHERE organization_id = @organization_id ORDER BY version, weekday;

-- name: InsertClosure :exec
INSERT INTO store_closures (id, number, organization_id, kind, starts_at, ends_at, reason, pickup_until, supersedes_id, cancelled_at, announced_at, announced_by)
VALUES (@id, @number, @organization_id, @kind, @starts_at, @ends_at, @reason, @pickup_until, @supersedes_id, @cancelled_at, @announced_at, @announced_by);

-- name: GetClosure :one
SELECT c.*, EXISTS (SELECT 1 FROM store_closures s WHERE s.supersedes_id = c.id)::boolean AS is_superseded
FROM store_closures c WHERE c.id = @id AND c.organization_id = @organization_id;

-- name: ListEffectiveClosures :many
SELECT c.* FROM store_closures c
WHERE c.organization_id = @organization_id AND c.cancelled_at IS NULL
  AND c.starts_at < @range_end AND c.ends_at > @range_start
  AND NOT EXISTS (SELECT 1 FROM store_closures s WHERE s.supersedes_id = c.id)
ORDER BY c.starts_at;

-- name: ListActivePartnershipsOfStore :many
SELECT p.id, p.consignor_org_id, a.notice_cutoff_days, a.notice_cutoff_time
FROM partnerships p JOIN agreements a ON a.partnership_id = p.id AND a.status = 'ACTIVE'
WHERE p.store_org_id = @store_org_id AND p.status IN ('ACTIVE', 'ENDING')
ORDER BY p.created_at;

-- name: InsertClosureStatus :exec
INSERT INTO closure_partnership_status (closure_id, partnership_id, timeliness) VALUES (@closure_id, @partnership_id, @timeliness);

-- name: ListClosureStatuses :many
SELECT s.partnership_id, s.timeliness, o.name AS consignor_name
FROM closure_partnership_status s
JOIN partnerships p ON p.id = s.partnership_id
JOIN organizations o ON o.id = p.consignor_org_id
WHERE s.closure_id = @closure_id
ORDER BY o.name;

-- name: UserHasActivePartnershipWithStore :one
SELECT EXISTS (
    SELECT 1 FROM partnerships p
    JOIN memberships m ON m.organization_id = p.consignor_org_id AND m.is_active
    WHERE m.user_id = @user_id AND p.store_org_id = @store_org_id AND p.status IN ('ACTIVE', 'ENDING')
)::boolean;

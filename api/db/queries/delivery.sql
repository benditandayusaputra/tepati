-- name: GetOwnedOrganization :one
SELECT o.id, o.type, o.name FROM organizations o
JOIN memberships m ON m.organization_id = o.id
WHERE m.user_id = @user_id AND m.role = 'OWNER' AND m.is_active;

-- name: LockPartnership :one
SELECT p.id, p.status, p.consignor_org_id, p.store_org_id, c.name AS consignor_name, s.name AS store_name,
    s.timezone AS store_timezone, a.notice_cutoff_days, a.notice_cutoff_time, a.failed_delivery_fee,
    a.standing_weekdays, a.standing_window_start, a.standing_window_end,
    COALESCE(ST_Y(s.location::geometry), 0)::float8 AS store_latitude, COALESCE(ST_X(s.location::geometry), 0)::float8 AS store_longitude,
    (s.location IS NOT NULL)::boolean AS has_location
FROM partnerships p
JOIN organizations c ON c.id = p.consignor_org_id
JOIN organizations s ON s.id = p.store_org_id
JOIN agreements a ON a.partnership_id = p.id AND a.status = 'ACTIVE'
WHERE p.id = @id
FOR UPDATE OF p;

-- name: InsertPlan :exec
INSERT INTO delivery_plans (
    id, number, partnership_id, consignor_org_id, store_org_id, source, status, window_start, window_end, expected_items,
    note, answer_by, created_by, created_at, updated_at
) VALUES (
    @id, @number, @partnership_id, @consignor_org_id, @store_org_id, @source, @status, @window_start, @window_end,
    @expected_items, @note, @answer_by, sqlc.narg(created_by), @created_at, @created_at
);

-- name: GetPlanPartnership :one
SELECT partnership_id FROM delivery_plans WHERE id = @id;

-- name: LockPlan :one
SELECT * FROM delivery_plans WHERE id = @id FOR UPDATE;

-- name: UpdatePlan :exec
UPDATE delivery_plans SET status = @status, window_start = @window_start, window_end = @window_end,
    proposed_start = sqlc.narg(proposed_start), proposed_end = sqlc.narg(proposed_end), answer_by = sqlc.narg(answer_by),
    decline_reason = @decline_reason, cancel_reason = @cancel_reason, is_short_notice = @is_short_notice, is_late = @is_late,
    closure_id = sqlc.narg(closure_id), drop_id = sqlc.narg(drop_id), updated_at = @updated_at
WHERE id = @id;

-- name: GetPlan :one
SELECT sqlc.embed(dp), c.name AS consignor_name, s.name AS store_name, s.timezone AS store_timezone
FROM delivery_plans dp
JOIN organizations c ON c.id = dp.consignor_org_id
JOIN organizations s ON s.id = dp.store_org_id
WHERE dp.id = @id AND @org_id::uuid IN (dp.consignor_org_id, dp.store_org_id);

-- name: ListPlans :many
SELECT sqlc.embed(dp), c.name AS consignor_name, s.name AS store_name, s.timezone AS store_timezone
FROM delivery_plans dp
JOIN organizations c ON c.id = dp.consignor_org_id
JOIN organizations s ON s.id = dp.store_org_id
WHERE @org_id::uuid IN (dp.consignor_org_id, dp.store_org_id) AND dp.window_end >= @from_at AND dp.window_start < @until_at
ORDER BY dp.window_start
LIMIT 200;

-- name: PlansDuringClosure :many
SELECT id FROM delivery_plans
WHERE store_org_id = @store_org_id AND status IN ('REQUESTED', 'RESCHEDULE_PROPOSED', 'CONFIRMED')
    AND window_start < @until_at AND window_end > @from_at
ORDER BY window_start
FOR UPDATE;

-- name: PlanForArrival :one
SELECT id FROM delivery_plans
WHERE partnership_id = @partnership_id AND status IN ('CONFIRMED', 'UNANSWERED', 'NO_SHOW')
    AND window_start >= @day_start AND window_start < @day_end
ORDER BY window_start
LIMIT 1
FOR UPDATE;

-- name: StandingPartnerships :many
SELECT p.id FROM partnerships p
JOIN organizations s ON s.id = p.store_org_id
JOIN agreements a ON a.partnership_id = p.id AND a.status = 'ACTIVE'
WHERE p.status = 'ACTIVE' AND s.timezone = @timezone AND cardinality(a.standing_weekdays) > 0
ORDER BY p.id;

-- name: InsertFailedDelivery :exec
INSERT INTO failed_deliveries (
    id, plan_id, partnership_id, reason, photo_file_id, distance_bucket, status, fee_amount, recorded_by, recorded_at, seal_id
) VALUES (
    @id, sqlc.narg(plan_id), @partnership_id, @reason, @photo_file_id, @distance_bucket, 'RECORDED', @fee_amount, @recorded_by,
    @recorded_at, @seal_id
);

-- name: GetFailedPartnership :one
SELECT partnership_id FROM failed_deliveries WHERE id = @id;

-- name: LockFailedDelivery :one
SELECT * FROM failed_deliveries WHERE id = @id FOR UPDATE;

-- name: UpdateFailedStatus :exec
UPDATE failed_deliveries SET status = @status WHERE id = @id;

-- name: CountChargedInMonth :one
SELECT count(*)::integer FROM failed_deliveries
WHERE partnership_id = @partnership_id AND fee_amount > 0 AND status IN ('RECORDED', 'DISPUTED', 'CHARGED')
    AND recorded_at >= @from_at AND recorded_at < @until_at;

-- name: InsertCharge :exec
INSERT INTO settlement_charges (id, partnership_id, kind, source_id, amount, created_at)
VALUES (@id, @partnership_id, 'FAILED_DELIVERY_FEE', @source_id, @amount, @created_at);

-- name: ClosureAt :one
SELECT sc.kind, COALESCE(cps.timeliness, 'NONE')::text AS timeliness, sc.announced_at
FROM store_closures sc
LEFT JOIN closure_partnership_status cps ON cps.closure_id = sc.id AND cps.partnership_id = @partnership_id
WHERE sc.organization_id = @store_org_id AND sc.cancelled_at IS NULL AND sc.starts_at <= @at AND sc.ends_at > @at
    AND NOT EXISTS (SELECT 1 FROM store_closures newer WHERE newer.supersedes_id = sc.id)
ORDER BY sc.announced_at DESC
LIMIT 1;

-- name: InTransitSince :one
SELECT dispatched_at FROM drops
WHERE partnership_id = @partnership_id AND status = 'IN_TRANSIT' AND dispatched_at IS NOT NULL
ORDER BY dispatched_at
LIMIT 1;

-- name: IsCameraEvidence :one
SELECT EXISTS (SELECT 1 FROM files WHERE id = @id AND owner_user_id = @owner_user_id AND purpose = 'EVIDENCE' AND source = 'CAMERA');

-- name: ArrivedDropsInWindow :one
SELECT EXISTS (
    SELECT 1 FROM drops WHERE partnership_id = @partnership_id AND arrived_at IS NOT NULL
        AND arrived_at >= @from_at AND arrived_at < @until_at
);

-- name: ActiveConsignors :many
SELECT DISTINCT consignor_org_id FROM partnerships WHERE store_org_id = @store_org_id AND status IN ('ACTIVE', 'ENDING');

-- name: GetFailedDelivery :one
SELECT sqlc.embed(fd), c.name AS consignor_name, s.name AS store_name, s.timezone AS store_timezone, p.store_org_id, p.consignor_org_id
FROM failed_deliveries fd
JOIN partnerships p ON p.id = fd.partnership_id
JOIN organizations c ON c.id = p.consignor_org_id
JOIN organizations s ON s.id = p.store_org_id
WHERE fd.id = @id AND @org_id::uuid IN (p.store_org_id, p.consignor_org_id);

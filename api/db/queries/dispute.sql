-- name: GetOwnedOrganization :one
SELECT o.id, o.name FROM organizations o
JOIN memberships m ON m.organization_id = o.id
WHERE m.user_id = @user_id AND m.role = 'OWNER' AND m.is_active;

-- name: GetDisputePartnership :one
SELECT partnership_id FROM disputes WHERE id = @id;

-- name: LockPartnership :one
SELECT p.id, p.store_org_id, p.consignor_org_id, s.name AS store_name, c.name AS consignor_name, s.timezone AS store_timezone
FROM partnerships p
JOIN organizations s ON s.id = p.store_org_id
JOIN organizations c ON c.id = p.consignor_org_id
WHERE p.id = @id
FOR UPDATE OF p;

-- name: InsertDispute :exec
INSERT INTO disputes (
    id, number, subject_type, subject_id, subject_number, partnership_id, claimant_side, respondent_side, reason, note, proposal,
    proposed_by_side, is_bounded, status, claimant_proposals, respondent_proposals, respond_by, opened_by, created_at, updated_at
) VALUES (
    @id, @number, @subject_type, @subject_id, @subject_number, @partnership_id, @claimant_side, @respondent_side, @reason, @note, @proposal,
    @proposed_by_side, @is_bounded, @status, @claimant_proposals, @respondent_proposals, @respond_by, @opened_by, @created_at, @created_at
);

-- name: LockDispute :one
SELECT * FROM disputes WHERE id = @id FOR UPDATE;

-- name: UpdateDispute :exec
UPDATE disputes SET status = @status, proposal = @proposal, proposed_by_side = @proposed_by_side, is_bounded = @is_bounded,
    claimant_proposals = @claimant_proposals, respondent_proposals = @respondent_proposals, respond_by = @respond_by,
    escalated_at = @escalated_at, resolved_at = @resolved_at, resolution_seal_id = @resolution_seal_id, updated_at = @updated_at
WHERE id = @id;

-- name: InsertRound :exec
INSERT INTO dispute_rounds (id, dispute_id, seq, side, action, proposal, note, evidence_file_ids, by_user, created_at)
VALUES (
    @id, @dispute_id, (SELECT COALESCE(max(seq), 0) + 1 FROM dispute_rounds WHERE dispute_id = @dispute_id), sqlc.narg(side),
    @action, @proposal, @note, @evidence_file_ids::uuid[], sqlc.narg(by_user), @created_at
);

-- name: ListActiveByReason :many
SELECT id FROM disputes
WHERE partnership_id = @partnership_id AND reason = @reason AND status IN ('OPEN', 'COUNTERED', 'ESCALATED')
ORDER BY created_at;

-- name: InsertCorrection :exec
INSERT INTO corrections (id, number, dispute_id, partnership_id, store_org_id, content, seal_id, created_at)
VALUES (@id, @number, @dispute_id, @partnership_id, @store_org_id, @content, @seal_id, @created_at);

-- name: CountOwnEvidence :one
SELECT count(*)::integer FROM files
WHERE id = ANY(@ids::uuid[]) AND owner_user_id = @owner_user_id AND purpose IN ('EVIDENCE', 'PAYMENT_PROOF');

-- name: GetDispute :one
SELECT sqlc.embed(d), p.store_org_id, p.consignor_org_id, s.name AS store_name, c.name AS consignor_name, s.timezone AS store_timezone,
    COALESCE(se.code, '')::text AS seal_code
FROM disputes d
JOIN partnerships p ON p.id = d.partnership_id
JOIN organizations s ON s.id = p.store_org_id
JOIN organizations c ON c.id = p.consignor_org_id
LEFT JOIN seals se ON se.id = d.resolution_seal_id
WHERE d.id = @id AND @org_id::uuid IN (p.store_org_id, p.consignor_org_id);

-- name: ListRounds :many
SELECT * FROM dispute_rounds WHERE dispute_id = @dispute_id ORDER BY seq;

-- name: GetCorrection :one
SELECT co.*, se.code AS seal_code FROM corrections co
JOIN seals se ON se.id = co.seal_id
WHERE co.dispute_id = @dispute_id;

-- name: ListDisputes :many
SELECT sqlc.embed(d), p.store_org_id, p.consignor_org_id, s.name AS store_name, c.name AS consignor_name, s.timezone AS store_timezone,
    ''::text AS seal_code
FROM disputes d
JOIN partnerships p ON p.id = d.partnership_id
JOIN organizations s ON s.id = p.store_org_id
JOIN organizations c ON c.id = p.consignor_org_id
WHERE @org_id::uuid IN (p.store_org_id, p.consignor_org_id)
    AND (sqlc.narg(partnership_id)::uuid IS NULL OR d.partnership_id = sqlc.narg(partnership_id)::uuid)
    AND (sqlc.narg(subject_id)::uuid IS NULL OR d.subject_id = sqlc.narg(subject_id)::uuid)
    AND (cardinality(@statuses::text[]) = 0 OR d.status = ANY(@statuses::text[]))
    AND (@query::text = '' OR d.number ILIKE '%' || @query::text || '%' OR d.subject_number ILIKE '%' || @query::text || '%'
        OR (CASE WHEN p.store_org_id = @org_id::uuid THEN c.name ELSE s.name END) ILIKE '%' || @query::text || '%')
    AND (sqlc.narg(from_date)::date IS NULL OR (d.created_at AT TIME ZONE s.timezone)::date >= sqlc.narg(from_date)::date)
    AND (sqlc.narg(to_date)::date IS NULL OR (d.created_at AT TIME ZONE s.timezone)::date <= sqlc.narg(to_date)::date)
    AND (sqlc.narg(after_at)::timestamptz IS NULL
        OR (d.created_at, d.id) < (sqlc.narg(after_at)::timestamptz, sqlc.narg(after_id)::uuid))
ORDER BY d.created_at DESC, d.id DESC
LIMIT @row_limit;

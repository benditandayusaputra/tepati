-- name: InsertFile :exec
INSERT INTO files (id, owner_org_id, owner_user_id, purpose, visibility, content_type, size_bytes, storage_key, sha256, dhash, source, width, height, created_at)
VALUES (@id, @owner_org_id, @owner_user_id, @purpose, @visibility, @content_type, @size_bytes, @storage_key, @sha256, @dhash, @source, @width, @height, @created_at);

-- name: GetFile :one
SELECT * FROM files WHERE id = @id;

-- name: IsFileSharedWithUser :one
SELECT EXISTS (
    SELECT 1 FROM drop_evidence de
    JOIN drops d ON d.id = de.drop_id
    JOIN partnerships p ON p.id = d.partnership_id
    JOIN memberships m ON m.organization_id IN (p.consignor_org_id, p.store_org_id) AND m.is_active
    WHERE de.file_id = @file_id AND m.user_id = @user_id
    UNION ALL
    SELECT 1 FROM payments pay
    JOIN partnerships p ON p.id = pay.partnership_id
    JOIN memberships m ON m.organization_id IN (p.consignor_org_id, p.store_org_id) AND m.is_active
    WHERE pay.proof_file_id = @file_id AND m.user_id = @user_id
    UNION ALL
    SELECT 1 FROM dispute_rounds dr
    JOIN disputes d ON d.id = dr.dispute_id
    JOIN partnerships p ON p.id = d.partnership_id
    JOIN memberships m ON m.organization_id IN (p.consignor_org_id, p.store_org_id) AND m.is_active
    WHERE @file_id::uuid = ANY(dr.evidence_file_ids) AND m.user_id = @user_id
);

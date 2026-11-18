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
    UNION ALL
    SELECT 1 FROM jastip_payments jp
    JOIN jastip_orders o ON o.id = jp.order_id
    JOIN jastip_sessions s ON s.id = o.session_id
    LEFT JOIN memberships m ON m.organization_id = s.jastiper_org_id AND m.is_active AND m.user_id = @user_id
    WHERE jp.proof_file_id = @file_id AND (o.buyer_user_id = @user_id OR m.user_id IS NOT NULL)
);

-- name: KeyVersion :one
SELECT klg_key_version FROM users WHERE id = @id;

-- name: RotateKey :exec
UPDATE users SET klg_key_version = klg_key_version + 1, updated_at = @updated_at WHERE id = @id;

-- name: OrganizationMembers :many
SELECT u.id, u.full_name, u.klg_key_version FROM memberships m
JOIN users u ON u.id = m.user_id
WHERE m.organization_id = @organization_id AND m.is_active
ORDER BY u.id;

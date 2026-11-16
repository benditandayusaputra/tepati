-- name: InsertFile :exec
INSERT INTO files (id, owner_org_id, owner_user_id, purpose, visibility, content_type, size_bytes, storage_key, sha256, dhash, source, width, height, created_at)
VALUES (@id, @owner_org_id, @owner_user_id, @purpose, @visibility, @content_type, @size_bytes, @storage_key, @sha256, @dhash, @source, @width, @height, @created_at);

-- name: GetFile :one
SELECT * FROM files WHERE id = @id;

-- name: RecordAudit :exec
INSERT INTO audit_logs (id, actor_id, org_id, action, entity_type, entity_id, metadata, ip, created_at)
VALUES (@id, @actor_id, @org_id, @action, @entity_type, @entity_id, @metadata::jsonb, @ip, @created_at);

-- name: LockSealChain :exec
SELECT pg_advisory_xact_lock(hashtextextended(@chain_key::text, 0));

-- name: LastSealOfChain :one
SELECT seq, entry_hash FROM seals
WHERE chain_type = @chain_type AND chain_id = @chain_id
ORDER BY seq DESC
LIMIT 1;

-- name: InsertSeal :exec
INSERT INTO seals (
    id, chain_type, chain_id, seq, event_type, entity_type, entity_id, entity_number, content_hash,
    actor_user_id, actor_org_id, occurred_at, prev_hash, entry_hash, signature, key_id, code
) VALUES (
    @id, @chain_type, @chain_id, @seq, @event_type, @entity_type, @entity_id, @entity_number, @content_hash,
    @actor_user_id, @actor_org_id, @occurred_at, @prev_hash, @entry_hash, @signature, @key_id, @code
);

-- name: ListSealChain :many
SELECT * FROM seals WHERE chain_type = @chain_type AND chain_id = @chain_id ORDER BY seq;

-- name: ListSealChains :many
SELECT DISTINCT chain_type, chain_id FROM seals ORDER BY chain_type, chain_id;

-- name: ListSealsForEntity :many
SELECT * FROM seals WHERE entity_type = @entity_type AND entity_id = @entity_id ORDER BY occurred_at, seq;

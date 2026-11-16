-- name: NextSequence :one
INSERT INTO document_sequences (scope_id, prefix, period, last_value)
VALUES (@scope_id, @prefix, @period, 1)
ON CONFLICT (scope_id, prefix, period) DO UPDATE SET last_value = document_sequences.last_value + 1
RETURNING last_value;

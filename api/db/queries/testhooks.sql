-- name: InsertPartnership :exec
INSERT INTO partnerships (id, consignor_org_id, store_org_id, status, started_at, created_at)
VALUES (@id, @consignor_org_id, @store_org_id, 'ACTIVE', @created_at, @created_at);

-- name: InsertAgreement :exec
INSERT INTO agreements (id, partnership_id, version, status, notice_cutoff_days, notice_cutoff_time, created_at)
VALUES (@id, @partnership_id, 1, 'ACTIVE', @notice_cutoff_days, @notice_cutoff_time, @created_at);

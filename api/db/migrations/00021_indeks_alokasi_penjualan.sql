-- +goose Up
CREATE INDEX sale_allocations_partnership_occurred_idx ON sale_allocations (partnership_id, occurred_at);

-- +goose Down
DROP INDEX sale_allocations_partnership_occurred_idx;

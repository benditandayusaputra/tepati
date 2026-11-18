-- +goose Up
ALTER TABLE jastip_orders DROP CONSTRAINT jastip_orders_status_known;
ALTER TABLE jastip_orders ADD CONSTRAINT jastip_orders_status_known CHECK (
    status IN ('AGREED', 'ACTIVE', 'BILLED', 'FULFILLING', 'COMPLETED', 'EXPIRED', 'CANCELLED', 'DEFAULTED')
);
ALTER TABLE jastip_orders
    ADD COLUMN cancel_code text,
    ADD COLUMN cancel_note text NOT NULL DEFAULT '',
    ADD COLUMN ended_at timestamptz,
    ADD COLUMN default_fee bigint NOT NULL DEFAULT 0,
    ADD COLUMN default_compensation bigint NOT NULL DEFAULT 0,
    ADD CONSTRAINT jastip_orders_cancel_code_known CHECK (cancel_code IN ('BUYER', 'JASTIPER', 'LATE')),
    ADD CONSTRAINT jastip_orders_cancel_note_length CHECK (char_length(cancel_note) <= 500),
    ADD CONSTRAINT jastip_orders_cancel_has_code CHECK (status <> 'CANCELLED' OR cancel_code IS NOT NULL),
    ADD CONSTRAINT jastip_orders_ended_has_time CHECK (status NOT IN ('CANCELLED', 'DEFAULTED') OR ended_at IS NOT NULL),
    ADD CONSTRAINT jastip_orders_default_amounts CHECK (default_fee >= 0 AND default_compensation >= 0);

ALTER TABLE jastip_payments
    ADD COLUMN reject_reason text NOT NULL DEFAULT '',
    ADD CONSTRAINT jastip_payments_reject_reason_length CHECK (char_length(reject_reason) <= 500);

ALTER TABLE jastip_reviews
    ADD COLUMN reply text NOT NULL DEFAULT '',
    ADD COLUMN replied_at timestamptz,
    ADD CONSTRAINT jastip_reviews_reply_length CHECK (char_length(reply) <= 500);

-- +goose Down
ALTER TABLE jastip_reviews DROP CONSTRAINT jastip_reviews_reply_length, DROP COLUMN replied_at, DROP COLUMN reply;
ALTER TABLE jastip_payments DROP CONSTRAINT jastip_payments_reject_reason_length, DROP COLUMN reject_reason;
ALTER TABLE jastip_orders
    DROP CONSTRAINT jastip_orders_default_amounts, DROP CONSTRAINT jastip_orders_ended_has_time,
    DROP CONSTRAINT jastip_orders_cancel_has_code, DROP CONSTRAINT jastip_orders_cancel_note_length,
    DROP CONSTRAINT jastip_orders_cancel_code_known,
    DROP COLUMN default_compensation, DROP COLUMN default_fee, DROP COLUMN ended_at, DROP COLUMN cancel_note, DROP COLUMN cancel_code;
ALTER TABLE jastip_orders DROP CONSTRAINT jastip_orders_status_known;
ALTER TABLE jastip_orders ADD CONSTRAINT jastip_orders_status_known CHECK (
    status IN ('AGREED', 'ACTIVE', 'BILLED', 'FULFILLING', 'COMPLETED', 'EXPIRED', 'CANCELLED')
);

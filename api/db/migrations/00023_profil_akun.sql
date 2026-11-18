-- +goose Up
ALTER TABLE email_tokens ADD COLUMN new_email text;
ALTER TABLE email_tokens ADD CONSTRAINT email_tokens_change_email_target
    CHECK ((purpose = 'CHANGE_EMAIL') = (new_email IS NOT NULL));
ALTER TABLE email_tokens ADD CONSTRAINT email_tokens_new_email_lowercase
    CHECK (new_email = lower(new_email));

CREATE TABLE user_addresses (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users (id),
    label text NOT NULL,
    recipient text NOT NULL,
    phone text NOT NULL,
    address text NOT NULL,
    city_code text NOT NULL REFERENCES cities (code),
    postal_code text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL,
    CONSTRAINT user_addresses_label_length CHECK (char_length(label) BETWEEN 1 AND 30),
    CONSTRAINT user_addresses_address_length CHECK (char_length(address) BETWEEN 1 AND 200),
    CONSTRAINT user_addresses_postal_code_format CHECK (postal_code ~ '^([0-9]{5})?$')
);
CREATE INDEX user_addresses_user_idx ON user_addresses (user_id, created_at);

-- +goose StatementBegin
CREATE FUNCTION user_addresses_enforce_limit() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    IF (SELECT count(*) FROM user_addresses WHERE user_id = NEW.user_id) >= 5 THEN
        RAISE EXCEPTION 'address limit reached' USING ERRCODE = 'check_violation';
    END IF;
    RETURN NEW;
END
$$;
-- +goose StatementEnd

CREATE TRIGGER user_addresses_limit
BEFORE INSERT ON user_addresses
FOR EACH ROW EXECUTE FUNCTION user_addresses_enforce_limit();

-- +goose Down
DROP TRIGGER user_addresses_limit ON user_addresses;
DROP FUNCTION user_addresses_enforce_limit();
DROP TABLE user_addresses;
ALTER TABLE email_tokens DROP CONSTRAINT email_tokens_new_email_lowercase;
ALTER TABLE email_tokens DROP CONSTRAINT email_tokens_change_email_target;
ALTER TABLE email_tokens DROP COLUMN new_email;

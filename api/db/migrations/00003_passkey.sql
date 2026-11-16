-- +goose Up
CREATE TABLE webauthn_credentials (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users (id),
    credential_id bytea NOT NULL,
    public_key_cose bytea NOT NULL,
    sign_count bigint NOT NULL,
    transports text[] NOT NULL DEFAULT '{}',
    aaguid bytea NOT NULL,
    backup_eligible boolean NOT NULL,
    backup_state boolean NOT NULL,
    nickname text NOT NULL,
    last_used_at timestamptz,
    suspended_at timestamptz,
    created_at timestamptz NOT NULL,
    CONSTRAINT webauthn_credentials_nickname_length CHECK (char_length(nickname) BETWEEN 1 AND 40),
    CONSTRAINT webauthn_credentials_sign_count_range CHECK (sign_count BETWEEN 0 AND 4294967295)
);
CREATE UNIQUE INDEX webauthn_credentials_credential_id_key ON webauthn_credentials (credential_id);
CREATE INDEX webauthn_credentials_user_idx ON webauthn_credentials (user_id);

-- +goose StatementBegin
CREATE FUNCTION webauthn_credentials_enforce_limit() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    IF (SELECT count(*) FROM webauthn_credentials
        WHERE user_id = NEW.user_id AND suspended_at IS NULL) >= 10 THEN
        RAISE EXCEPTION 'passkey limit reached' USING ERRCODE = 'check_violation';
    END IF;
    RETURN NEW;
END
$$;
-- +goose StatementEnd

CREATE TRIGGER webauthn_credentials_limit
BEFORE INSERT ON webauthn_credentials
FOR EACH ROW EXECUTE FUNCTION webauthn_credentials_enforce_limit();

CREATE TABLE webauthn_challenges (
    id uuid PRIMARY KEY,
    user_id uuid REFERENCES users (id),
    purpose text NOT NULL,
    challenge_hash bytea NOT NULL,
    expires_at timestamptz NOT NULL,
    used_at timestamptz,
    created_at timestamptz NOT NULL,
    CONSTRAINT webauthn_challenges_purpose_known CHECK (purpose IN ('REGISTER', 'LOGIN', 'STEP_UP'))
);
CREATE UNIQUE INDEX webauthn_challenges_hash_key ON webauthn_challenges (challenge_hash);

-- +goose Down
DROP TABLE webauthn_challenges;
DROP TRIGGER webauthn_credentials_limit ON webauthn_credentials;
DROP FUNCTION webauthn_credentials_enforce_limit();
DROP TABLE webauthn_credentials;

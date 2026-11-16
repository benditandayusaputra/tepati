-- +goose Up
CREATE TABLE users (
    id uuid PRIMARY KEY,
    email text NOT NULL,
    email_verified_at timestamptz,
    password_hash text NOT NULL,
    pepper_version integer NOT NULL DEFAULT 1,
    full_name text NOT NULL,
    whatsapp text NOT NULL,
    avatar_file_id uuid,
    age_confirmed_at timestamptz NOT NULL,
    privacy_accepted_at timestamptz NOT NULL,
    is_platform_admin boolean NOT NULL DEFAULT false,
    totp_secret_enc bytea,
    klg_key_version integer NOT NULL DEFAULT 1,
    failed_login_count integer NOT NULL DEFAULT 0,
    locked_until timestamptz,
    password_login_count integer NOT NULL DEFAULT 0,
    passkey_prompt_snoozed_until timestamptz,
    status text NOT NULL DEFAULT 'ACTIVE',
    is_demo boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    CONSTRAINT users_email_lowercase CHECK (email = lower(email)),
    CONSTRAINT users_status_known CHECK (status IN ('ACTIVE', 'SUSPENDED')),
    CONSTRAINT users_failed_login_count_nonnegative CHECK (failed_login_count >= 0),
    CONSTRAINT users_password_login_count_nonnegative CHECK (password_login_count >= 0)
);
CREATE UNIQUE INDEX users_email_key ON users (email);

CREATE TABLE sessions (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users (id),
    family_id uuid NOT NULL,
    token_hash bytea NOT NULL,
    access_hash bytea NOT NULL,
    access_expires_at timestamptz NOT NULL,
    expires_at timestamptz NOT NULL,
    rotated_at timestamptz,
    revoked_at timestamptz,
    step_up_until timestamptz,
    step_up_method text,
    device_label text NOT NULL,
    created_at timestamptz NOT NULL,
    CONSTRAINT sessions_step_up_method_known CHECK (step_up_method IN ('PASSWORD', 'PASSKEY'))
);
CREATE UNIQUE INDEX sessions_token_hash_key ON sessions (token_hash);
CREATE UNIQUE INDEX sessions_access_hash_key ON sessions (access_hash);
CREATE INDEX sessions_family_id_idx ON sessions (family_id);
CREATE INDEX sessions_active_user_idx ON sessions (user_id) WHERE revoked_at IS NULL;

CREATE TABLE email_tokens (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users (id),
    purpose text NOT NULL,
    token_hash bytea NOT NULL,
    expires_at timestamptz NOT NULL,
    used_at timestamptz,
    revoked_at timestamptz,
    created_at timestamptz NOT NULL,
    CONSTRAINT email_tokens_purpose_known CHECK (purpose IN ('VERIFY', 'RESET', 'CHANGE_EMAIL'))
);
CREATE UNIQUE INDEX email_tokens_token_hash_key ON email_tokens (token_hash);
CREATE INDEX email_tokens_user_purpose_idx ON email_tokens (user_id, purpose, created_at);

CREATE TABLE known_devices (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users (id),
    fingerprint_hash bytea NOT NULL,
    first_seen_at timestamptz NOT NULL
);
CREATE UNIQUE INDEX known_devices_user_fingerprint_key ON known_devices (user_id, fingerprint_hash);

CREATE TABLE email_outbox (
    id uuid PRIMARY KEY,
    user_id uuid REFERENCES users (id),
    to_email text NOT NULL,
    template text NOT NULL,
    payload jsonb NOT NULL,
    dedupe_key text,
    status text NOT NULL DEFAULT 'PENDING',
    attempts integer NOT NULL DEFAULT 0,
    sent_at timestamptz,
    created_at timestamptz NOT NULL,
    CONSTRAINT email_outbox_status_known CHECK (status IN ('PENDING', 'SENT', 'FAILED'))
);
CREATE UNIQUE INDEX email_outbox_dedupe_key ON email_outbox (dedupe_key) WHERE dedupe_key IS NOT NULL;
CREATE INDEX email_outbox_pending_idx ON email_outbox (created_at) WHERE status = 'PENDING';
CREATE INDEX email_outbox_to_email_idx ON email_outbox (to_email, created_at);

CREATE TABLE audit_logs (
    id uuid PRIMARY KEY,
    actor_id uuid REFERENCES users (id),
    org_id uuid,
    action text NOT NULL,
    entity_type text NOT NULL,
    entity_id uuid,
    metadata jsonb NOT NULL DEFAULT '{}',
    ip text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL
);
CREATE INDEX audit_logs_actor_idx ON audit_logs (actor_id, created_at);

-- +goose Down
DROP TABLE audit_logs;
DROP TABLE email_outbox;
DROP TABLE known_devices;
DROP TABLE email_tokens;
DROP TABLE sessions;
DROP TABLE users;

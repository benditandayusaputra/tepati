-- name: CreateUser :exec
INSERT INTO users (id, email, password_hash, full_name, whatsapp, age_confirmed_at, privacy_accepted_at, created_at, updated_at)
VALUES (@id, @email, @password_hash, @full_name, @whatsapp, @age_confirmed_at, @privacy_accepted_at, @created_at, @created_at);

-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = @email;

-- name: GetUserByID :one
SELECT * FROM users WHERE id = @id;

-- name: LockUser :exec
SELECT id FROM users WHERE id = @id FOR UPDATE;

-- name: MarkEmailVerified :exec
UPDATE users SET email_verified_at = @verified_at, updated_at = @verified_at
WHERE id = @id AND email_verified_at IS NULL;

-- name: UpdateLoginFailures :exec
UPDATE users SET failed_login_count = @failed_login_count, locked_until = @locked_until, updated_at = @updated_at
WHERE id = @id;

-- name: RecordPasswordLogin :exec
UPDATE users
SET failed_login_count = 0, locked_until = NULL, password_login_count = password_login_count + 1, updated_at = @updated_at
WHERE id = @id;

-- name: UpdatePasswordHash :exec
UPDATE users SET password_hash = @password_hash, updated_at = @updated_at WHERE id = @id;

-- name: RotateConfirmationKey :exec
UPDATE users SET klg_key_version = klg_key_version + 1, updated_at = @updated_at WHERE id = @id;

-- name: SnoozePasskeyPrompt :exec
UPDATE users SET passkey_prompt_snoozed_until = @snoozed_until, updated_at = @updated_at WHERE id = @id;

-- name: CreateSession :exec
INSERT INTO sessions (id, user_id, family_id, token_hash, access_hash, access_expires_at, expires_at, step_up_until, step_up_method, device_label, created_at)
VALUES (@id, @user_id, @family_id, @token_hash, @access_hash, @access_expires_at, @expires_at, @step_up_until, @step_up_method, @device_label, @created_at);

-- name: GetActiveSessionByAccessHash :one
SELECT s.id, s.user_id, s.family_id, s.step_up_until, s.step_up_method, u.email_verified_at, u.is_demo
FROM sessions s JOIN users u ON u.id = s.user_id
WHERE s.access_hash = @access_hash AND s.access_expires_at > @now AND s.revoked_at IS NULL AND s.rotated_at IS NULL;

-- name: GetSessionByTokenHashForUpdate :one
SELECT * FROM sessions WHERE token_hash = @token_hash FOR UPDATE;

-- name: MarkSessionRotated :exec
UPDATE sessions SET rotated_at = @rotated_at WHERE id = @id;

-- name: RevokeSession :exec
UPDATE sessions SET revoked_at = @revoked_at WHERE id = @id AND revoked_at IS NULL;

-- name: RevokeSessionFamily :exec
UPDATE sessions SET revoked_at = @revoked_at WHERE family_id = @family_id AND revoked_at IS NULL;

-- name: RevokeUserSessions :exec
UPDATE sessions SET revoked_at = @revoked_at WHERE user_id = @user_id AND revoked_at IS NULL;

-- name: SetSessionStepUp :exec
UPDATE sessions SET step_up_until = @step_up_until, step_up_method = @step_up_method WHERE id = @id;

-- name: RevokeOpenEmailTokens :exec
UPDATE email_tokens SET revoked_at = @revoked_at
WHERE user_id = @user_id AND purpose = @purpose AND used_at IS NULL AND revoked_at IS NULL;

-- name: CreateEmailToken :exec
INSERT INTO email_tokens (id, user_id, purpose, token_hash, new_email, expires_at, created_at)
VALUES (@id, @user_id, @purpose, @token_hash, sqlc.narg(new_email), @expires_at, @created_at);

-- name: ConsumeEmailToken :one
UPDATE email_tokens SET used_at = @now::timestamptz
WHERE token_hash = @token_hash AND purpose = @purpose AND used_at IS NULL AND revoked_at IS NULL AND expires_at > @now
RETURNING user_id;

-- name: CountEmailTokensSince :one
SELECT count(*) FROM email_tokens WHERE user_id = @user_id AND purpose = @purpose AND created_at > @since;

-- name: RememberDevice :execrows
INSERT INTO known_devices (id, user_id, fingerprint_hash, first_seen_at)
VALUES (@id, @user_id, @fingerprint_hash, @first_seen_at)
ON CONFLICT (user_id, fingerprint_hash) DO NOTHING;

-- name: EnqueueEmail :exec
INSERT INTO email_outbox (id, user_id, to_email, template, payload, created_at)
VALUES (@id, @user_id, @to_email, @template, @payload, @created_at);

-- name: InsertAuditLog :exec
INSERT INTO audit_logs (id, actor_id, action, entity_type, entity_id, ip, created_at)
VALUES (@id, @actor_id, @action, @entity_type, @entity_id, @ip, @created_at);

-- name: CountActivePasskeys :one
SELECT count(*) FROM webauthn_credentials WHERE user_id = @user_id AND suspended_at IS NULL;

-- name: InsertPasskey :exec
INSERT INTO webauthn_credentials (id, user_id, credential_id, public_key_cose, sign_count, transports, aaguid, backup_eligible, backup_state, nickname, created_at)
VALUES (@id, @user_id, @credential_id, @public_key_cose, @sign_count, @transports, @aaguid, @backup_eligible, @backup_state, @nickname, @created_at);

-- name: ListPasskeys :many
SELECT * FROM webauthn_credentials WHERE user_id = @user_id ORDER BY created_at;

-- name: GetPasskeyByCredentialID :one
SELECT * FROM webauthn_credentials WHERE credential_id = @credential_id;

-- name: RecordPasskeyUse :exec
UPDATE webauthn_credentials SET sign_count = @sign_count, backup_state = @backup_state, last_used_at = @used_at
WHERE id = @id;

-- name: SuspendPasskey :exec
UPDATE webauthn_credentials SET suspended_at = @suspended_at WHERE id = @id;

-- name: DeletePasskey :execrows
DELETE FROM webauthn_credentials WHERE id = @id AND user_id = @user_id;

-- name: RenamePasskey :execrows
UPDATE webauthn_credentials SET nickname = @nickname WHERE id = @id AND user_id = @user_id;

-- name: InsertChallenge :exec
INSERT INTO webauthn_challenges (id, user_id, purpose, challenge_hash, expires_at, created_at)
VALUES (@id, @user_id, @purpose, @challenge_hash, @expires_at, @created_at);

-- name: ConsumeChallenge :one
UPDATE webauthn_challenges SET used_at = @now::timestamptz
WHERE challenge_hash = @challenge_hash AND purpose = @purpose AND used_at IS NULL AND expires_at > @now
RETURNING user_id;

-- name: UpdateUserProfile :exec
UPDATE users SET full_name = @full_name, whatsapp = @whatsapp, updated_at = @updated_at WHERE id = @id;

-- name: SetUserAvatar :exec
UPDATE users SET avatar_file_id = sqlc.narg(avatar_file_id), updated_at = @updated_at WHERE id = @id;

-- name: GetOwnFilePurpose :one
SELECT purpose FROM files WHERE id = @id AND owner_user_id = @owner_user_id;

-- name: UpdateUserEmail :exec
UPDATE users SET email = @email, email_verified_at = @verified_at::timestamptz, updated_at = @verified_at::timestamptz
WHERE id = @id;

-- name: ConsumeEmailChangeToken :one
UPDATE email_tokens SET used_at = @now::timestamptz
WHERE token_hash = @token_hash AND purpose = 'CHANGE_EMAIL' AND used_at IS NULL AND revoked_at IS NULL
    AND expires_at > @now
RETURNING user_id, coalesce(new_email, '')::text AS new_email;

-- name: ListDeliveryAddresses :many
SELECT a.id, a.label, a.recipient, a.phone, a.address, a.city_code, c.name AS city_name, a.postal_code, a.created_at
FROM user_addresses a
JOIN cities c ON c.code = a.city_code
WHERE a.user_id = @user_id
ORDER BY a.created_at, a.id;

-- name: InsertDeliveryAddress :execrows
INSERT INTO user_addresses (id, user_id, label, recipient, phone, address, city_code, postal_code, created_at)
SELECT @id::uuid, @user_id::uuid, @label::text, @recipient::text, @phone::text, @address::text, c.code,
    @postal_code::text, @created_at::timestamptz
FROM cities c
WHERE c.code = @city_code::text;

-- name: DeleteDeliveryAddress :execrows
DELETE FROM user_addresses WHERE id = @id AND user_id = @user_id;

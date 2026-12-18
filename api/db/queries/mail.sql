-- name: ClaimPendingEmails :many
SELECT id, to_email, template, payload FROM email_outbox
WHERE status = 'PENDING'
    AND NOT EXISTS (SELECT 1 FROM users u WHERE u.id = email_outbox.user_id AND u.is_demo)
ORDER BY created_at
LIMIT @batch_size
FOR UPDATE SKIP LOCKED;

-- name: MarkEmailSent :exec
UPDATE email_outbox SET status = 'SENT', sent_at = @sent_at, attempts = attempts + 1 WHERE id = @id;

-- name: MarkEmailAttemptFailed :exec
UPDATE email_outbox
SET attempts = attempts + 1,
    status = CASE WHEN attempts + 1 >= @max_attempts::integer THEN 'FAILED' ELSE 'PENDING' END
WHERE id = @id;

-- name: ListEmailsTo :many
SELECT template, payload, created_at FROM email_outbox WHERE to_email = @to_email ORDER BY created_at DESC;

-- name: EnqueueOutgoingEmail :exec
INSERT INTO email_outbox (id, user_id, to_email, template, payload, created_at)
VALUES (@id, @user_id, @to_email, @template, @payload, @created_at);

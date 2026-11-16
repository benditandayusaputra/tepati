-- name: InsertNotification :exec
INSERT INTO notifications (id, user_id, type, urgency, title, body, link, created_at)
VALUES (@id, @user_id, @type, @urgency, @title, @body, @link, @created_at);

-- name: SignalNotification :exec
SELECT pg_notify('tepati_notifications', @user_id::text);

-- name: OwnerOfOrganization :one
SELECT user_id FROM memberships WHERE organization_id = @organization_id AND role = 'OWNER' AND is_active;

-- name: ListNotifications :many
SELECT id, type, urgency, title, body, link, read_at, created_at FROM notifications
WHERE user_id = @user_id
ORDER BY created_at DESC
LIMIT 50;

-- name: CountUnreadNotifications :one
SELECT count(*) FROM notifications WHERE user_id = @user_id AND read_at IS NULL;

-- name: LatestNotification :one
SELECT id, type, urgency, title, body, link, read_at, created_at FROM notifications
WHERE user_id = @user_id
ORDER BY created_at DESC
LIMIT 1;

-- name: MarkNotificationRead :execrows
UPDATE notifications SET read_at = @at WHERE id = @id AND user_id = @user_id AND read_at IS NULL;

-- name: MarkAllNotificationsRead :exec
UPDATE notifications SET read_at = @at WHERE user_id = @user_id AND read_at IS NULL;

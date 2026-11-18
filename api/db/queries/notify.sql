-- name: InsertNotification :exec
INSERT INTO notifications (id, user_id, type, urgency, title, body, link, created_at)
VALUES (@id, @user_id, @type, @urgency, @title, @body, @link, @created_at);

-- name: SignalNotification :exec
SELECT pg_notify('tepati_notifications', @user_id::text);

-- name: OwnerOfOrganization :one
SELECT user_id FROM memberships WHERE organization_id = @organization_id AND role = 'OWNER' AND is_active;

-- name: ListNotificationsPage :many
SELECT n.id, n.type, n.urgency, n.title, n.body, n.link, n.read_at, n.created_at FROM notifications n
WHERE n.user_id = @user_id
    AND (NOT @only_unread::boolean OR n.read_at IS NULL)
    AND (NOT @only_urgent::boolean OR n.urgency = 'URGENT')
    AND (sqlc.narg(after_id)::uuid IS NULL OR (n.created_at, n.id) < (
        SELECT c.created_at, c.id FROM notifications c
        WHERE c.id = sqlc.narg(after_id)::uuid AND c.user_id = @user_id))
ORDER BY n.created_at DESC, n.id DESC
LIMIT @row_limit::bigint;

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

-- name: MarkNotificationDelivered :execrows
UPDATE notifications SET delivered_at = @at WHERE id = @id AND user_id = @user_id AND delivered_at IS NULL;

-- name: ClaimPushable :many
UPDATE notifications SET pushed_at = @at
WHERE user_id = @user_id AND pushed_at IS NULL AND created_at >= @since
    AND (urgency = 'URGENT' OR type = ANY(@types::text[]))
RETURNING id, title, link;

-- name: UpsertPushSubscription :exec
INSERT INTO push_subscriptions (id, user_id, endpoint, p256dh, auth, user_agent, created_at)
VALUES (@id, @user_id, @endpoint, @p256dh, @auth, @user_agent, @created_at)
ON CONFLICT (endpoint) DO UPDATE SET user_id = EXCLUDED.user_id, p256dh = EXCLUDED.p256dh, auth = EXCLUDED.auth,
    user_agent = EXCLUDED.user_agent;

-- name: DeletePushSubscription :exec
DELETE FROM push_subscriptions WHERE endpoint = @endpoint AND user_id = @user_id;

-- name: DeletePushSubscriptionByID :exec
DELETE FROM push_subscriptions WHERE id = @id;

-- name: ListPushSubscriptions :many
SELECT id, endpoint, p256dh, auth FROM push_subscriptions WHERE user_id = @user_id ORDER BY created_at;

-- name: MarkPushSuccess :exec
UPDATE push_subscriptions SET last_success_at = @at WHERE id = @id;

-- name: NotificationReceipts :many
SELECT o.name AS recipient_name, n.created_at, n.delivered_at, n.read_at FROM notifications n
JOIN memberships m ON m.user_id = n.user_id AND m.role = 'OWNER' AND m.is_active
JOIN organizations o ON o.id = m.organization_id
WHERE n.link = @link AND n.type = @type
ORDER BY n.created_at DESC
LIMIT 50;

-- name: OwnedOrganizationID :one
SELECT organization_id FROM memberships WHERE user_id = @user_id AND role = 'OWNER' AND is_active;

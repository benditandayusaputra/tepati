-- +goose Up
CREATE TABLE deadlines (
    id uuid PRIMARY KEY,
    subject_type text NOT NULL,
    subject_id uuid NOT NULL,
    kind text NOT NULL,
    due_at timestamptz NOT NULL,
    status text NOT NULL DEFAULT 'PENDING',
    attempts integer NOT NULL DEFAULT 0,
    last_error text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL,
    done_at timestamptz,
    CONSTRAINT deadlines_status_known CHECK (status IN ('PENDING', 'DONE', 'CANCELLED'))
);
CREATE INDEX deadlines_due_idx ON deadlines (due_at) WHERE status = 'PENDING';
CREATE UNIQUE INDEX deadlines_pending_subject_key ON deadlines (subject_type, subject_id, kind) WHERE status = 'PENDING';

CREATE TABLE notifications (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users (id),
    type text NOT NULL,
    urgency text NOT NULL DEFAULT 'NORMAL',
    title text NOT NULL,
    body text NOT NULL DEFAULT '',
    link text NOT NULL,
    read_at timestamptz,
    created_at timestamptz NOT NULL,
    CONSTRAINT notifications_urgency_known CHECK (urgency IN ('NORMAL', 'URGENT')),
    CONSTRAINT notifications_link_internal CHECK (link LIKE '/%')
);
CREATE INDEX notifications_user_idx ON notifications (user_id, created_at DESC);
CREATE INDEX notifications_unread_idx ON notifications (user_id) WHERE read_at IS NULL;

-- +goose Down
DROP TABLE notifications;
DROP TABLE deadlines;

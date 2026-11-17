-- name: ScheduleDeadline :exec
INSERT INTO deadlines (id, subject_type, subject_id, kind, due_at, created_at)
VALUES (@id, @subject_type, @subject_id, @kind, @due_at, @created_at)
ON CONFLICT (subject_type, subject_id, kind) WHERE status = 'PENDING'
DO UPDATE SET due_at = EXCLUDED.due_at, attempts = 0, last_error = '';

-- name: SignalDeadlines :exec
SELECT pg_notify('tepati_deadlines', '');

-- name: CancelDeadlines :exec
UPDATE deadlines SET status = 'CANCELLED', done_at = @at
WHERE subject_type = @subject_type AND subject_id = @subject_id AND status = 'PENDING';

-- name: CancelDeadline :exec
UPDATE deadlines SET status = 'CANCELLED', done_at = @at
WHERE subject_type = @subject_type AND subject_id = @subject_id AND kind = @kind AND status = 'PENDING';

-- name: NextDueAt :one
SELECT due_at FROM deadlines WHERE status = 'PENDING' ORDER BY due_at LIMIT 1;

-- name: ClaimDueDeadline :one
SELECT id, subject_type, subject_id, kind, due_at, attempts FROM deadlines
WHERE status = 'PENDING' AND due_at <= @now
ORDER BY due_at
LIMIT 1
FOR UPDATE SKIP LOCKED;

-- name: CompleteDeadline :exec
UPDATE deadlines SET status = 'DONE', done_at = @at WHERE id = @id AND due_at = @claimed_due_at;

-- name: RetryDeadline :exec
UPDATE deadlines SET attempts = attempts + 1, due_at = @due_at, last_error = @last_error WHERE id = @id;

-- name: PendingDeadline :one
SELECT due_at FROM deadlines
WHERE subject_type = @subject_type AND subject_id = @subject_id AND kind = @kind AND status = 'PENDING';

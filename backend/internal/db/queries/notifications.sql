-- name: CreateReminder :one
INSERT INTO reminders (
    user_id,
    task_id,
    exam_id,
    org_agenda_id,
    personal_event_id,
    title,
    message,
    remind_at,
    offset_minutes,
    status,
    asynq_task_id
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, 'scheduled', $10
)
RETURNING *;

-- name: GetReminderByID :one
SELECT * FROM reminders
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL;

-- name: GetReminderByIDForDispatch :one
SELECT * FROM reminders
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListRemindersByUser :many
SELECT * FROM reminders
WHERE user_id = $1
  AND deleted_at IS NULL
  AND (sqlc.narg('status')::varchar IS NULL OR status = sqlc.narg('status')::varchar)
  AND (sqlc.narg('task_id')::uuid IS NULL OR task_id = sqlc.narg('task_id')::uuid)
  AND (sqlc.narg('exam_id')::uuid IS NULL OR exam_id = sqlc.narg('exam_id')::uuid)
  AND (sqlc.narg('org_agenda_id')::uuid IS NULL OR org_agenda_id = sqlc.narg('org_agenda_id')::uuid)
  AND (sqlc.narg('personal_event_id')::uuid IS NULL OR personal_event_id = sqlc.narg('personal_event_id')::uuid)
ORDER BY remind_at ASC, created_at DESC
LIMIT $2 OFFSET $3;

-- name: CountRemindersByUser :one
SELECT COUNT(*)::bigint AS total FROM reminders
WHERE user_id = $1
  AND deleted_at IS NULL
  AND (sqlc.narg('status')::varchar IS NULL OR status = sqlc.narg('status')::varchar)
  AND (sqlc.narg('task_id')::uuid IS NULL OR task_id = sqlc.narg('task_id')::uuid)
  AND (sqlc.narg('exam_id')::uuid IS NULL OR exam_id = sqlc.narg('exam_id')::uuid)
  AND (sqlc.narg('org_agenda_id')::uuid IS NULL OR org_agenda_id = sqlc.narg('org_agenda_id')::uuid)
  AND (sqlc.narg('personal_event_id')::uuid IS NULL OR personal_event_id = sqlc.narg('personal_event_id')::uuid);

-- name: UpdateReminder :one
UPDATE reminders
SET title = $3,
    message = $4,
    remind_at = $5,
    offset_minutes = $6,
    status = $7,
    asynq_task_id = $8,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
RETURNING *;

-- name: UpdateReminderAsynqTaskID :exec
UPDATE reminders
SET asynq_task_id = $3,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL;

-- name: MarkReminderSent :execrows
UPDATE reminders
SET status = 'sent',
    sent_at = NOW(),
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND status = 'scheduled' AND deleted_at IS NULL;

-- name: MarkReminderCancelled :execrows
UPDATE reminders
SET status = 'cancelled',
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND status = 'scheduled' AND deleted_at IS NULL;

-- name: MarkReminderFailed :exec
UPDATE reminders
SET status = 'failed',
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND status = 'scheduled' AND deleted_at IS NULL;

-- name: SoftDeleteReminder :execrows
UPDATE reminders
SET status = CASE WHEN status = 'scheduled' THEN 'cancelled' ELSE status END,
    deleted_at = NOW(),
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL;

-- name: ListScheduledRemindersByTask :many
SELECT id, asynq_task_id FROM reminders
WHERE task_id = $1 AND user_id = $2 AND status = 'scheduled' AND deleted_at IS NULL;

-- name: CancelScheduledRemindersByTask :execrows
UPDATE reminders
SET status = 'cancelled',
    updated_at = NOW()
WHERE task_id = $1 AND user_id = $2 AND status = 'scheduled' AND deleted_at IS NULL;

-- name: ListScheduledRemindersByExam :many
SELECT id, asynq_task_id FROM reminders
WHERE exam_id = $1 AND user_id = $2 AND status = 'scheduled' AND deleted_at IS NULL;

-- name: CancelScheduledRemindersByExam :execrows
UPDATE reminders
SET status = 'cancelled',
    updated_at = NOW()
WHERE exam_id = $1 AND user_id = $2 AND status = 'scheduled' AND deleted_at IS NULL;

-- name: ListScheduledRemindersByCourse :many
SELECT r.id, r.asynq_task_id FROM reminders r
JOIN course_exams ce ON ce.id = r.exam_id
WHERE ce.course_id = $1 AND r.user_id = $2 AND r.status = 'scheduled' AND r.deleted_at IS NULL;

-- name: CancelScheduledRemindersByCourse :execrows
UPDATE reminders r
SET status = 'cancelled',
    updated_at = NOW()
FROM course_exams ce
WHERE r.exam_id = ce.id AND ce.course_id = $1 AND r.user_id = $2 AND r.status = 'scheduled' AND r.deleted_at IS NULL;

-- name: ListScheduledRemindersByOrgAgenda :many
SELECT id, asynq_task_id FROM reminders
WHERE org_agenda_id = $1 AND user_id = $2 AND status = 'scheduled' AND deleted_at IS NULL;

-- name: CancelScheduledRemindersByOrgAgenda :execrows
UPDATE reminders
SET status = 'cancelled',
    updated_at = NOW()
WHERE org_agenda_id = $1 AND user_id = $2 AND status = 'scheduled' AND deleted_at IS NULL;

-- name: ListScheduledRemindersByOrg :many
SELECT r.id, r.asynq_task_id FROM reminders r
JOIN org_agendas oa ON oa.id = r.org_agenda_id
WHERE oa.org_id = $1 AND r.user_id = $2 AND r.status = 'scheduled' AND r.deleted_at IS NULL;

-- name: CancelScheduledRemindersByOrg :execrows
UPDATE reminders r
SET status = 'cancelled',
    updated_at = NOW()
FROM org_agendas oa
WHERE r.org_agenda_id = oa.id AND oa.org_id = $1 AND r.user_id = $2 AND r.status = 'scheduled' AND r.deleted_at IS NULL;

-- name: ListScheduledRemindersByPersonalEvent :many
SELECT id, asynq_task_id FROM reminders
WHERE personal_event_id = $1 AND user_id = $2 AND status = 'scheduled' AND deleted_at IS NULL;

-- name: CancelScheduledRemindersByPersonalEvent :execrows
UPDATE reminders
SET status = 'cancelled',
    updated_at = NOW()
WHERE personal_event_id = $1 AND user_id = $2 AND status = 'scheduled' AND deleted_at IS NULL;

-- name: CreateNotificationIdempotent :one
INSERT INTO notifications (
    user_id,
    reminder_id,
    source_type,
    source_id,
    title,
    body,
    action_url
) VALUES (
    $1, $2, $3, $4, $5, $6, $7
)
ON CONFLICT (reminder_id) WHERE reminder_id IS NOT NULL AND deleted_at IS NULL
DO NOTHING
RETURNING *;

-- name: ListNotificationsByUser :many
SELECT * FROM notifications
WHERE user_id = $1
  AND deleted_at IS NULL
  AND (sqlc.narg('unread_only')::boolean IS NULL OR (sqlc.narg('unread_only')::boolean = TRUE AND is_read = FALSE))
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: CountNotificationsByUser :one
SELECT COUNT(*)::bigint AS total FROM notifications
WHERE user_id = $1
  AND deleted_at IS NULL
  AND (sqlc.narg('unread_only')::boolean IS NULL OR (sqlc.narg('unread_only')::boolean = TRUE AND is_read = FALSE));

-- name: CountUnreadNotificationsByUser :one
SELECT COUNT(*)::bigint AS unread_count FROM notifications
WHERE user_id = $1 AND is_read = FALSE AND deleted_at IS NULL;

-- name: MarkNotificationRead :one
UPDATE notifications
SET is_read = TRUE,
    read_at = COALESCE(read_at, NOW())
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
RETURNING *;

-- name: MarkAllNotificationsRead :execrows
UPDATE notifications
SET is_read = TRUE,
    read_at = COALESCE(read_at, NOW())
WHERE user_id = $1 AND is_read = FALSE AND deleted_at IS NULL;

-- name: SoftDeleteNotification :execrows
UPDATE notifications
SET deleted_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL;

-- name: GetUserReminderPreferences :one
SELECT * FROM user_reminder_preferences
WHERE user_id = $1;

-- name: EnsureUserReminderPreferences :one
INSERT INTO user_reminder_preferences (user_id)
VALUES ($1)
ON CONFLICT (user_id) DO UPDATE SET user_id = EXCLUDED.user_id
RETURNING *;

-- name: UpdateUserReminderPreferences :one
INSERT INTO user_reminder_preferences (
    user_id,
    in_app_enabled,
    default_offset_minutes,
    remind_tasks,
    remind_exams,
    remind_org_agendas,
    remind_personal_events,
    updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, NOW()
)
ON CONFLICT (user_id) DO UPDATE SET
    in_app_enabled = EXCLUDED.in_app_enabled,
    default_offset_minutes = EXCLUDED.default_offset_minutes,
    remind_tasks = EXCLUDED.remind_tasks,
    remind_exams = EXCLUDED.remind_exams,
    remind_org_agendas = EXCLUDED.remind_org_agendas,
    remind_personal_events = EXCLUDED.remind_personal_events,
    updated_at = NOW()
RETURNING *;

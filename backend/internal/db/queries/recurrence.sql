-- ============================================================================
-- SPRINT 9: RECURRENCE RULES & EXCEPTIONS
-- ============================================================================

-- name: CreateRecurrenceRule :one
INSERT INTO recurrence_rules (
    id,
    user_id,
    task_id,
    personal_event_id,
    frequency,
    interval_count,
    weekdays,
    day_of_month,
    end_type,
    until_date,
    max_occurrences
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11
)
RETURNING id, user_id, task_id, personal_event_id, frequency, interval_count, weekdays, day_of_month, end_type, until_date, max_occurrences, created_at, updated_at, deleted_at;

-- name: GetRecurrenceRuleByID :one
SELECT id, user_id, task_id, personal_event_id, frequency, interval_count, weekdays, day_of_month, end_type, until_date, max_occurrences, created_at, updated_at, deleted_at
FROM recurrence_rules
WHERE id = $1
  AND user_id = $2
  AND deleted_at IS NULL
LIMIT 1;

-- name: GetRecurrenceRuleByTaskID :one
SELECT id, user_id, task_id, personal_event_id, frequency, interval_count, weekdays, day_of_month, end_type, until_date, max_occurrences, created_at, updated_at, deleted_at
FROM recurrence_rules
WHERE task_id = $1
  AND user_id = $2
  AND deleted_at IS NULL
LIMIT 1;

-- name: GetRecurrenceRuleByPersonalEventID :one
SELECT id, user_id, task_id, personal_event_id, frequency, interval_count, weekdays, day_of_month, end_type, until_date, max_occurrences, created_at, updated_at, deleted_at
FROM recurrence_rules
WHERE personal_event_id = $1
  AND user_id = $2
  AND deleted_at IS NULL
LIMIT 1;

-- name: ListRecurrenceRulesByUser :many
SELECT id, user_id, task_id, personal_event_id, frequency, interval_count, weekdays, day_of_month, end_type, until_date, max_occurrences, created_at, updated_at, deleted_at
FROM recurrence_rules
WHERE user_id = $1
  AND deleted_at IS NULL
ORDER BY created_at ASC;

-- name: ListRecurringTasksForCalendar :many
SELECT
    t.id, t.user_id, t.title, t.status, t.priority, t.due_date, t.due_at,
    t.start_time, t.end_time, t.habit_id,
    t.submission_location, t.category_id,
    c.name AS category_name, c.color_hex AS category_color_hex,
    t.course_id, cr.title AS course_title,
    t.org_id, o.name AS org_name,
    rr.id AS rule_id, rr.frequency, rr.interval_count, rr.weekdays, rr.day_of_month,
    rr.end_type, rr.until_date, rr.max_occurrences
FROM recurrence_rules rr
JOIN tasks t ON t.id = rr.task_id
LEFT JOIN categories c ON c.id = t.category_id AND c.deleted_at IS NULL
LEFT JOIN courses cr ON cr.id = t.course_id AND cr.deleted_at IS NULL
LEFT JOIN organisations o ON o.id = t.org_id AND o.deleted_at IS NULL
WHERE rr.user_id = $1
  AND rr.deleted_at IS NULL
  AND t.user_id = $1
  AND t.deleted_at IS NULL
  AND t.archived_at IS NULL
  AND t.status != 'inbox'
  AND (t.due_date IS NOT NULL OR t.due_at IS NOT NULL);

-- name: ListRecurringPersonalEventsForCalendar :many
SELECT
    pe.id, pe.user_id, pe.category_id,
    c.name AS category_name, c.color_hex AS category_color_hex,
    pe.title, pe.description, pe.location, pe.is_all_day,
    pe.event_date, pe.start_at, pe.end_at,
    rr.id AS rule_id, rr.frequency, rr.interval_count, rr.weekdays, rr.day_of_month,
    rr.end_type, rr.until_date, rr.max_occurrences
FROM recurrence_rules rr
JOIN personal_events pe ON pe.id = rr.personal_event_id
LEFT JOIN categories c ON c.id = pe.category_id AND c.deleted_at IS NULL
WHERE rr.user_id = $1
  AND rr.deleted_at IS NULL
  AND pe.user_id = $1
  AND pe.deleted_at IS NULL;

-- name: UpdateRecurrenceRule :one
UPDATE recurrence_rules
SET frequency = $3,
    interval_count = $4,
    weekdays = $5,
    day_of_month = $6,
    end_type = $7,
    until_date = $8,
    max_occurrences = $9,
    updated_at = NOW()
WHERE id = $1
  AND user_id = $2
  AND deleted_at IS NULL
RETURNING id, user_id, task_id, personal_event_id, frequency, interval_count, weekdays, day_of_month, end_type, until_date, max_occurrences, created_at, updated_at, deleted_at;

-- name: SoftDeleteRecurrenceRule :execrows
UPDATE recurrence_rules
SET deleted_at = NOW(),
    updated_at = NOW()
WHERE id = $1
  AND user_id = $2
  AND deleted_at IS NULL;

-- name: SoftDeleteRecurrenceRuleByTaskID :execrows
UPDATE recurrence_rules
SET deleted_at = NOW(),
    updated_at = NOW()
WHERE task_id = $1
  AND user_id = $2
  AND deleted_at IS NULL;

-- name: SoftDeleteRecurrenceRuleByPersonalEventID :execrows
UPDATE recurrence_rules
SET deleted_at = NOW(),
    updated_at = NOW()
WHERE personal_event_id = $1
  AND user_id = $2
  AND deleted_at IS NULL;

-- name: ListRecurrenceExceptionsByUser :many
SELECT id, rule_id, user_id, occurrence_date, exception_type, override_title, override_date, override_start_at, override_end_at, override_status, notes, created_at, updated_at
FROM recurrence_exceptions
WHERE user_id = $1
ORDER BY occurrence_date ASC;

-- name: ListRecurrenceExceptionsByRule :many
SELECT id, rule_id, user_id, occurrence_date, exception_type, override_title, override_date, override_start_at, override_end_at, override_status, notes, created_at, updated_at
FROM recurrence_exceptions
WHERE rule_id = $1
  AND user_id = $2
ORDER BY occurrence_date ASC;

-- name: UpsertRecurrenceException :one
INSERT INTO recurrence_exceptions (
    id,
    rule_id,
    user_id,
    occurrence_date,
    exception_type,
    override_title,
    override_date,
    override_start_at,
    override_end_at,
    override_status,
    notes
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11
)
ON CONFLICT (rule_id, occurrence_date) DO UPDATE SET
    exception_type = EXCLUDED.exception_type,
    override_title = EXCLUDED.override_title,
    override_date = EXCLUDED.override_date,
    override_start_at = EXCLUDED.override_start_at,
    override_end_at = EXCLUDED.override_end_at,
    override_status = EXCLUDED.override_status,
    notes = EXCLUDED.notes,
    updated_at = NOW()
RETURNING id, rule_id, user_id, occurrence_date, exception_type, override_title, override_date, override_start_at, override_end_at, override_status, notes, created_at, updated_at;

-- name: DeleteRecurrenceExceptionsFromDate :exec
DELETE FROM recurrence_exceptions
WHERE rule_id = $1
  AND user_id = $2
  AND occurrence_date >= $3;

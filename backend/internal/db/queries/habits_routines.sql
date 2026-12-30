-- ============================================================================
-- HABITS & WEEKLY ROUTINES
-- ============================================================================

-- name: ListHabitsByUser :many
SELECT
    h.id,
    h.user_id,
    h.category_id,
    h.title,
    h.habit_type,
    h.schedule_type,
    h.target_value::DOUBLE PRECISION AS target_value,
    h.unit,
    h.weekly_quota,
    h.start_time,
    h.end_time,
    h.notes,
    h.archived_at,
    h.created_at,
    h.updated_at,
    h.deleted_at,
    c.name AS category_name,
    c.color_hex AS category_color_hex
FROM habits h
LEFT JOIN categories c ON c.id = h.category_id AND c.deleted_at IS NULL
WHERE h.user_id = $1
  AND h.deleted_at IS NULL
  AND ($2::BOOLEAN IS TRUE OR h.archived_at IS NULL)
  AND (
      $3::TEXT IS NULL
      OR h.title ILIKE '%' || $3::TEXT || '%'
      OR COALESCE(h.notes, '') ILIKE '%' || $3::TEXT || '%'
  )
ORDER BY h.created_at DESC;

-- name: GetHabitByID :one
SELECT
    h.id,
    h.user_id,
    h.category_id,
    h.title,
    h.habit_type,
    h.schedule_type,
    h.target_value::DOUBLE PRECISION AS target_value,
    h.unit,
    h.weekly_quota,
    h.start_time,
    h.end_time,
    h.notes,
    h.archived_at,
    h.created_at,
    h.updated_at,
    h.deleted_at,
    c.name AS category_name,
    c.color_hex AS category_color_hex
FROM habits h
LEFT JOIN categories c ON c.id = h.category_id AND c.deleted_at IS NULL
WHERE h.id = $1 AND h.user_id = $2 AND h.deleted_at IS NULL
LIMIT 1;

-- name: CreateHabit :one
INSERT INTO habits (
    id, user_id, category_id, title, habit_type, schedule_type, target_value, unit, weekly_quota, start_time, end_time, notes
) VALUES (
    $1, $2, $3, $4, $5, $6, $7::NUMERIC, $8, $9, $10, $11, $12
)
RETURNING id, user_id, category_id, title, habit_type, schedule_type, target_value::DOUBLE PRECISION AS target_value, unit, weekly_quota, start_time, end_time, notes, archived_at, created_at, updated_at, deleted_at;

-- name: UpdateHabit :one
UPDATE habits
SET category_id = $3,
    title = $4,
    habit_type = $5,
    schedule_type = $6,
    target_value = $7::NUMERIC,
    unit = $8,
    weekly_quota = $9,
    start_time = $10,
    end_time = $11,
    notes = $12,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
RETURNING id, user_id, category_id, title, habit_type, schedule_type, target_value::DOUBLE PRECISION AS target_value, unit, weekly_quota, start_time, end_time, notes, archived_at, created_at, updated_at, deleted_at;

-- name: ArchiveHabit :one
UPDATE habits
SET archived_at = CASE WHEN $3::BOOLEAN THEN COALESCE(archived_at, NOW()) ELSE NULL END,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
RETURNING id, user_id, category_id, title, habit_type, schedule_type, target_value::DOUBLE PRECISION AS target_value, unit, weekly_quota, start_time, end_time, notes, archived_at, created_at, updated_at, deleted_at;

-- name: SoftDeleteHabit :execrows
UPDATE habits
SET deleted_at = NOW(),
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL;

-- name: ListHabitScheduleDaysByHabit :many
SELECT habit_id, day_of_week, is_rest_day
FROM habit_schedule_days
WHERE habit_id = $1
ORDER BY day_of_week ASC;

-- name: ListHabitScheduleDaysByUser :many
SELECT d.habit_id, d.day_of_week, d.is_rest_day
FROM habit_schedule_days d
JOIN habits h ON h.id = d.habit_id
WHERE h.user_id = $1 AND h.deleted_at IS NULL;

-- name: DeleteHabitScheduleDays :exec
DELETE FROM habit_schedule_days
WHERE habit_id = $1;

-- name: UpsertHabitScheduleDay :exec
INSERT INTO habit_schedule_days (habit_id, day_of_week, is_rest_day)
VALUES ($1, $2, $3)
ON CONFLICT (habit_id, day_of_week)
DO UPDATE SET is_rest_day = EXCLUDED.is_rest_day;

-- name: ListHabitExceptionsByHabit :many
SELECT id, habit_id, exception_date, exception_type, notes
FROM habit_schedule_exceptions
WHERE habit_id = $1
ORDER BY exception_date DESC;

-- name: ListHabitExceptionsByUser :many
SELECT e.id, e.habit_id, e.exception_date, e.exception_type, e.notes
FROM habit_schedule_exceptions e
JOIN habits h ON h.id = e.habit_id
WHERE h.user_id = $1 AND h.deleted_at IS NULL
  AND ($2::DATE IS NULL OR e.exception_date >= $2::DATE)
ORDER BY e.exception_date DESC;

-- name: UpsertHabitException :one
INSERT INTO habit_schedule_exceptions (id, habit_id, exception_date, exception_type, notes)
SELECT $1, h.id, $3, $4, $5
FROM habits h
WHERE h.id = $2 AND h.user_id = $6 AND h.deleted_at IS NULL
ON CONFLICT (habit_id, exception_date)
DO UPDATE SET exception_type = EXCLUDED.exception_type, notes = EXCLUDED.notes
RETURNING id, habit_id, exception_date, exception_type, notes;

-- name: DeleteHabitException :execrows
DELETE FROM habit_schedule_exceptions e
USING habits h
WHERE e.id = $1 AND e.habit_id = h.id AND h.user_id = $2 AND h.deleted_at IS NULL;

-- name: ListHabitLogsByHabit :many
SELECT id, habit_id, user_id, log_date, value::DOUBLE PRECISION AS value, notes, created_at, updated_at
FROM habit_logs
WHERE habit_id = $1 AND user_id = $2
  AND ($3::DATE IS NULL OR log_date >= $3::DATE)
  AND ($4::DATE IS NULL OR log_date <= $4::DATE)
ORDER BY log_date DESC, created_at DESC;

-- name: ListHabitLogsByUser :many
SELECT hl.id, hl.habit_id, hl.user_id, hl.log_date, hl.value::DOUBLE PRECISION AS value, hl.notes, hl.created_at, hl.updated_at
FROM habit_logs hl
JOIN habits h ON h.id = hl.habit_id
WHERE hl.user_id = $1 AND h.deleted_at IS NULL
  AND ($2::DATE IS NULL OR hl.log_date >= $2::DATE)
ORDER BY hl.log_date DESC, hl.created_at DESC;

-- name: CreateHabitLog :one
INSERT INTO habit_logs (id, habit_id, user_id, log_date, value, notes)
SELECT $1, h.id, $2, $3, $4::NUMERIC, $5
FROM habits h
WHERE h.id = $6 AND h.user_id = $2 AND h.deleted_at IS NULL
RETURNING id, habit_id, user_id, log_date, value::DOUBLE PRECISION AS value, notes, created_at, updated_at;

-- name: GetHabitLogByID :one
SELECT id, habit_id, user_id, log_date, value::DOUBLE PRECISION AS value, notes, created_at, updated_at
FROM habit_logs
WHERE id = $1 AND user_id = $2
LIMIT 1;

-- name: DeleteHabitLog :execrows
DELETE FROM habit_logs
WHERE id = $1 AND user_id = $2;

-- name: DeleteHabitLogsByHabitAndDate :exec
DELETE FROM habit_logs
WHERE habit_id = $1 AND user_id = $2 AND log_date = $3;

-- name: ListHabitDailyStatesByHabit :many
SELECT habit_id, user_id, state_date, status, updated_at
FROM habit_daily_states
WHERE habit_id = $1 AND user_id = $2
  AND ($3::DATE IS NULL OR state_date >= $3::DATE)
ORDER BY state_date DESC;

-- name: ListHabitDailyStatesByUser :many
SELECT habit_id, user_id, state_date, status, updated_at
FROM habit_daily_states
WHERE user_id = $1
  AND ($2::DATE IS NULL OR state_date >= $2::DATE)
ORDER BY state_date DESC;

-- name: UpsertHabitDailyState :one
INSERT INTO habit_daily_states (habit_id, user_id, state_date, status)
SELECT h.id, $2, $3, $4
FROM habits h
WHERE h.id = $1 AND h.user_id = $2 AND h.deleted_at IS NULL
ON CONFLICT (habit_id, state_date)
DO UPDATE SET status = EXCLUDED.status, updated_at = NOW()
RETURNING habit_id, user_id, state_date, status, updated_at;

-- name: DeleteHabitDailyState :exec
DELETE FROM habit_daily_states
WHERE habit_id = $1 AND user_id = $2 AND state_date = $3;

-- name: ListLinkedTasksByHabit :many
SELECT id, title, status, due_date, due_at
FROM tasks
WHERE habit_id = $1 AND user_id = $2 AND deleted_at IS NULL AND archived_at IS NULL
ORDER BY created_at DESC;

-- name: SetTaskHabitLink :execrows
UPDATE tasks
SET habit_id = $3,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL;

-- name: ClearHabitTaskLinks :exec
UPDATE tasks
SET habit_id = NULL,
    updated_at = NOW()
WHERE habit_id = $1 AND user_id = $2 AND deleted_at IS NULL;

-- ============================================================================
-- WEEKLY ROUTINES
-- ============================================================================

-- name: ListWeeklyRoutinesByUser :many
SELECT
    wr.id,
    wr.user_id,
    wr.category_id,
    wr.title,
    wr.description,
    wr.day_of_week,
    wr.start_time,
    wr.end_time,
    wr.location,
    wr.routine_type,
    wr.color_hex,
    wr.created_at,
    wr.updated_at,
    wr.deleted_at,
    c.name AS category_name,
    c.color_hex AS category_color_hex
FROM weekly_routines wr
LEFT JOIN categories c ON c.id = wr.category_id AND c.deleted_at IS NULL
WHERE wr.user_id = $1
  AND wr.deleted_at IS NULL
  AND ($2::TEXT IS NULL OR wr.day_of_week = $2)
  AND ($3::TEXT IS NULL OR wr.routine_type = $3)
ORDER BY
  CASE wr.day_of_week
    WHEN 'monday' THEN 1
    WHEN 'tuesday' THEN 2
    WHEN 'wednesday' THEN 3
    WHEN 'thursday' THEN 4
    WHEN 'friday' THEN 5
    WHEN 'saturday' THEN 6
    WHEN 'sunday' THEN 7
    ELSE 8
  END,
  wr.start_time ASC,
  wr.title ASC;

-- name: GetWeeklyRoutineByID :one
SELECT
    wr.id,
    wr.user_id,
    wr.category_id,
    wr.title,
    wr.description,
    wr.day_of_week,
    wr.start_time,
    wr.end_time,
    wr.location,
    wr.routine_type,
    wr.color_hex,
    wr.created_at,
    wr.updated_at,
    wr.deleted_at,
    c.name AS category_name,
    c.color_hex AS category_color_hex
FROM weekly_routines wr
LEFT JOIN categories c ON c.id = wr.category_id AND c.deleted_at IS NULL
WHERE wr.id = $1 AND wr.user_id = $2 AND wr.deleted_at IS NULL
LIMIT 1;

-- name: CreateWeeklyRoutine :one
INSERT INTO weekly_routines (
    id, user_id, category_id, title, description, day_of_week, start_time, end_time, location, routine_type, color_hex
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11
)
RETURNING id, user_id, category_id, title, description, day_of_week, start_time, end_time, location, routine_type, color_hex, created_at, updated_at, deleted_at;

-- name: UpdateWeeklyRoutine :one
UPDATE weekly_routines
SET category_id = $3,
    title = $4,
    description = $5,
    day_of_week = $6,
    start_time = $7,
    end_time = $8,
    location = $9,
    routine_type = $10,
    color_hex = $11,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
RETURNING id, user_id, category_id, title, description, day_of_week, start_time, end_time, location, routine_type, color_hex, created_at, updated_at, deleted_at;

-- name: SoftDeleteWeeklyRoutine :execrows
UPDATE weekly_routines
SET deleted_at = NOW(),
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL;

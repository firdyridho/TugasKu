-- name: GetUserCalendarPreferences :one
SELECT user_id, default_view_mobile, default_view_desktop, saved_filters, updated_at
FROM user_calendar_preferences
WHERE user_id = $1
LIMIT 1;

-- name: UpsertUserCalendarPreferences :one
INSERT INTO user_calendar_preferences (
    user_id,
    default_view_mobile,
    default_view_desktop,
    saved_filters
) VALUES (
    $1, $2, $3, $4::JSONB
)
ON CONFLICT (user_id) DO UPDATE SET
    default_view_mobile = EXCLUDED.default_view_mobile,
    default_view_desktop = EXCLUDED.default_view_desktop,
    saved_filters = EXCLUDED.saved_filters,
    updated_at = NOW()
RETURNING user_id, default_view_mobile, default_view_desktop, saved_filters, updated_at;

-- name: CreatePersonalEvent :one
INSERT INTO personal_events (
    id,
    user_id,
    category_id,
    title,
    description,
    location,
    is_all_day,
    event_date,
    start_at,
    end_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10
)
RETURNING id, user_id, category_id, title, description, location, is_all_day, event_date, start_at, end_at, created_at, updated_at, deleted_at;

-- name: GetPersonalEventByID :one
SELECT
    pe.id, pe.user_id, pe.category_id,
    c.name AS category_name, c.color_hex AS category_color_hex,
    pe.title, pe.description, pe.location, pe.is_all_day,
    pe.event_date, pe.start_at, pe.end_at,
    pe.created_at, pe.updated_at, pe.deleted_at
FROM personal_events pe
LEFT JOIN categories c ON c.id = pe.category_id AND c.deleted_at IS NULL
WHERE pe.id = $1 AND pe.user_id = $2 AND pe.deleted_at IS NULL
LIMIT 1;

-- name: ListPersonalEventsByUser :many
SELECT
    pe.id, pe.user_id, pe.category_id,
    c.name AS category_name, c.color_hex AS category_color_hex,
    pe.title, pe.description, pe.location, pe.is_all_day,
    pe.event_date, pe.start_at, pe.end_at,
    pe.created_at, pe.updated_at, pe.deleted_at
FROM personal_events pe
LEFT JOIN categories c ON c.id = pe.category_id AND c.deleted_at IS NULL
WHERE pe.user_id = $1
  AND pe.deleted_at IS NULL
  AND (
      sqlc.narg(start_date)::DATE IS NULL
      OR sqlc.narg(end_date)::DATE IS NULL
      OR (pe.is_all_day = TRUE AND pe.event_date >= sqlc.narg(start_date)::DATE AND pe.event_date <= sqlc.narg(end_date)::DATE)
      OR (pe.is_all_day = FALSE AND pe.start_at <= sqlc.narg(end_ts)::TIMESTAMPTZ AND pe.end_at >= sqlc.narg(start_ts)::TIMESTAMPTZ)
  )
ORDER BY COALESCE(pe.start_at, (pe.event_date::TEXT || ' 00:00:00')::TIMESTAMP AT TIME ZONE 'Asia/Jakarta') ASC, pe.created_at ASC;

-- name: UpdatePersonalEvent :one
UPDATE personal_events
SET category_id = $3,
    title = $4,
    description = $5,
    location = $6,
    is_all_day = $7,
    event_date = $8,
    start_at = $9,
    end_at = $10,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
RETURNING id, user_id, category_id, title, description, location, is_all_day, event_date, start_at, end_at, created_at, updated_at, deleted_at;

-- name: SoftDeletePersonalEvent :execrows
UPDATE personal_events
SET deleted_at = NOW(),
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL;

-- name: ListCalendarWorkSessions :many
SELECT
    tws.id, tws.task_id, tws.start_at, tws.end_at, tws.status, tws.notes,
    t.title AS task_title, t.status AS task_status, t.priority AS task_priority,
    t.category_id, c.name AS category_name, c.color_hex AS category_color_hex,
    t.course_id, cr.title AS course_title,
    t.org_id, o.name AS org_name
FROM task_work_sessions tws
JOIN tasks t ON t.id = tws.task_id
LEFT JOIN categories c ON c.id = t.category_id AND c.deleted_at IS NULL
LEFT JOIN courses cr ON cr.id = t.course_id AND cr.deleted_at IS NULL
LEFT JOIN organisations o ON o.id = t.org_id AND o.deleted_at IS NULL
WHERE tws.user_id = $1
  AND t.deleted_at IS NULL
  AND t.archived_at IS NULL
  AND tws.start_at <= $3
  AND tws.end_at >= $2
ORDER BY tws.start_at ASC;

-- name: ListCalendarTaskDeadlines :many
SELECT
    t.id, t.title, t.status, t.priority, t.due_date, t.due_at,
    t.start_time, t.end_time, t.habit_id,
    t.submission_location, t.category_id,
    c.name AS category_name, c.color_hex AS category_color_hex,
    t.course_id, cr.title AS course_title,
    t.org_id, o.name AS org_name
FROM tasks t
LEFT JOIN categories c ON c.id = t.category_id AND c.deleted_at IS NULL
LEFT JOIN courses cr ON cr.id = t.course_id AND cr.deleted_at IS NULL
LEFT JOIN organisations o ON o.id = t.org_id AND o.deleted_at IS NULL
WHERE t.user_id = $1
  AND t.deleted_at IS NULL
  AND t.archived_at IS NULL
  AND t.status != 'inbox'
  AND (
      (t.due_date IS NOT NULL AND t.due_date >= $2 AND t.due_date <= $3)
      OR (t.due_at IS NOT NULL AND t.due_at >= $4 AND t.due_at <= $5)
  )
ORDER BY COALESCE(t.due_at, (t.due_date::TEXT || ' 23:59:59')::TIMESTAMP AT TIME ZONE 'Asia/Jakarta') ASC;

-- name: ListCalendarCourseExams :many
SELECT
    ce.id, ce.course_id, ce.exam_type, ce.title, ce.exam_at, ce.description,
    cr.title AS course_title, cr.room AS course_room, cr.color_hex AS course_color_hex
FROM course_exams ce
JOIN courses cr ON cr.id = ce.course_id
WHERE ce.user_id = $1
  AND ce.deleted_at IS NULL
  AND cr.deleted_at IS NULL
  AND cr.archived_at IS NULL
  AND ce.exam_at IS NOT NULL
  AND ce.exam_at >= $2
  AND ce.exam_at <= $3
ORDER BY ce.exam_at ASC;

-- name: ListCalendarOrgAgendas :many
SELECT
    oa.id, oa.org_id, o.name AS org_name, oa.title, oa.description,
    oa.agenda_date, oa.start_time, oa.end_time, oa.location,
    oa.agenda_type, oa.status
FROM org_agendas oa
JOIN organisations o ON o.id = oa.org_id
WHERE oa.user_id = $1
  AND oa.deleted_at IS NULL
  AND o.deleted_at IS NULL
  AND o.archived_at IS NULL
  AND oa.agenda_date >= $2
  AND oa.agenda_date <= $3
ORDER BY oa.agenda_date ASC, oa.start_time ASC NULLS LAST;

-- name: ListCalendarGoalMilestones :many
SELECT
    gm.id, gm.goal_id, gm.title, gm.target_date, gm.status,
    g.title AS goal_title, g.category_id,
    c.name AS category_name, c.color_hex AS category_color_hex
FROM goal_milestones gm
JOIN goals g ON g.id = gm.goal_id
LEFT JOIN categories c ON c.id = g.category_id AND c.deleted_at IS NULL
WHERE gm.user_id = $1
  AND g.deleted_at IS NULL
  AND g.archived_at IS NULL
  AND gm.status NOT IN ('cancelled', 'archived')
  AND gm.target_date IS NOT NULL
  AND gm.target_date >= $2
  AND gm.target_date <= $3
ORDER BY gm.target_date ASC, gm.position ASC;

-- name: ListCalendarGoalTargets :many
SELECT
    g.id, g.title, g.goal_type, g.target_date, g.status,
    g.category_id, c.name AS category_name, c.color_hex AS category_color_hex
FROM goals g
LEFT JOIN categories c ON c.id = g.category_id AND c.deleted_at IS NULL
WHERE g.user_id = $1
  AND g.deleted_at IS NULL
  AND g.archived_at IS NULL
  AND g.target_date IS NOT NULL
  AND g.target_date >= $2
  AND g.target_date <= $3
ORDER BY g.target_date ASC;

-- name: GetDashboardCounts :one
SELECT
    (SELECT COUNT(*)::BIGINT FROM organisations o WHERE o.user_id = $1 AND o.deleted_at IS NULL AND o.archived_at IS NULL) AS active_orgs_count,
    (SELECT COUNT(*)::BIGINT FROM courses c WHERE c.user_id = $1 AND c.deleted_at IS NULL AND c.archived_at IS NULL) AS active_courses_count,
    (SELECT COUNT(*)::BIGINT FROM tasks t WHERE t.user_id = $1 AND t.deleted_at IS NULL AND t.archived_at IS NULL AND t.status IN ('todo', 'in_progress')) AS incomplete_tasks_count,
    (SELECT COUNT(*)::BIGINT FROM tasks t WHERE t.user_id = $1 AND t.deleted_at IS NULL AND t.archived_at IS NULL AND t.status = 'completed') AS completed_tasks_count,
    (SELECT COUNT(*)::BIGINT FROM tasks t WHERE t.user_id = $1 AND t.deleted_at IS NULL AND t.archived_at IS NULL AND t.status IN ('todo', 'in_progress', 'completed')) AS total_tracked_tasks_count;

-- name: ListCompletedTaskTimestampsInRange :many
SELECT completed_at
FROM tasks
WHERE user_id = $1
  AND deleted_at IS NULL
  AND status = 'completed'
  AND completed_at IS NOT NULL
  AND completed_at >= $2
  AND completed_at <= $3;

-- name: ListActiveTasksCategoryDistribution :many
SELECT
    t.category_id,
    COALESCE(c.name, 'Uncategorized')::TEXT AS category_name,
    COALESCE(c.color_hex, '#9C8F8B')::TEXT AS color_hex,
    COUNT(*)::BIGINT AS task_count
FROM tasks t
LEFT JOIN categories c ON c.id = t.category_id AND c.deleted_at IS NULL
WHERE t.user_id = $1
  AND t.deleted_at IS NULL
  AND t.archived_at IS NULL
  AND t.status IN ('todo', 'in_progress')
GROUP BY t.category_id, c.name, c.color_hex
ORDER BY task_count DESC, category_name ASC;

-- name: ListUpcomingTaskDeadlines :many
SELECT
    t.id, t.title, t.status, t.priority, t.due_date, t.due_at,
    t.category_id, c.name AS category_name, c.color_hex AS category_color_hex,
    t.course_id, cr.title AS course_title,
    t.org_id, o.name AS org_name
FROM tasks t
LEFT JOIN categories c ON c.id = t.category_id AND c.deleted_at IS NULL
LEFT JOIN courses cr ON cr.id = t.course_id AND cr.deleted_at IS NULL
LEFT JOIN organisations o ON o.id = t.org_id AND o.deleted_at IS NULL
WHERE t.user_id = $1
  AND t.deleted_at IS NULL
  AND t.archived_at IS NULL
  AND t.status IN ('todo', 'in_progress')
  AND (t.due_date IS NOT NULL OR t.due_at IS NOT NULL)
ORDER BY COALESCE(t.due_at, ((t.due_date::TEXT || ' 23:59:59')::TIMESTAMP AT TIME ZONE sqlc.arg(tz)::TEXT)) ASC
LIMIT 5;

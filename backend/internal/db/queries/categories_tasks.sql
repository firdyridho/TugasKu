-- name: CountAllCategoriesByUser :one
SELECT COUNT(*)::BIGINT
FROM categories
WHERE user_id = $1;

-- name: ListCategoriesByUser :many
SELECT id, user_id, name, slug, color_hex, is_default, archived_at, created_at, updated_at, deleted_at
FROM categories
WHERE user_id = $1
  AND deleted_at IS NULL
  AND (sqlc.narg('include_archived')::BOOLEAN IS TRUE OR archived_at IS NULL)
ORDER BY is_default DESC, created_at ASC;

-- name: GetCategoryByID :one
SELECT id, user_id, name, slug, color_hex, is_default, archived_at, created_at, updated_at, deleted_at
FROM categories
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
LIMIT 1;

-- name: GetCategoryBySlugOrNameForUser :one
SELECT id, user_id, name, slug, color_hex, is_default, archived_at, created_at, updated_at, deleted_at
FROM categories
WHERE user_id = $1
  AND deleted_at IS NULL
  AND archived_at IS NULL
  AND (LOWER(COALESCE(slug, '')) = LOWER($2) OR LOWER(name) = LOWER($2))
LIMIT 1;

-- name: CreateCategory :one
INSERT INTO categories (
    id,
    user_id,
    name,
    slug,
    color_hex,
    is_default
) VALUES (
    $1, $2, $3, $4, $5, $6
)
RETURNING id, user_id, name, slug, color_hex, is_default, archived_at, created_at, updated_at, deleted_at;

-- name: UpdateCategory :one
UPDATE categories
SET name = $3,
    slug = $4,
    color_hex = $5,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
RETURNING id, user_id, name, slug, color_hex, is_default, archived_at, created_at, updated_at, deleted_at;

-- name: ArchiveCategory :one
UPDATE categories
SET archived_at = CASE WHEN $3::BOOLEAN THEN COALESCE(archived_at, NOW()) ELSE NULL END,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
RETURNING id, user_id, name, slug, color_hex, is_default, archived_at, created_at, updated_at, deleted_at;

-- name: ClearTasksCategoryByUser :exec
UPDATE tasks
SET category_id = NULL,
    updated_at = NOW()
WHERE user_id = $1 AND category_id = $2 AND deleted_at IS NULL;

-- name: SoftDeleteCategory :execrows
UPDATE categories
SET deleted_at = NOW(),
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL;

-- name: CreateTask :one
INSERT INTO tasks (
    id,
    user_id,
    category_id,
    course_id,
    org_id,
    goal_id,
    milestone_id,
    habit_id,
    title,
    description,
    notes,
    submission_location,
    priority,
    status,
    due_date,
    due_at,
    start_time,
    end_time,
    completed_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19
)
RETURNING id, user_id, category_id, course_id, org_id, goal_id, milestone_id, habit_id, title, description, notes, submission_location, priority, status, due_date, due_at, start_time, end_time, completed_at, archived_at, created_at, updated_at, deleted_at;

-- name: GetTaskByID :one
SELECT
    t.id,
    t.user_id,
    t.category_id,
    t.course_id,
    t.org_id,
    t.goal_id,
    t.milestone_id,
    t.habit_id,
    t.title,
    t.description,
    t.notes,
    t.submission_location,
    t.priority,
    t.status,
    t.due_date,
    t.due_at,
    t.start_time,
    t.end_time,
    t.completed_at,
    t.archived_at,
    t.created_at,
    t.updated_at,
    t.deleted_at,
    c.name AS category_name,
    c.color_hex AS category_color_hex,
    co.title AS course_title,
    co.lecturer AS course_lecturer,
    co.class_code AS course_class_code,
    o.name AS org_name,
    g.title AS goal_title,
    gm.title AS milestone_title,
    h.title AS habit_title
FROM tasks t
LEFT JOIN categories c ON c.id = t.category_id AND c.deleted_at IS NULL
LEFT JOIN courses co ON co.id = t.course_id AND co.deleted_at IS NULL
LEFT JOIN organisations o ON o.id = t.org_id AND o.deleted_at IS NULL
LEFT JOIN goals g ON g.id = t.goal_id AND g.deleted_at IS NULL
LEFT JOIN goal_milestones gm ON gm.id = t.milestone_id
LEFT JOIN habits h ON h.id = t.habit_id AND h.deleted_at IS NULL
WHERE t.id = $1 AND t.user_id = $2 AND t.deleted_at IS NULL
LIMIT 1;

-- name: ListTasksByUser :many
SELECT
    t.id,
    t.user_id,
    t.category_id,
    t.course_id,
    t.org_id,
    t.goal_id,
    t.milestone_id,
    t.habit_id,
    t.title,
    t.description,
    t.notes,
    t.submission_location,
    t.priority,
    t.status,
    t.due_date,
    t.due_at,
    t.start_time,
    t.end_time,
    t.completed_at,
    t.archived_at,
    t.created_at,
    t.updated_at,
    t.deleted_at,
    c.name AS category_name,
    c.color_hex AS category_color_hex,
    co.title AS course_title,
    co.lecturer AS course_lecturer,
    co.class_code AS course_class_code,
    o.name AS org_name,
    g.title AS goal_title,
    gm.title AS milestone_title,
    h.title AS habit_title,
    (SELECT COUNT(*)::BIGINT FROM task_checklist_items ci WHERE ci.task_id = t.id) AS checklist_total,
    (SELECT COUNT(*)::BIGINT FROM task_checklist_items ci WHERE ci.task_id = t.id AND ci.is_completed = TRUE) AS checklist_completed,
    (SELECT COUNT(*)::BIGINT FROM task_work_sessions ws WHERE ws.task_id = t.id AND ws.status != 'cancelled') AS session_count,
    (SELECT COUNT(*)::BIGINT FROM uploads u WHERE u.task_id = t.id AND u.deleted_at IS NULL) AS upload_count,
    (SELECT COUNT(*)::BIGINT FROM study_questions sq WHERE sq.task_id = t.id AND sq.deleted_at IS NULL) AS question_count
FROM tasks t
LEFT JOIN categories c ON c.id = t.category_id AND c.deleted_at IS NULL
LEFT JOIN courses co ON co.id = t.course_id AND co.deleted_at IS NULL
LEFT JOIN organisations o ON o.id = t.org_id AND o.deleted_at IS NULL
LEFT JOIN goals g ON g.id = t.goal_id AND g.deleted_at IS NULL
LEFT JOIN goal_milestones gm ON gm.id = t.milestone_id
LEFT JOIN habits h ON h.id = t.habit_id AND h.deleted_at IS NULL
WHERE t.user_id = $1
  AND t.deleted_at IS NULL
  AND (
      sqlc.narg('archived_mode')::TEXT = 'all'
      OR (sqlc.narg('archived_mode')::TEXT = 'archived' AND t.archived_at IS NOT NULL)
      OR (COALESCE(sqlc.narg('archived_mode')::TEXT, 'active') = 'active' AND t.archived_at IS NULL)
  )
  AND (sqlc.narg('status_filter')::TEXT IS NULL OR t.status = sqlc.narg('status_filter'))
  AND (
      sqlc.narg('category_filter')::TEXT IS NULL
      OR (sqlc.narg('category_filter')::TEXT = 'uncategorized' AND t.category_id IS NULL)
      OR (sqlc.narg('category_filter')::TEXT <> 'uncategorized' AND t.category_id::TEXT = sqlc.narg('category_filter'))
  )
  AND (sqlc.narg('course_filter')::UUID IS NULL OR t.course_id = sqlc.narg('course_filter')::UUID)
  AND (sqlc.narg('org_filter')::UUID IS NULL OR t.org_id = sqlc.narg('org_filter')::UUID)
  AND (sqlc.narg('goal_filter')::UUID IS NULL OR t.goal_id = sqlc.narg('goal_filter')::UUID)
  AND (
      sqlc.narg('search_query')::TEXT IS NULL
      OR t.title ILIKE '%' || sqlc.narg('search_query')::TEXT || '%'
      OR COALESCE(t.description, '') ILIKE '%' || sqlc.narg('search_query')::TEXT || '%'
  )
  AND (
      sqlc.narg('due_on')::DATE IS NULL
      OR t.due_date = sqlc.narg('due_on')::DATE
      OR (t.due_at IS NOT NULL AND (t.due_at AT TIME ZONE COALESCE(sqlc.narg('tz')::TEXT, 'Asia/Jakarta'))::DATE = sqlc.narg('due_on')::DATE)
  )
ORDER BY
  CASE t.status
    WHEN 'in_progress' THEN 1
    WHEN 'todo' THEN 2
    WHEN 'inbox' THEN 3
    WHEN 'completed' THEN 4
    WHEN 'cancelled' THEN 5
    ELSE 6
  END,
  COALESCE(t.due_at, (t.due_date::TIMESTAMP AT TIME ZONE COALESCE(sqlc.narg('tz')::TEXT, 'Asia/Jakarta')), '9999-12-31 23:59:59+00'::TIMESTAMPTZ) ASC,
  t.created_at DESC
LIMIT $2 OFFSET $3;

-- name: CountTasksByUser :one
SELECT COUNT(*)::BIGINT
FROM tasks t
WHERE t.user_id = $1
  AND t.deleted_at IS NULL
  AND (
      sqlc.narg('archived_mode')::TEXT = 'all'
      OR (sqlc.narg('archived_mode')::TEXT = 'archived' AND t.archived_at IS NOT NULL)
      OR (COALESCE(sqlc.narg('archived_mode')::TEXT, 'active') = 'active' AND t.archived_at IS NULL)
  )
  AND (sqlc.narg('status_filter')::TEXT IS NULL OR t.status = sqlc.narg('status_filter'))
  AND (
      sqlc.narg('category_filter')::TEXT IS NULL
      OR (sqlc.narg('category_filter')::TEXT = 'uncategorized' AND t.category_id IS NULL)
      OR (sqlc.narg('category_filter')::TEXT <> 'uncategorized' AND t.category_id::TEXT = sqlc.narg('category_filter'))
  )
  AND (sqlc.narg('course_filter')::UUID IS NULL OR t.course_id = sqlc.narg('course_filter')::UUID)
  AND (sqlc.narg('org_filter')::UUID IS NULL OR t.org_id = sqlc.narg('org_filter')::UUID)
  AND (sqlc.narg('goal_filter')::UUID IS NULL OR t.goal_id = sqlc.narg('goal_filter')::UUID)
  AND (
      sqlc.narg('search_query')::TEXT IS NULL
      OR t.title ILIKE '%' || sqlc.narg('search_query')::TEXT || '%'
      OR COALESCE(t.description, '') ILIKE '%' || sqlc.narg('search_query')::TEXT || '%'
  )
  AND (
      sqlc.narg('due_on')::DATE IS NULL
      OR t.due_date = sqlc.narg('due_on')::DATE
      OR (t.due_at IS NOT NULL AND (t.due_at AT TIME ZONE COALESCE(sqlc.narg('tz')::TEXT, 'Asia/Jakarta'))::DATE = sqlc.narg('due_on')::DATE)
  );

-- name: CountInboxTasksByUser :one
SELECT COUNT(*)::BIGINT
FROM tasks
WHERE user_id = $1
  AND deleted_at IS NULL
  AND archived_at IS NULL
  AND status = 'inbox';

-- name: ListWeekDaySummaryByUser :many
SELECT
    COALESCE(t.due_date, (t.due_at AT TIME ZONE $4::TEXT)::DATE) AS day_date,
    COUNT(*)::BIGINT AS total_count,
    COUNT(*) FILTER (WHERE t.status = 'completed')::BIGINT AS completed_count
FROM tasks t
WHERE t.user_id = $1
  AND t.deleted_at IS NULL
  AND t.archived_at IS NULL
  AND t.status != 'cancelled'
  AND t.status != 'inbox'
  AND COALESCE(t.due_date, (t.due_at AT TIME ZONE $4::TEXT)::DATE) BETWEEN $2::DATE AND $3::DATE
GROUP BY 1
ORDER BY 1 ASC;

-- name: UpdateTask :one
UPDATE tasks
SET category_id = $3,
    goal_id = $4,
    milestone_id = $5,
    habit_id = $6,
    title = $7,
    description = $8,
    notes = $9,
    submission_location = $10,
    priority = $11,
    status = $12,
    due_date = $13,
    due_at = $14,
    start_time = $15,
    end_time = $16,
    completed_at = $17,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
RETURNING id, user_id, category_id, course_id, org_id, goal_id, milestone_id, habit_id, title, description, notes, submission_location, priority, status, due_date, due_at, start_time, end_time, completed_at, archived_at, created_at, updated_at, deleted_at;

-- name: SyncMonthlyChecklistsByTaskStatus :exec
UPDATE monthly_checklist_items
SET status = $3,
    updated_at = NOW()
WHERE linked_task_id = $1 AND user_id = $2 AND status NOT IN ('cancelled', 'archived');

-- name: AutoUnlinkMonthlyChecklistsByTask :exec
UPDATE monthly_checklist_items
SET linked_task_id = NULL,
    unlinked_reason = $3,
    updated_at = NOW()
WHERE linked_task_id = $1 AND user_id = $2;

-- name: ArchiveTask :one
UPDATE tasks
SET archived_at = CASE WHEN $3::BOOLEAN THEN COALESCE(archived_at, NOW()) ELSE NULL END,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
RETURNING id, user_id, category_id, course_id, org_id, goal_id, milestone_id, habit_id, title, description, notes, submission_location, priority, status, due_date, due_at, start_time, end_time, completed_at, archived_at, created_at, updated_at, deleted_at;

-- name: SoftDeleteTask :execrows
UPDATE tasks
SET deleted_at = NOW(),
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL;

-- name: CompleteTask :one
UPDATE tasks
SET status = 'completed',
    completed_at = COALESCE(completed_at, NOW()),
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
RETURNING id, user_id, category_id, course_id, org_id, goal_id, milestone_id, habit_id, title, description, notes, submission_location, priority, status, due_date, due_at, start_time, end_time, completed_at, archived_at, created_at, updated_at, deleted_at;

-- name: ReopenTask :one
UPDATE tasks
SET status = $3,
    completed_at = NULL,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
RETURNING id, user_id, category_id, course_id, org_id, goal_id, milestone_id, habit_id, title, description, notes, submission_location, priority, status, due_date, due_at, start_time, end_time, completed_at, archived_at, created_at, updated_at, deleted_at;

-- name: CancelFuturePlannedWorkSessionsByTask :execrows
UPDATE task_work_sessions
SET status = 'cancelled',
    updated_at = NOW()
WHERE task_id = $1
  AND user_id = $2
  AND status = 'planned'
  AND start_at > NOW();

-- name: ListWorkSessionsByTask :many
SELECT id, task_id, user_id, start_at, end_at, status, notes, created_at, updated_at
FROM task_work_sessions
WHERE task_id = $1 AND user_id = $2
ORDER BY start_at ASC;

-- name: GetWorkSessionByID :one
SELECT id, task_id, user_id, start_at, end_at, status, notes, created_at, updated_at
FROM task_work_sessions
WHERE id = $1 AND user_id = $2
LIMIT 1;

-- name: FindOverlappingWorkSessions :many
SELECT ws.id, ws.task_id, t.title AS task_title, ws.start_at, ws.end_at
FROM task_work_sessions ws
JOIN tasks t ON t.id = ws.task_id
WHERE ws.user_id = $1
  AND t.deleted_at IS NULL
  AND ws.status != 'cancelled'
  AND ws.id != $2
  AND ws.start_at < $4
  AND ws.end_at > $3
ORDER BY ws.start_at ASC;

-- name: CreateWorkSession :one
INSERT INTO task_work_sessions (
    id,
    task_id,
    user_id,
    start_at,
    end_at,
    status,
    notes
) VALUES (
    $1, $2, $3, $4, $5, $6, $7
)
RETURNING id, task_id, user_id, start_at, end_at, status, notes, created_at, updated_at;

-- name: UpdateWorkSession :one
UPDATE task_work_sessions
SET start_at = $3,
    end_at = $4,
    status = $5,
    notes = $6,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2
RETURNING id, task_id, user_id, start_at, end_at, status, notes, created_at, updated_at;

-- name: DeleteWorkSession :execrows
DELETE FROM task_work_sessions
WHERE id = $1 AND user_id = $2;

-- name: ListChecklistItemsByTask :many
SELECT ci.id, ci.task_id, ci.title, ci.is_completed, ci.position, ci.created_at, ci.updated_at
FROM task_checklist_items ci
JOIN tasks t ON t.id = ci.task_id
WHERE ci.task_id = $1 AND t.user_id = $2 AND t.deleted_at IS NULL
ORDER BY ci.position ASC, ci.created_at ASC;

-- name: CreateChecklistItem :one
INSERT INTO task_checklist_items (
    id,
    task_id,
    title,
    is_completed,
    position
)
SELECT $1, t.id, $3, $4, $5
FROM tasks t
WHERE t.id = $2 AND t.user_id = $6 AND t.deleted_at IS NULL
RETURNING id, task_id, title, is_completed, position, created_at, updated_at;

-- name: GetChecklistItemByID :one
SELECT ci.id, ci.task_id, ci.title, ci.is_completed, ci.position, ci.created_at, ci.updated_at
FROM task_checklist_items ci
JOIN tasks t ON t.id = ci.task_id
WHERE ci.id = $1 AND t.user_id = $2 AND t.deleted_at IS NULL
LIMIT 1;

-- name: UpdateChecklistItem :one
UPDATE task_checklist_items ci
SET title = $3,
    is_completed = $4,
    position = $5,
    updated_at = NOW()
FROM tasks t
WHERE ci.id = $1 AND ci.task_id = t.id AND t.user_id = $2 AND t.deleted_at IS NULL
RETURNING ci.id, ci.task_id, ci.title, ci.is_completed, ci.position, ci.created_at, ci.updated_at;

-- name: DeleteChecklistItem :execrows
DELETE FROM task_checklist_items ci
USING tasks t
WHERE ci.id = $1 AND ci.task_id = t.id AND t.user_id = $2 AND t.deleted_at IS NULL;

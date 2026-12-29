-- ============================================================================
-- GOALS & MILESTONES
-- ============================================================================

-- name: ListGoalsByUser :many
SELECT
    g.id,
    g.user_id,
    g.parent_goal_id,
    g.category_id,
    g.title,
    g.description,
    g.goal_type,
    g.start_date,
    g.target_date,
    g.status,
    g.progress_mode,
    g.current_value::DOUBLE PRECISION AS current_value,
    g.target_value::DOUBLE PRECISION AS target_value,
    g.manual_progress,
    g.archived_at,
    g.created_at,
    g.updated_at,
    g.deleted_at,
    c.name AS category_name,
    c.color_hex AS category_color_hex,
    pg.title AS parent_goal_title,
    (SELECT COUNT(*)::BIGINT FROM goals cg WHERE cg.parent_goal_id = g.id AND cg.deleted_at IS NULL) AS child_count,
    (SELECT COUNT(*)::BIGINT FROM goal_milestones gm WHERE gm.goal_id = g.id AND gm.status NOT IN ('cancelled', 'archived')) AS milestone_active_total,
    (SELECT COUNT(*)::BIGINT FROM goal_milestones gm WHERE gm.goal_id = g.id AND gm.status = 'completed') AS milestone_completed_total,
    (SELECT COUNT(*)::BIGINT FROM tasks t WHERE t.goal_id = g.id AND t.deleted_at IS NULL AND t.archived_at IS NULL) AS linked_tasks_count
FROM goals g
LEFT JOIN categories c ON c.id = g.category_id AND c.deleted_at IS NULL
LEFT JOIN goals pg ON pg.id = g.parent_goal_id AND pg.deleted_at IS NULL
WHERE g.user_id = $1
  AND g.deleted_at IS NULL
  AND ($2::BOOLEAN IS TRUE OR g.archived_at IS NULL)
  AND ($3::TEXT IS NULL OR g.status = $3)
  AND ($4::TEXT IS NULL OR g.goal_type = $4)
  AND (
      $5::TEXT IS NULL
      OR g.title ILIKE '%' || $5::TEXT || '%'
      OR COALESCE(g.description, '') ILIKE '%' || $5::TEXT || '%'
  )
ORDER BY g.parent_goal_id NULLS FIRST, g.target_date ASC NULLS LAST, g.created_at DESC;

-- name: GetGoalByID :one
SELECT
    g.id,
    g.user_id,
    g.parent_goal_id,
    g.category_id,
    g.title,
    g.description,
    g.goal_type,
    g.start_date,
    g.target_date,
    g.status,
    g.progress_mode,
    g.current_value::DOUBLE PRECISION AS current_value,
    g.target_value::DOUBLE PRECISION AS target_value,
    g.manual_progress,
    g.archived_at,
    g.created_at,
    g.updated_at,
    g.deleted_at,
    c.name AS category_name,
    c.color_hex AS category_color_hex,
    pg.title AS parent_goal_title,
    (SELECT COUNT(*)::BIGINT FROM goals cg WHERE cg.parent_goal_id = g.id AND cg.deleted_at IS NULL) AS child_count,
    (SELECT COUNT(*)::BIGINT FROM goal_milestones gm WHERE gm.goal_id = g.id AND gm.status NOT IN ('cancelled', 'archived')) AS milestone_active_total,
    (SELECT COUNT(*)::BIGINT FROM goal_milestones gm WHERE gm.goal_id = g.id AND gm.status = 'completed') AS milestone_completed_total,
    (SELECT COUNT(*)::BIGINT FROM tasks t WHERE t.goal_id = g.id AND t.deleted_at IS NULL AND t.archived_at IS NULL) AS linked_tasks_count
FROM goals g
LEFT JOIN categories c ON c.id = g.category_id AND c.deleted_at IS NULL
LEFT JOIN goals pg ON pg.id = g.parent_goal_id AND pg.deleted_at IS NULL
WHERE g.id = $1 AND g.user_id = $2 AND g.deleted_at IS NULL
LIMIT 1;

-- name: CreateGoal :one
INSERT INTO goals (
    id, user_id, parent_goal_id, category_id, title, description, goal_type,
    start_date, target_date, status, progress_mode, current_value, target_value, manual_progress
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12::NUMERIC, $13::NUMERIC, $14
)
RETURNING id, user_id, parent_goal_id, category_id, title, description, goal_type, start_date, target_date, status, progress_mode, current_value::DOUBLE PRECISION AS current_value, target_value::DOUBLE PRECISION AS target_value, manual_progress, archived_at, created_at, updated_at, deleted_at;

-- name: UpdateGoal :one
UPDATE goals
SET parent_goal_id = $3,
    category_id = $4,
    title = $5,
    description = $6,
    goal_type = $7,
    start_date = $8,
    target_date = $9,
    status = $10,
    progress_mode = $11,
    current_value = $12::NUMERIC,
    target_value = $13::NUMERIC,
    manual_progress = $14,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
RETURNING id, user_id, parent_goal_id, category_id, title, description, goal_type, start_date, target_date, status, progress_mode, current_value::DOUBLE PRECISION AS current_value, target_value::DOUBLE PRECISION AS target_value, manual_progress, archived_at, created_at, updated_at, deleted_at;

-- name: ArchiveGoal :one
UPDATE goals
SET archived_at = CASE WHEN $3::BOOLEAN THEN COALESCE(archived_at, NOW()) ELSE NULL END,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
RETURNING id, user_id, parent_goal_id, category_id, title, description, goal_type, start_date, target_date, status, progress_mode, current_value::DOUBLE PRECISION AS current_value, target_value::DOUBLE PRECISION AS target_value, manual_progress, archived_at, created_at, updated_at, deleted_at;

-- name: SoftDeleteGoal :execrows
UPDATE goals
SET deleted_at = NOW(),
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL;

-- name: ListChildGoals :many
SELECT
    g.id,
    g.user_id,
    g.parent_goal_id,
    g.category_id,
    g.title,
    g.description,
    g.goal_type,
    g.start_date,
    g.target_date,
    g.status,
    g.progress_mode,
    g.current_value::DOUBLE PRECISION AS current_value,
    g.target_value::DOUBLE PRECISION AS target_value,
    g.manual_progress,
    g.archived_at,
    g.created_at,
    g.updated_at,
    g.deleted_at,
    c.name AS category_name,
    c.color_hex AS category_color_hex,
    pg.title AS parent_goal_title,
    0::BIGINT AS child_count,
    (SELECT COUNT(*)::BIGINT FROM goal_milestones gm WHERE gm.goal_id = g.id AND gm.status NOT IN ('cancelled', 'archived')) AS milestone_active_total,
    (SELECT COUNT(*)::BIGINT FROM goal_milestones gm WHERE gm.goal_id = g.id AND gm.status = 'completed') AS milestone_completed_total,
    (SELECT COUNT(*)::BIGINT FROM tasks t WHERE t.goal_id = g.id AND t.deleted_at IS NULL AND t.archived_at IS NULL) AS linked_tasks_count
FROM goals g
LEFT JOIN categories c ON c.id = g.category_id AND c.deleted_at IS NULL
LEFT JOIN goals pg ON pg.id = g.parent_goal_id AND pg.deleted_at IS NULL
WHERE g.parent_goal_id = $1 AND g.user_id = $2 AND g.deleted_at IS NULL
ORDER BY g.target_date ASC NULLS LAST, g.created_at ASC;

-- name: ListMilestonesByGoal :many
SELECT id, goal_id, user_id, title, target_date, status, position, created_at, updated_at
FROM goal_milestones
WHERE goal_id = $1 AND user_id = $2
ORDER BY position ASC, created_at ASC;

-- name: GetMilestoneByID :one
SELECT id, goal_id, user_id, title, target_date, status, position, created_at, updated_at
FROM goal_milestones
WHERE id = $1 AND user_id = $2
LIMIT 1;

-- name: CreateGoalMilestone :one
INSERT INTO goal_milestones (id, goal_id, user_id, title, target_date, status, position)
SELECT $1, g.id, $2, $4, $5, $6, $7
FROM goals g
WHERE g.id = $3 AND g.user_id = $2 AND g.deleted_at IS NULL
RETURNING id, goal_id, user_id, title, target_date, status, position, created_at, updated_at;

-- name: UpdateGoalMilestone :one
UPDATE goal_milestones
SET title = $3,
    target_date = $4,
    status = $5,
    position = $6,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2
RETURNING id, goal_id, user_id, title, target_date, status, position, created_at, updated_at;

-- name: DeleteGoalMilestone :execrows
DELETE FROM goal_milestones
WHERE id = $1 AND user_id = $2;

-- ============================================================================
-- MONTHLY PLANS, SECTIONS, GOALS & CHECKLISTS
-- ============================================================================

-- name: GetMonthlyPlanByYearMonth :one
SELECT id, user_id, year, month, main_focus, created_at, updated_at, deleted_at
FROM monthly_plans
WHERE user_id = $1 AND year = $2 AND month = $3 AND deleted_at IS NULL
LIMIT 1;

-- name: UpsertMonthlyPlan :one
INSERT INTO monthly_plans (id, user_id, year, month, main_focus)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (user_id, year, month) WHERE deleted_at IS NULL
DO UPDATE SET main_focus = COALESCE(EXCLUDED.main_focus, monthly_plans.main_focus), updated_at = NOW()
RETURNING id, user_id, year, month, main_focus, created_at, updated_at, deleted_at;

-- name: UpdateMonthlyPlanFocus :one
UPDATE monthly_plans
SET main_focus = $4,
    updated_at = NOW()
WHERE user_id = $1 AND year = $2 AND month = $3 AND deleted_at IS NULL
RETURNING id, user_id, year, month, main_focus, created_at, updated_at, deleted_at;

-- name: ListMonthlyPlanSections :many
SELECT mps.id, mps.monthly_plan_id, mps.title, mps.position
FROM monthly_plan_sections mps
JOIN monthly_plans mp ON mp.id = mps.monthly_plan_id
WHERE mps.monthly_plan_id = $1 AND mp.user_id = $2 AND mp.deleted_at IS NULL
ORDER BY mps.position ASC, mps.title ASC;

-- name: GetMonthlyPlanSectionByID :one
SELECT mps.id, mps.monthly_plan_id, mps.title, mps.position
FROM monthly_plan_sections mps
JOIN monthly_plans mp ON mp.id = mps.monthly_plan_id
WHERE mps.id = $1 AND mp.user_id = $2 AND mp.deleted_at IS NULL
LIMIT 1;

-- name: CreateMonthlyPlanSection :one
INSERT INTO monthly_plan_sections (id, monthly_plan_id, title, position)
SELECT $1, mp.id, $3, $4
FROM monthly_plans mp
WHERE mp.id = $2 AND mp.user_id = $5 AND mp.deleted_at IS NULL
RETURNING id, monthly_plan_id, title, position;

-- name: UpdateMonthlyPlanSection :one
UPDATE monthly_plan_sections mps
SET title = $3,
    position = $4
FROM monthly_plans mp
WHERE mps.id = $1 AND mps.monthly_plan_id = mp.id AND mp.user_id = $2 AND mp.deleted_at IS NULL
RETURNING mps.id, mps.monthly_plan_id, mps.title, mps.position;

-- name: DeleteMonthlyPlanSection :execrows
DELETE FROM monthly_plan_sections mps
USING monthly_plans mp
WHERE mps.id = $1 AND mps.monthly_plan_id = mp.id AND mp.user_id = $2 AND mp.deleted_at IS NULL;

-- name: ListMonthlyGoalsByPlan :many
SELECT
    mg.id,
    mg.monthly_plan_id,
    mg.section_id,
    mg.user_id,
    mg.global_goal_id,
    mg.origin_monthly_goal_id,
    mg.title,
    mg.notes,
    mg.target_date,
    mg.status,
    mg.created_at,
    mg.updated_at,
    mg.deleted_at,
    g.title AS global_goal_title
FROM monthly_goals mg
LEFT JOIN goals g ON g.id = mg.global_goal_id AND g.deleted_at IS NULL
WHERE mg.monthly_plan_id = $1 AND mg.user_id = $2 AND mg.deleted_at IS NULL
ORDER BY mg.created_at ASC;

-- name: GetMonthlyGoalByID :one
SELECT
    mg.id,
    mg.monthly_plan_id,
    mg.section_id,
    mg.user_id,
    mg.global_goal_id,
    mg.origin_monthly_goal_id,
    mg.title,
    mg.notes,
    mg.target_date,
    mg.status,
    mg.created_at,
    mg.updated_at,
    mg.deleted_at,
    g.title AS global_goal_title
FROM monthly_goals mg
LEFT JOIN goals g ON g.id = mg.global_goal_id AND g.deleted_at IS NULL
WHERE mg.id = $1 AND mg.user_id = $2 AND mg.deleted_at IS NULL
LIMIT 1;

-- name: CreateMonthlyGoal :one
INSERT INTO monthly_goals (
    id, monthly_plan_id, section_id, user_id, global_goal_id, origin_monthly_goal_id, title, notes, target_date, status
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10
)
RETURNING id, monthly_plan_id, section_id, user_id, global_goal_id, origin_monthly_goal_id, title, notes, target_date, status, created_at, updated_at, deleted_at;

-- name: UpdateMonthlyGoal :one
UPDATE monthly_goals
SET section_id = $3,
    global_goal_id = $4,
    title = $5,
    notes = $6,
    target_date = $7,
    status = $8,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
RETURNING id, monthly_plan_id, section_id, user_id, global_goal_id, origin_monthly_goal_id, title, notes, target_date, status, created_at, updated_at, deleted_at;

-- name: SoftDeleteMonthlyGoal :execrows
UPDATE monthly_goals
SET deleted_at = NOW(),
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL;

-- name: ListMonthlyChecklistItemsByPlan :many
SELECT
    mci.id,
    mci.monthly_goal_id,
    mci.user_id,
    mci.linked_task_id,
    mci.title,
    mci.status,
    mci.unlinked_reason,
    mci.position,
    mci.created_at,
    mci.updated_at,
    t.title AS linked_task_title,
    t.status AS linked_task_status
FROM monthly_checklist_items mci
JOIN monthly_goals mg ON mg.id = mci.monthly_goal_id
LEFT JOIN tasks t ON t.id = mci.linked_task_id AND t.deleted_at IS NULL
WHERE mg.monthly_plan_id = $1 AND mci.user_id = $2 AND mg.deleted_at IS NULL
ORDER BY mci.position ASC, mci.created_at ASC;

-- name: ListMonthlyChecklistItemsByGoal :many
SELECT
    mci.id,
    mci.monthly_goal_id,
    mci.user_id,
    mci.linked_task_id,
    mci.title,
    mci.status,
    mci.unlinked_reason,
    mci.position,
    mci.created_at,
    mci.updated_at,
    t.title AS linked_task_title,
    t.status AS linked_task_status
FROM monthly_checklist_items mci
LEFT JOIN tasks t ON t.id = mci.linked_task_id AND t.deleted_at IS NULL
WHERE mci.monthly_goal_id = $1 AND mci.user_id = $2
ORDER BY mci.position ASC, mci.created_at ASC;

-- name: GetMonthlyChecklistItemByID :one
SELECT
    mci.id,
    mci.monthly_goal_id,
    mci.user_id,
    mci.linked_task_id,
    mci.title,
    mci.status,
    mci.unlinked_reason,
    mci.position,
    mci.created_at,
    mci.updated_at,
    t.title AS linked_task_title,
    t.status AS linked_task_status
FROM monthly_checklist_items mci
LEFT JOIN tasks t ON t.id = mci.linked_task_id AND t.deleted_at IS NULL
WHERE mci.id = $1 AND mci.user_id = $2
LIMIT 1;

-- name: CreateMonthlyChecklistItem :one
INSERT INTO monthly_checklist_items (
    id, monthly_goal_id, user_id, linked_task_id, title, status, unlinked_reason, position
)
SELECT $1, mg.id, $2, $4, $5, $6, $7, $8
FROM monthly_goals mg
WHERE mg.id = $3 AND mg.user_id = $2 AND mg.deleted_at IS NULL
RETURNING id, monthly_goal_id, user_id, linked_task_id, title, status, unlinked_reason, position, created_at, updated_at;

-- name: UpdateMonthlyChecklistItem :one
UPDATE monthly_checklist_items
SET title = $3,
    status = $4,
    position = $5,
    linked_task_id = $6,
    unlinked_reason = $7,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2
RETURNING id, monthly_goal_id, user_id, linked_task_id, title, status, unlinked_reason, position, created_at, updated_at;

-- name: DeleteMonthlyChecklistItem :execrows
DELETE FROM monthly_checklist_items
WHERE id = $1 AND user_id = $2;

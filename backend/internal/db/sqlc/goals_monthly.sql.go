package sqlc

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

const archiveGoal = `-- name: ArchiveGoal :one
UPDATE goals
SET archived_at = CASE WHEN $3::BOOLEAN THEN COALESCE(archived_at, NOW()) ELSE NULL END,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
RETURNING id, user_id, parent_goal_id, category_id, title, description, goal_type, start_date, target_date, status, progress_mode, current_value::DOUBLE PRECISION AS current_value, target_value::DOUBLE PRECISION AS target_value, manual_progress, archived_at, created_at, updated_at, deleted_at
`

type ArchiveGoalParams struct {
	ID       uuid.UUID `json:"id"`
	UserID   uuid.UUID `json:"user_id"`
	Archived bool      `json:"archived"`
}

func (q *Queries) ArchiveGoal(ctx context.Context, arg ArchiveGoalParams) (Goal, error) {
	row := q.db.QueryRow(ctx, archiveGoal, arg.ID, arg.UserID, arg.Archived)
	var i Goal
	err := row.Scan(
		&i.ID, &i.UserID, &i.ParentGoalID, &i.CategoryID, &i.Title, &i.Description, &i.GoalType,
		&i.StartDate, &i.TargetDate, &i.Status, &i.ProgressMode, &i.CurrentValue, &i.TargetValue,
		&i.ManualProgress, &i.ArchivedAt, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt,
	)
	return i, err
}

const createGoal = `-- name: CreateGoal :one
INSERT INTO goals (
    id, user_id, parent_goal_id, category_id, title, description, goal_type,
    start_date, target_date, status, progress_mode, current_value, target_value, manual_progress
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12::NUMERIC, $13::NUMERIC, $14
)
RETURNING id, user_id, parent_goal_id, category_id, title, description, goal_type, start_date, target_date, status, progress_mode, current_value::DOUBLE PRECISION AS current_value, target_value::DOUBLE PRECISION AS target_value, manual_progress, archived_at, created_at, updated_at, deleted_at
`

type CreateGoalParams struct {
	ID             uuid.UUID     `json:"id"`
	UserID         uuid.UUID     `json:"user_id"`
	ParentGoalID   uuid.NullUUID `json:"parent_goal_id"`
	CategoryID     uuid.NullUUID `json:"category_id"`
	Title          string        `json:"title"`
	Description    *string       `json:"description"`
	GoalType       string        `json:"goal_type"`
	StartDate      pgtype.Date   `json:"start_date"`
	TargetDate     pgtype.Date   `json:"target_date"`
	Status         string        `json:"status"`
	ProgressMode   string        `json:"progress_mode"`
	CurrentValue   float64       `json:"current_value"`
	TargetValue    *float64      `json:"target_value"`
	ManualProgress int16         `json:"manual_progress"`
}

func (q *Queries) CreateGoal(ctx context.Context, arg CreateGoalParams) (Goal, error) {
	row := q.db.QueryRow(ctx, createGoal,
		arg.ID, arg.UserID, arg.ParentGoalID, arg.CategoryID, arg.Title, arg.Description, arg.GoalType,
		arg.StartDate, arg.TargetDate, arg.Status, arg.ProgressMode, arg.CurrentValue, arg.TargetValue, arg.ManualProgress,
	)
	var i Goal
	err := row.Scan(
		&i.ID, &i.UserID, &i.ParentGoalID, &i.CategoryID, &i.Title, &i.Description, &i.GoalType,
		&i.StartDate, &i.TargetDate, &i.Status, &i.ProgressMode, &i.CurrentValue, &i.TargetValue,
		&i.ManualProgress, &i.ArchivedAt, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt,
	)
	return i, err
}

const createGoalMilestone = `-- name: CreateGoalMilestone :one
INSERT INTO goal_milestones (id, goal_id, user_id, title, target_date, status, position)
SELECT $1, g.id, $2, $4, $5, $6, $7
FROM goals g
WHERE g.id = $3 AND g.user_id = $2 AND g.deleted_at IS NULL
RETURNING id, goal_id, user_id, title, target_date, status, position, created_at, updated_at
`

type CreateGoalMilestoneParams struct {
	ID         uuid.UUID   `json:"id"`
	UserID     uuid.UUID   `json:"user_id"`
	GoalID     uuid.UUID   `json:"goal_id"`
	Title      string      `json:"title"`
	TargetDate pgtype.Date `json:"target_date"`
	Status     string      `json:"status"`
	Position   int32       `json:"position"`
}

func (q *Queries) CreateGoalMilestone(ctx context.Context, arg CreateGoalMilestoneParams) (GoalMilestone, error) {
	row := q.db.QueryRow(ctx, createGoalMilestone,
		arg.ID, arg.UserID, arg.GoalID, arg.Title, arg.TargetDate, arg.Status, arg.Position,
	)
	var i GoalMilestone
	err := row.Scan(&i.ID, &i.GoalID, &i.UserID, &i.Title, &i.TargetDate, &i.Status, &i.Position, &i.CreatedAt, &i.UpdatedAt)
	return i, err
}

const createMonthlyChecklistItem = `-- name: CreateMonthlyChecklistItem :one
INSERT INTO monthly_checklist_items (
    id, monthly_goal_id, user_id, linked_task_id, title, status, unlinked_reason, position
)
SELECT $1, mg.id, $2, $4, $5, $6, $7, $8
FROM monthly_goals mg
WHERE mg.id = $3 AND mg.user_id = $2 AND mg.deleted_at IS NULL
RETURNING id, monthly_goal_id, user_id, linked_task_id, title, status, unlinked_reason, position, created_at, updated_at
`

type CreateMonthlyChecklistItemParams struct {
	ID             uuid.UUID     `json:"id"`
	UserID         uuid.UUID     `json:"user_id"`
	MonthlyGoalID  uuid.UUID     `json:"monthly_goal_id"`
	LinkedTaskID   uuid.NullUUID `json:"linked_task_id"`
	Title          string        `json:"title"`
	Status         string        `json:"status"`
	UnlinkedReason *string       `json:"unlinked_reason"`
	Position       int32         `json:"position"`
}

func (q *Queries) CreateMonthlyChecklistItem(ctx context.Context, arg CreateMonthlyChecklistItemParams) (MonthlyChecklistItem, error) {
	row := q.db.QueryRow(ctx, createMonthlyChecklistItem,
		arg.ID, arg.UserID, arg.MonthlyGoalID, arg.LinkedTaskID, arg.Title, arg.Status, arg.UnlinkedReason, arg.Position,
	)
	var i MonthlyChecklistItem
	err := row.Scan(
		&i.ID, &i.MonthlyGoalID, &i.UserID, &i.LinkedTaskID, &i.Title,
		&i.Status, &i.UnlinkedReason, &i.Position, &i.CreatedAt, &i.UpdatedAt,
	)
	return i, err
}

const createMonthlyGoal = `-- name: CreateMonthlyGoal :one
INSERT INTO monthly_goals (
    id, monthly_plan_id, section_id, user_id, global_goal_id, origin_monthly_goal_id, title, notes, target_date, status
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10
)
RETURNING id, monthly_plan_id, section_id, user_id, global_goal_id, origin_monthly_goal_id, title, notes, target_date, status, created_at, updated_at, deleted_at
`

type CreateMonthlyGoalParams struct {
	ID                  uuid.UUID     `json:"id"`
	MonthlyPlanID       uuid.UUID     `json:"monthly_plan_id"`
	SectionID           uuid.NullUUID `json:"section_id"`
	UserID              uuid.UUID     `json:"user_id"`
	GlobalGoalID        uuid.NullUUID `json:"global_goal_id"`
	OriginMonthlyGoalID uuid.NullUUID `json:"origin_monthly_goal_id"`
	Title               string        `json:"title"`
	Notes               *string       `json:"notes"`
	TargetDate          pgtype.Date   `json:"target_date"`
	Status              string        `json:"status"`
}

func (q *Queries) CreateMonthlyGoal(ctx context.Context, arg CreateMonthlyGoalParams) (MonthlyGoal, error) {
	row := q.db.QueryRow(ctx, createMonthlyGoal,
		arg.ID, arg.MonthlyPlanID, arg.SectionID, arg.UserID, arg.GlobalGoalID, arg.OriginMonthlyGoalID,
		arg.Title, arg.Notes, arg.TargetDate, arg.Status,
	)
	var i MonthlyGoal
	err := row.Scan(
		&i.ID, &i.MonthlyPlanID, &i.SectionID, &i.UserID, &i.GlobalGoalID, &i.OriginMonthlyGoalID,
		&i.Title, &i.Notes, &i.TargetDate, &i.Status, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt,
	)
	return i, err
}

const createMonthlyPlanSection = `-- name: CreateMonthlyPlanSection :one
INSERT INTO monthly_plan_sections (id, monthly_plan_id, title, position)
SELECT $1, mp.id, $3, $4
FROM monthly_plans mp
WHERE mp.id = $2 AND mp.user_id = $5 AND mp.deleted_at IS NULL
RETURNING id, monthly_plan_id, title, position
`

type CreateMonthlyPlanSectionParams struct {
	ID            uuid.UUID `json:"id"`
	MonthlyPlanID uuid.UUID `json:"monthly_plan_id"`
	Title         string    `json:"title"`
	Position      int32     `json:"position"`
	UserID        uuid.UUID `json:"user_id"`
}

func (q *Queries) CreateMonthlyPlanSection(ctx context.Context, arg CreateMonthlyPlanSectionParams) (MonthlyPlanSection, error) {
	row := q.db.QueryRow(ctx, createMonthlyPlanSection, arg.ID, arg.MonthlyPlanID, arg.Title, arg.Position, arg.UserID)
	var i MonthlyPlanSection
	err := row.Scan(&i.ID, &i.MonthlyPlanID, &i.Title, &i.Position)
	return i, err
}

const deleteGoalMilestone = `-- name: DeleteGoalMilestone :execrows
DELETE FROM goal_milestones
WHERE id = $1 AND user_id = $2
`

type DeleteGoalMilestoneParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) DeleteGoalMilestone(ctx context.Context, arg DeleteGoalMilestoneParams) (int64, error) {
	tag, err := q.db.Exec(ctx, deleteGoalMilestone, arg.ID, arg.UserID)
	return tag.RowsAffected(), err
}

const deleteMonthlyChecklistItem = `-- name: DeleteMonthlyChecklistItem :execrows
DELETE FROM monthly_checklist_items
WHERE id = $1 AND user_id = $2
`

type DeleteMonthlyChecklistItemParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) DeleteMonthlyChecklistItem(ctx context.Context, arg DeleteMonthlyChecklistItemParams) (int64, error) {
	tag, err := q.db.Exec(ctx, deleteMonthlyChecklistItem, arg.ID, arg.UserID)
	return tag.RowsAffected(), err
}

const deleteMonthlyPlanSection = `-- name: DeleteMonthlyPlanSection :execrows
DELETE FROM monthly_plan_sections mps
USING monthly_plans mp
WHERE mps.id = $1 AND mps.monthly_plan_id = mp.id AND mp.user_id = $2 AND mp.deleted_at IS NULL
`

type DeleteMonthlyPlanSectionParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) DeleteMonthlyPlanSection(ctx context.Context, arg DeleteMonthlyPlanSectionParams) (int64, error) {
	tag, err := q.db.Exec(ctx, deleteMonthlyPlanSection, arg.ID, arg.UserID)
	return tag.RowsAffected(), err
}

const getGoalByID = `-- name: GetGoalByID :one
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
LIMIT 1
`

type GetGoalByIDParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

type GetGoalByIDRow struct {
	ID                      uuid.UUID     `json:"id"`
	UserID                  uuid.UUID     `json:"user_id"`
	ParentGoalID            uuid.NullUUID `json:"parent_goal_id"`
	CategoryID              uuid.NullUUID `json:"category_id"`
	Title                   string        `json:"title"`
	Description             *string       `json:"description"`
	GoalType                string        `json:"goal_type"`
	StartDate               pgtype.Date   `json:"start_date"`
	TargetDate              pgtype.Date   `json:"target_date"`
	Status                  string        `json:"status"`
	ProgressMode            string        `json:"progress_mode"`
	CurrentValue            float64       `json:"current_value"`
	TargetValue             *float64      `json:"target_value"`
	ManualProgress          int16         `json:"manual_progress"`
	ArchivedAt              *time.Time    `json:"archived_at"`
	CreatedAt               time.Time     `json:"created_at"`
	UpdatedAt               time.Time     `json:"updated_at"`
	DeletedAt               *time.Time    `json:"deleted_at"`
	CategoryName            *string       `json:"category_name"`
	CategoryColorHex        *string       `json:"category_color_hex"`
	ParentGoalTitle         *string       `json:"parent_goal_title"`
	ChildCount              int64         `json:"child_count"`
	MilestoneActiveTotal    int64         `json:"milestone_active_total"`
	MilestoneCompletedTotal int64         `json:"milestone_completed_total"`
	LinkedTasksCount        int64         `json:"linked_tasks_count"`
}

func (q *Queries) GetGoalByID(ctx context.Context, arg GetGoalByIDParams) (GetGoalByIDRow, error) {
	row := q.db.QueryRow(ctx, getGoalByID, arg.ID, arg.UserID)
	var i GetGoalByIDRow
	err := row.Scan(
		&i.ID, &i.UserID, &i.ParentGoalID, &i.CategoryID, &i.Title, &i.Description, &i.GoalType,
		&i.StartDate, &i.TargetDate, &i.Status, &i.ProgressMode, &i.CurrentValue, &i.TargetValue,
		&i.ManualProgress, &i.ArchivedAt, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt,
		&i.CategoryName, &i.CategoryColorHex, &i.ParentGoalTitle,
		&i.ChildCount, &i.MilestoneActiveTotal, &i.MilestoneCompletedTotal, &i.LinkedTasksCount,
	)
	return i, err
}

const getMilestoneByID = `-- name: GetMilestoneByID :one
SELECT id, goal_id, user_id, title, target_date, status, position, created_at, updated_at
FROM goal_milestones
WHERE id = $1 AND user_id = $2
LIMIT 1
`

type GetMilestoneByIDParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) GetMilestoneByID(ctx context.Context, arg GetMilestoneByIDParams) (GoalMilestone, error) {
	row := q.db.QueryRow(ctx, getMilestoneByID, arg.ID, arg.UserID)
	var i GoalMilestone
	err := row.Scan(&i.ID, &i.GoalID, &i.UserID, &i.Title, &i.TargetDate, &i.Status, &i.Position, &i.CreatedAt, &i.UpdatedAt)
	return i, err
}

const getMonthlyChecklistItemByID = `-- name: GetMonthlyChecklistItemByID :one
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
LIMIT 1
`

type GetMonthlyChecklistItemByIDParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

type GetMonthlyChecklistItemByIDRow struct {
	ID               uuid.UUID     `json:"id"`
	MonthlyGoalID    uuid.UUID     `json:"monthly_goal_id"`
	UserID           uuid.UUID     `json:"user_id"`
	LinkedTaskID     uuid.NullUUID `json:"linked_task_id"`
	Title            string        `json:"title"`
	Status           string        `json:"status"`
	UnlinkedReason   *string       `json:"unlinked_reason"`
	Position         int32         `json:"position"`
	CreatedAt        time.Time     `json:"created_at"`
	UpdatedAt        time.Time     `json:"updated_at"`
	LinkedTaskTitle  *string       `json:"linked_task_title"`
	LinkedTaskStatus *string       `json:"linked_task_status"`
}

func (q *Queries) GetMonthlyChecklistItemByID(ctx context.Context, arg GetMonthlyChecklistItemByIDParams) (GetMonthlyChecklistItemByIDRow, error) {
	row := q.db.QueryRow(ctx, getMonthlyChecklistItemByID, arg.ID, arg.UserID)
	var i GetMonthlyChecklistItemByIDRow
	err := row.Scan(
		&i.ID, &i.MonthlyGoalID, &i.UserID, &i.LinkedTaskID, &i.Title, &i.Status,
		&i.UnlinkedReason, &i.Position, &i.CreatedAt, &i.UpdatedAt, &i.LinkedTaskTitle, &i.LinkedTaskStatus,
	)
	return i, err
}

const getMonthlyGoalByID = `-- name: GetMonthlyGoalByID :one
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
LIMIT 1
`

type GetMonthlyGoalByIDParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

type GetMonthlyGoalByIDRow struct {
	ID                  uuid.UUID     `json:"id"`
	MonthlyPlanID       uuid.UUID     `json:"monthly_plan_id"`
	SectionID           uuid.NullUUID `json:"section_id"`
	UserID              uuid.UUID     `json:"user_id"`
	GlobalGoalID        uuid.NullUUID `json:"global_goal_id"`
	OriginMonthlyGoalID uuid.NullUUID `json:"origin_monthly_goal_id"`
	Title               string        `json:"title"`
	Notes               *string       `json:"notes"`
	TargetDate          pgtype.Date   `json:"target_date"`
	Status              string        `json:"status"`
	CreatedAt           time.Time     `json:"created_at"`
	UpdatedAt           time.Time     `json:"updated_at"`
	DeletedAt           *time.Time    `json:"deleted_at"`
	GlobalGoalTitle     *string       `json:"global_goal_title"`
}

func (q *Queries) GetMonthlyGoalByID(ctx context.Context, arg GetMonthlyGoalByIDParams) (GetMonthlyGoalByIDRow, error) {
	row := q.db.QueryRow(ctx, getMonthlyGoalByID, arg.ID, arg.UserID)
	var i GetMonthlyGoalByIDRow
	err := row.Scan(
		&i.ID, &i.MonthlyPlanID, &i.SectionID, &i.UserID, &i.GlobalGoalID, &i.OriginMonthlyGoalID,
		&i.Title, &i.Notes, &i.TargetDate, &i.Status, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt, &i.GlobalGoalTitle,
	)
	return i, err
}

const getMonthlyPlanByYearMonth = `-- name: GetMonthlyPlanByYearMonth :one
SELECT id, user_id, year, month, main_focus, created_at, updated_at, deleted_at
FROM monthly_plans
WHERE user_id = $1 AND year = $2 AND month = $3 AND deleted_at IS NULL
LIMIT 1
`

type GetMonthlyPlanByYearMonthParams struct {
	UserID uuid.UUID `json:"user_id"`
	Year   int16     `json:"year"`
	Month  int16     `json:"month"`
}

func (q *Queries) GetMonthlyPlanByYearMonth(ctx context.Context, arg GetMonthlyPlanByYearMonthParams) (MonthlyPlan, error) {
	row := q.db.QueryRow(ctx, getMonthlyPlanByYearMonth, arg.UserID, arg.Year, arg.Month)
	var i MonthlyPlan
	err := row.Scan(&i.ID, &i.UserID, &i.Year, &i.Month, &i.MainFocus, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt)
	return i, err
}

const getMonthlyPlanSectionByID = `-- name: GetMonthlyPlanSectionByID :one
SELECT mps.id, mps.monthly_plan_id, mps.title, mps.position
FROM monthly_plan_sections mps
JOIN monthly_plans mp ON mp.id = mps.monthly_plan_id
WHERE mps.id = $1 AND mp.user_id = $2 AND mp.deleted_at IS NULL
LIMIT 1
`

type GetMonthlyPlanSectionByIDParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) GetMonthlyPlanSectionByID(ctx context.Context, arg GetMonthlyPlanSectionByIDParams) (MonthlyPlanSection, error) {
	row := q.db.QueryRow(ctx, getMonthlyPlanSectionByID, arg.ID, arg.UserID)
	var i MonthlyPlanSection
	err := row.Scan(&i.ID, &i.MonthlyPlanID, &i.Title, &i.Position)
	return i, err
}

const listChildGoals = `-- name: ListChildGoals :many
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
ORDER BY g.target_date ASC NULLS LAST, g.created_at ASC
`

type ListChildGoalsParams struct {
	ParentGoalID uuid.NullUUID `json:"parent_goal_id"`
	UserID       uuid.UUID     `json:"user_id"`
}

func (q *Queries) ListChildGoals(ctx context.Context, arg ListChildGoalsParams) ([]GetGoalByIDRow, error) {
	rows, err := q.db.Query(ctx, listChildGoals, arg.ParentGoalID, arg.UserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []GetGoalByIDRow{}
	for rows.Next() {
		var i GetGoalByIDRow
		if err := rows.Scan(
			&i.ID, &i.UserID, &i.ParentGoalID, &i.CategoryID, &i.Title, &i.Description, &i.GoalType,
			&i.StartDate, &i.TargetDate, &i.Status, &i.ProgressMode, &i.CurrentValue, &i.TargetValue,
			&i.ManualProgress, &i.ArchivedAt, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt,
			&i.CategoryName, &i.CategoryColorHex, &i.ParentGoalTitle,
			&i.ChildCount, &i.MilestoneActiveTotal, &i.MilestoneCompletedTotal, &i.LinkedTasksCount,
		); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, rows.Err()
}

const listGoalsByUser = `-- name: ListGoalsByUser :many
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
ORDER BY g.parent_goal_id NULLS FIRST, g.target_date ASC NULLS LAST, g.created_at DESC
`

type ListGoalsByUserParams struct {
	UserID          uuid.UUID `json:"user_id"`
	IncludeArchived *bool     `json:"include_archived"`
	StatusFilter    *string   `json:"status_filter"`
	GoalTypeFilter  *string   `json:"goal_type_filter"`
	SearchQuery     *string   `json:"search_query"`
}

func (q *Queries) ListGoalsByUser(ctx context.Context, arg ListGoalsByUserParams) ([]GetGoalByIDRow, error) {
	rows, err := q.db.Query(ctx, listGoalsByUser, arg.UserID, arg.IncludeArchived, arg.StatusFilter, arg.GoalTypeFilter, arg.SearchQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []GetGoalByIDRow{}
	for rows.Next() {
		var i GetGoalByIDRow
		if err := rows.Scan(
			&i.ID, &i.UserID, &i.ParentGoalID, &i.CategoryID, &i.Title, &i.Description, &i.GoalType,
			&i.StartDate, &i.TargetDate, &i.Status, &i.ProgressMode, &i.CurrentValue, &i.TargetValue,
			&i.ManualProgress, &i.ArchivedAt, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt,
			&i.CategoryName, &i.CategoryColorHex, &i.ParentGoalTitle,
			&i.ChildCount, &i.MilestoneActiveTotal, &i.MilestoneCompletedTotal, &i.LinkedTasksCount,
		); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, rows.Err()
}

const listMilestonesByGoal = `-- name: ListMilestonesByGoal :many
SELECT id, goal_id, user_id, title, target_date, status, position, created_at, updated_at
FROM goal_milestones
WHERE goal_id = $1 AND user_id = $2
ORDER BY position ASC, created_at ASC
`

type ListMilestonesByGoalParams struct {
	GoalID uuid.UUID `json:"goal_id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) ListMilestonesByGoal(ctx context.Context, arg ListMilestonesByGoalParams) ([]GoalMilestone, error) {
	rows, err := q.db.Query(ctx, listMilestonesByGoal, arg.GoalID, arg.UserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []GoalMilestone{}
	for rows.Next() {
		var i GoalMilestone
		if err := rows.Scan(&i.ID, &i.GoalID, &i.UserID, &i.Title, &i.TargetDate, &i.Status, &i.Position, &i.CreatedAt, &i.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, rows.Err()
}

const listMonthlyChecklistItemsByGoal = `-- name: ListMonthlyChecklistItemsByGoal :many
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
ORDER BY mci.position ASC, mci.created_at ASC
`

type ListMonthlyChecklistItemsByGoalParams struct {
	MonthlyGoalID uuid.UUID `json:"monthly_goal_id"`
	UserID        uuid.UUID `json:"user_id"`
}

func (q *Queries) ListMonthlyChecklistItemsByGoal(ctx context.Context, arg ListMonthlyChecklistItemsByGoalParams) ([]GetMonthlyChecklistItemByIDRow, error) {
	rows, err := q.db.Query(ctx, listMonthlyChecklistItemsByGoal, arg.MonthlyGoalID, arg.UserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []GetMonthlyChecklistItemByIDRow{}
	for rows.Next() {
		var i GetMonthlyChecklistItemByIDRow
		if err := rows.Scan(
			&i.ID, &i.MonthlyGoalID, &i.UserID, &i.LinkedTaskID, &i.Title, &i.Status,
			&i.UnlinkedReason, &i.Position, &i.CreatedAt, &i.UpdatedAt, &i.LinkedTaskTitle, &i.LinkedTaskStatus,
		); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, rows.Err()
}

const listMonthlyChecklistItemsByPlan = `-- name: ListMonthlyChecklistItemsByPlan :many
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
ORDER BY mci.position ASC, mci.created_at ASC
`

type ListMonthlyChecklistItemsByPlanParams struct {
	MonthlyPlanID uuid.UUID `json:"monthly_plan_id"`
	UserID        uuid.UUID `json:"user_id"`
}

func (q *Queries) ListMonthlyChecklistItemsByPlan(ctx context.Context, arg ListMonthlyChecklistItemsByPlanParams) ([]GetMonthlyChecklistItemByIDRow, error) {
	rows, err := q.db.Query(ctx, listMonthlyChecklistItemsByPlan, arg.MonthlyPlanID, arg.UserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []GetMonthlyChecklistItemByIDRow{}
	for rows.Next() {
		var i GetMonthlyChecklistItemByIDRow
		if err := rows.Scan(
			&i.ID, &i.MonthlyGoalID, &i.UserID, &i.LinkedTaskID, &i.Title, &i.Status,
			&i.UnlinkedReason, &i.Position, &i.CreatedAt, &i.UpdatedAt, &i.LinkedTaskTitle, &i.LinkedTaskStatus,
		); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, rows.Err()
}

const listMonthlyGoalsByPlan = `-- name: ListMonthlyGoalsByPlan :many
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
ORDER BY mg.created_at ASC
`

type ListMonthlyGoalsByPlanParams struct {
	MonthlyPlanID uuid.UUID `json:"monthly_plan_id"`
	UserID        uuid.UUID `json:"user_id"`
}

func (q *Queries) ListMonthlyGoalsByPlan(ctx context.Context, arg ListMonthlyGoalsByPlanParams) ([]GetMonthlyGoalByIDRow, error) {
	rows, err := q.db.Query(ctx, listMonthlyGoalsByPlan, arg.MonthlyPlanID, arg.UserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []GetMonthlyGoalByIDRow{}
	for rows.Next() {
		var i GetMonthlyGoalByIDRow
		if err := rows.Scan(
			&i.ID, &i.MonthlyPlanID, &i.SectionID, &i.UserID, &i.GlobalGoalID, &i.OriginMonthlyGoalID,
			&i.Title, &i.Notes, &i.TargetDate, &i.Status, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt, &i.GlobalGoalTitle,
		); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, rows.Err()
}

const listMonthlyPlanSections = `-- name: ListMonthlyPlanSections :many
SELECT mps.id, mps.monthly_plan_id, mps.title, mps.position
FROM monthly_plan_sections mps
JOIN monthly_plans mp ON mp.id = mps.monthly_plan_id
WHERE mps.monthly_plan_id = $1 AND mp.user_id = $2 AND mp.deleted_at IS NULL
ORDER BY mps.position ASC, mps.title ASC
`

type ListMonthlyPlanSectionsParams struct {
	MonthlyPlanID uuid.UUID `json:"monthly_plan_id"`
	UserID        uuid.UUID `json:"user_id"`
}

func (q *Queries) ListMonthlyPlanSections(ctx context.Context, arg ListMonthlyPlanSectionsParams) ([]MonthlyPlanSection, error) {
	rows, err := q.db.Query(ctx, listMonthlyPlanSections, arg.MonthlyPlanID, arg.UserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []MonthlyPlanSection{}
	for rows.Next() {
		var i MonthlyPlanSection
		if err := rows.Scan(&i.ID, &i.MonthlyPlanID, &i.Title, &i.Position); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, rows.Err()
}

const softDeleteGoal = `-- name: SoftDeleteGoal :execrows
UPDATE goals SET deleted_at = NOW(), updated_at = NOW() WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
`

type SoftDeleteGoalParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) SoftDeleteGoal(ctx context.Context, arg SoftDeleteGoalParams) (int64, error) {
	tag, err := q.db.Exec(ctx, softDeleteGoal, arg.ID, arg.UserID)
	return tag.RowsAffected(), err
}

const softDeleteMonthlyGoal = `-- name: SoftDeleteMonthlyGoal :execrows
UPDATE monthly_goals SET deleted_at = NOW(), updated_at = NOW() WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
`

type SoftDeleteMonthlyGoalParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) SoftDeleteMonthlyGoal(ctx context.Context, arg SoftDeleteMonthlyGoalParams) (int64, error) {
	tag, err := q.db.Exec(ctx, softDeleteMonthlyGoal, arg.ID, arg.UserID)
	return tag.RowsAffected(), err
}

const updateGoal = `-- name: UpdateGoal :one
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
RETURNING id, user_id, parent_goal_id, category_id, title, description, goal_type, start_date, target_date, status, progress_mode, current_value::DOUBLE PRECISION AS current_value, target_value::DOUBLE PRECISION AS target_value, manual_progress, archived_at, created_at, updated_at, deleted_at
`

type UpdateGoalParams struct {
	ID             uuid.UUID     `json:"id"`
	UserID         uuid.UUID     `json:"user_id"`
	ParentGoalID   uuid.NullUUID `json:"parent_goal_id"`
	CategoryID     uuid.NullUUID `json:"category_id"`
	Title          string        `json:"title"`
	Description    *string       `json:"description"`
	GoalType       string        `json:"goal_type"`
	StartDate      pgtype.Date   `json:"start_date"`
	TargetDate     pgtype.Date   `json:"target_date"`
	Status         string        `json:"status"`
	ProgressMode   string        `json:"progress_mode"`
	CurrentValue   float64       `json:"current_value"`
	TargetValue    *float64      `json:"target_value"`
	ManualProgress int16         `json:"manual_progress"`
}

func (q *Queries) UpdateGoal(ctx context.Context, arg UpdateGoalParams) (Goal, error) {
	row := q.db.QueryRow(ctx, updateGoal,
		arg.ID, arg.UserID, arg.ParentGoalID, arg.CategoryID, arg.Title, arg.Description, arg.GoalType,
		arg.StartDate, arg.TargetDate, arg.Status, arg.ProgressMode, arg.CurrentValue, arg.TargetValue, arg.ManualProgress,
	)
	var i Goal
	err := row.Scan(
		&i.ID, &i.UserID, &i.ParentGoalID, &i.CategoryID, &i.Title, &i.Description, &i.GoalType,
		&i.StartDate, &i.TargetDate, &i.Status, &i.ProgressMode, &i.CurrentValue, &i.TargetValue,
		&i.ManualProgress, &i.ArchivedAt, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt,
	)
	return i, err
}

const updateGoalMilestone = `-- name: UpdateGoalMilestone :one
UPDATE goal_milestones
SET title = $3,
    target_date = $4,
    status = $5,
    position = $6,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2
RETURNING id, goal_id, user_id, title, target_date, status, position, created_at, updated_at
`

type UpdateGoalMilestoneParams struct {
	ID         uuid.UUID   `json:"id"`
	UserID     uuid.UUID   `json:"user_id"`
	Title      string      `json:"title"`
	TargetDate pgtype.Date `json:"target_date"`
	Status     string      `json:"status"`
	Position   int32       `json:"position"`
}

func (q *Queries) UpdateGoalMilestone(ctx context.Context, arg UpdateGoalMilestoneParams) (GoalMilestone, error) {
	row := q.db.QueryRow(ctx, updateGoalMilestone, arg.ID, arg.UserID, arg.Title, arg.TargetDate, arg.Status, arg.Position)
	var i GoalMilestone
	err := row.Scan(&i.ID, &i.GoalID, &i.UserID, &i.Title, &i.TargetDate, &i.Status, &i.Position, &i.CreatedAt, &i.UpdatedAt)
	return i, err
}

const updateMonthlyChecklistItem = `-- name: UpdateMonthlyChecklistItem :one
UPDATE monthly_checklist_items
SET title = $3,
    status = $4,
    position = $5,
    linked_task_id = $6,
    unlinked_reason = $7,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2
RETURNING id, monthly_goal_id, user_id, linked_task_id, title, status, unlinked_reason, position, created_at, updated_at
`

type UpdateMonthlyChecklistItemParams struct {
	ID             uuid.UUID     `json:"id"`
	UserID         uuid.UUID     `json:"user_id"`
	Title          string        `json:"title"`
	Status         string        `json:"status"`
	Position       int32         `json:"position"`
	LinkedTaskID   uuid.NullUUID `json:"linked_task_id"`
	UnlinkedReason *string       `json:"unlinked_reason"`
}

func (q *Queries) UpdateMonthlyChecklistItem(ctx context.Context, arg UpdateMonthlyChecklistItemParams) (MonthlyChecklistItem, error) {
	row := q.db.QueryRow(ctx, updateMonthlyChecklistItem,
		arg.ID, arg.UserID, arg.Title, arg.Status, arg.Position, arg.LinkedTaskID, arg.UnlinkedReason,
	)
	var i MonthlyChecklistItem
	err := row.Scan(
		&i.ID, &i.MonthlyGoalID, &i.UserID, &i.LinkedTaskID, &i.Title,
		&i.Status, &i.UnlinkedReason, &i.Position, &i.CreatedAt, &i.UpdatedAt,
	)
	return i, err
}

const updateMonthlyGoal = `-- name: UpdateMonthlyGoal :one
UPDATE monthly_goals
SET section_id = $3,
    global_goal_id = $4,
    title = $5,
    notes = $6,
    target_date = $7,
    status = $8,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
RETURNING id, monthly_plan_id, section_id, user_id, global_goal_id, origin_monthly_goal_id, title, notes, target_date, status, created_at, updated_at, deleted_at
`

type UpdateMonthlyGoalParams struct {
	ID           uuid.UUID     `json:"id"`
	UserID       uuid.UUID     `json:"user_id"`
	SectionID    uuid.NullUUID `json:"section_id"`
	GlobalGoalID uuid.NullUUID `json:"global_goal_id"`
	Title        string        `json:"title"`
	Notes        *string       `json:"notes"`
	TargetDate   pgtype.Date   `json:"target_date"`
	Status       string        `json:"status"`
}

func (q *Queries) UpdateMonthlyGoal(ctx context.Context, arg UpdateMonthlyGoalParams) (MonthlyGoal, error) {
	row := q.db.QueryRow(ctx, updateMonthlyGoal,
		arg.ID, arg.UserID, arg.SectionID, arg.GlobalGoalID, arg.Title, arg.Notes, arg.TargetDate, arg.Status,
	)
	var i MonthlyGoal
	err := row.Scan(
		&i.ID, &i.MonthlyPlanID, &i.SectionID, &i.UserID, &i.GlobalGoalID, &i.OriginMonthlyGoalID,
		&i.Title, &i.Notes, &i.TargetDate, &i.Status, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt,
	)
	return i, err
}

const updateMonthlyPlanFocus = `-- name: UpdateMonthlyPlanFocus :one
UPDATE monthly_plans
SET main_focus = $4,
    updated_at = NOW()
WHERE user_id = $1 AND year = $2 AND month = $3 AND deleted_at IS NULL
RETURNING id, user_id, year, month, main_focus, created_at, updated_at, deleted_at
`

type UpdateMonthlyPlanFocusParams struct {
	UserID    uuid.UUID `json:"user_id"`
	Year      int16     `json:"year"`
	Month     int16     `json:"month"`
	MainFocus *string   `json:"main_focus"`
}

func (q *Queries) UpdateMonthlyPlanFocus(ctx context.Context, arg UpdateMonthlyPlanFocusParams) (MonthlyPlan, error) {
	row := q.db.QueryRow(ctx, updateMonthlyPlanFocus, arg.UserID, arg.Year, arg.Month, arg.MainFocus)
	var i MonthlyPlan
	err := row.Scan(&i.ID, &i.UserID, &i.Year, &i.Month, &i.MainFocus, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt)
	return i, err
}

const updateMonthlyPlanSection = `-- name: UpdateMonthlyPlanSection :one
UPDATE monthly_plan_sections mps
SET title = $3,
    position = $4
FROM monthly_plans mp
WHERE mps.id = $1 AND mps.monthly_plan_id = mp.id AND mp.user_id = $2 AND mp.deleted_at IS NULL
RETURNING mps.id, mps.monthly_plan_id, mps.title, mps.position
`

type UpdateMonthlyPlanSectionParams struct {
	ID       uuid.UUID `json:"id"`
	UserID   uuid.UUID `json:"user_id"`
	Title    string    `json:"title"`
	Position int32     `json:"position"`
}

func (q *Queries) UpdateMonthlyPlanSection(ctx context.Context, arg UpdateMonthlyPlanSectionParams) (MonthlyPlanSection, error) {
	row := q.db.QueryRow(ctx, updateMonthlyPlanSection, arg.ID, arg.UserID, arg.Title, arg.Position)
	var i MonthlyPlanSection
	err := row.Scan(&i.ID, &i.MonthlyPlanID, &i.Title, &i.Position)
	return i, err
}

const upsertMonthlyPlan = `-- name: UpsertMonthlyPlan :one
INSERT INTO monthly_plans (id, user_id, year, month, main_focus)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (user_id, year, month) WHERE deleted_at IS NULL
DO UPDATE SET main_focus = COALESCE(EXCLUDED.main_focus, monthly_plans.main_focus), updated_at = NOW()
RETURNING id, user_id, year, month, main_focus, created_at, updated_at, deleted_at
`

type UpsertMonthlyPlanParams struct {
	ID        uuid.UUID `json:"id"`
	UserID    uuid.UUID `json:"user_id"`
	Year      int16     `json:"year"`
	Month     int16     `json:"month"`
	MainFocus *string   `json:"main_focus"`
}

func (q *Queries) UpsertMonthlyPlan(ctx context.Context, arg UpsertMonthlyPlanParams) (MonthlyPlan, error) {
	row := q.db.QueryRow(ctx, upsertMonthlyPlan, arg.ID, arg.UserID, arg.Year, arg.Month, arg.MainFocus)
	var i MonthlyPlan
	err := row.Scan(&i.ID, &i.UserID, &i.Year, &i.Month, &i.MainFocus, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt)
	return i, err
}

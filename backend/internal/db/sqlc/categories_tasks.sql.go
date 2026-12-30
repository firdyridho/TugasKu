package sqlc

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

const archiveCategory = `-- name: ArchiveCategory :one
UPDATE categories
SET archived_at = CASE WHEN $3::BOOLEAN THEN COALESCE(archived_at, NOW()) ELSE NULL END,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
RETURNING id, user_id, name, slug, color_hex, is_default, archived_at, created_at, updated_at, deleted_at
`

type ArchiveCategoryParams struct {
	ID       uuid.UUID `json:"id"`
	UserID   uuid.UUID `json:"user_id"`
	Archived bool      `json:"archived"`
}

func (q *Queries) ArchiveCategory(ctx context.Context, arg ArchiveCategoryParams) (Category, error) {
	row := q.db.QueryRow(ctx, archiveCategory, arg.ID, arg.UserID, arg.Archived)
	var i Category
	err := row.Scan(
		&i.ID,
		&i.UserID,
		&i.Name,
		&i.Slug,
		&i.ColorHex,
		&i.IsDefault,
		&i.ArchivedAt,
		&i.CreatedAt,
		&i.UpdatedAt,
		&i.DeletedAt,
	)
	return i, err
}

const archiveTask = `-- name: ArchiveTask :one
UPDATE tasks
SET archived_at = CASE WHEN $3::BOOLEAN THEN COALESCE(archived_at, NOW()) ELSE NULL END,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
RETURNING id, user_id, category_id, course_id, org_id, goal_id, milestone_id, habit_id, title, description, notes, submission_location, priority, status, due_date, due_at, start_time, end_time, completed_at, archived_at, created_at, updated_at, deleted_at
`

type ArchiveTaskParams struct {
	ID       uuid.UUID `json:"id"`
	UserID   uuid.UUID `json:"user_id"`
	Archived bool      `json:"archived"`
}

func (q *Queries) ArchiveTask(ctx context.Context, arg ArchiveTaskParams) (Task, error) {
	row := q.db.QueryRow(ctx, archiveTask, arg.ID, arg.UserID, arg.Archived)
	var i Task
	err := row.Scan(
		&i.ID,
		&i.UserID,
		&i.CategoryID,
		&i.CourseID,
		&i.OrgID,
		&i.GoalID,
		&i.MilestoneID,
		&i.HabitID,
		&i.Title,
		&i.Description,
		&i.Notes,
		&i.SubmissionLocation,
		&i.Priority,
		&i.Status,
		&i.DueDate,
		&i.DueAt,
		&i.StartTime,
		&i.EndTime,
		&i.CompletedAt,
		&i.ArchivedAt,
		&i.CreatedAt,
		&i.UpdatedAt,
		&i.DeletedAt,
	)
	return i, err
}

const cancelFuturePlannedWorkSessionsByTask = `-- name: CancelFuturePlannedWorkSessionsByTask :execrows
UPDATE task_work_sessions
SET status = 'cancelled',
    updated_at = NOW()
WHERE task_id = $1
  AND user_id = $2
  AND status = 'planned'
  AND start_at > NOW()
`

type CancelFuturePlannedWorkSessionsByTaskParams struct {
	TaskID uuid.UUID `json:"task_id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) CancelFuturePlannedWorkSessionsByTask(ctx context.Context, arg CancelFuturePlannedWorkSessionsByTaskParams) (int64, error) {
	tag, err := q.db.Exec(ctx, cancelFuturePlannedWorkSessionsByTask, arg.TaskID, arg.UserID)
	return tag.RowsAffected(), err
}

const clearTasksCategoryByUser = `-- name: ClearTasksCategoryByUser :exec
UPDATE tasks
SET category_id = NULL,
    updated_at = NOW()
WHERE user_id = $1 AND category_id = $2 AND deleted_at IS NULL
`

type ClearTasksCategoryByUserParams struct {
	UserID     uuid.UUID     `json:"user_id"`
	CategoryID uuid.NullUUID `json:"category_id"`
}

func (q *Queries) ClearTasksCategoryByUser(ctx context.Context, arg ClearTasksCategoryByUserParams) error {
	_, err := q.db.Exec(ctx, clearTasksCategoryByUser, arg.UserID, arg.CategoryID)
	return err
}

const completeTask = `-- name: CompleteTask :one
UPDATE tasks
SET status = 'completed',
    completed_at = COALESCE(completed_at, NOW()),
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
RETURNING id, user_id, category_id, course_id, org_id, goal_id, milestone_id, habit_id, title, description, notes, submission_location, priority, status, due_date, due_at, start_time, end_time, completed_at, archived_at, created_at, updated_at, deleted_at
`

type CompleteTaskParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) CompleteTask(ctx context.Context, arg CompleteTaskParams) (Task, error) {
	row := q.db.QueryRow(ctx, completeTask, arg.ID, arg.UserID)
	var i Task
	err := row.Scan(
		&i.ID,
		&i.UserID,
		&i.CategoryID,
		&i.CourseID,
		&i.OrgID,
		&i.GoalID,
		&i.MilestoneID,
		&i.HabitID,
		&i.Title,
		&i.Description,
		&i.Notes,
		&i.SubmissionLocation,
		&i.Priority,
		&i.Status,
		&i.DueDate,
		&i.DueAt,
		&i.StartTime,
		&i.EndTime,
		&i.CompletedAt,
		&i.ArchivedAt,
		&i.CreatedAt,
		&i.UpdatedAt,
		&i.DeletedAt,
	)
	return i, err
}

const countAllCategoriesByUser = `-- name: CountAllCategoriesByUser :one
SELECT COUNT(*)::BIGINT
FROM categories
WHERE user_id = $1
`

func (q *Queries) CountAllCategoriesByUser(ctx context.Context, userID uuid.UUID) (int64, error) {
	row := q.db.QueryRow(ctx, countAllCategoriesByUser, userID)
	var count int64
	err := row.Scan(&count)
	return count, err
}

const countInboxTasksByUser = `-- name: CountInboxTasksByUser :one
SELECT COUNT(*)::BIGINT
FROM tasks
WHERE user_id = $1
  AND deleted_at IS NULL
  AND archived_at IS NULL
  AND status = 'inbox'
`

func (q *Queries) CountInboxTasksByUser(ctx context.Context, userID uuid.UUID) (int64, error) {
	row := q.db.QueryRow(ctx, countInboxTasksByUser, userID)
	var count int64
	err := row.Scan(&count)
	return count, err
}

const countTasksByUser = `-- name: CountTasksByUser :one
SELECT COUNT(*)::BIGINT
FROM tasks t
WHERE t.user_id = $1
  AND t.deleted_at IS NULL
  AND (
      $2::TEXT = 'all'
      OR ($2::TEXT = 'archived' AND t.archived_at IS NOT NULL)
      OR (COALESCE($2::TEXT, 'active') = 'active' AND t.archived_at IS NULL)
  )
  AND ($3::TEXT IS NULL OR t.status = $3)
  AND (
      $4::TEXT IS NULL
      OR ($4::TEXT = 'uncategorized' AND t.category_id IS NULL)
      OR ($4::TEXT <> 'uncategorized' AND t.category_id::TEXT = $4)
  )
  AND ($5::UUID IS NULL OR t.course_id = $5::UUID)
  AND ($6::UUID IS NULL OR t.org_id = $6::UUID)
  AND ($7::UUID IS NULL OR t.goal_id = $7::UUID)
  AND (
      $8::TEXT IS NULL
      OR t.title ILIKE '%' || $8::TEXT || '%'
      OR COALESCE(t.description, '') ILIKE '%' || $8::TEXT || '%'
  )
  AND (
      $9::DATE IS NULL
      OR t.due_date = $9::DATE
      OR (t.due_at IS NOT NULL AND (t.due_at AT TIME ZONE COALESCE($10::TEXT, 'Asia/Jakarta'))::DATE = $9::DATE)
  )
`

type CountTasksByUserParams struct {
	UserID         uuid.UUID     `json:"user_id"`
	ArchivedMode   *string       `json:"archived_mode"`
	StatusFilter   *string       `json:"status_filter"`
	CategoryFilter *string       `json:"category_filter"`
	CourseFilter   uuid.NullUUID `json:"course_filter"`
	OrgFilter      uuid.NullUUID `json:"org_filter"`
	GoalFilter     uuid.NullUUID `json:"goal_filter"`
	SearchQuery    *string       `json:"search_query"`
	DueOn          pgtype.Date   `json:"due_on"`
	Tz             *string       `json:"tz"`
}

func (q *Queries) CountTasksByUser(ctx context.Context, arg CountTasksByUserParams) (int64, error) {
	row := q.db.QueryRow(ctx, countTasksByUser,
		arg.UserID,
		arg.ArchivedMode,
		arg.StatusFilter,
		arg.CategoryFilter,
		arg.CourseFilter,
		arg.OrgFilter,
		arg.GoalFilter,
		arg.SearchQuery,
		arg.DueOn,
		arg.Tz,
	)
	var count int64
	err := row.Scan(&count)
	return count, err
}

const createCategory = `-- name: CreateCategory :one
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
RETURNING id, user_id, name, slug, color_hex, is_default, archived_at, created_at, updated_at, deleted_at
`

type CreateCategoryParams struct {
	ID        uuid.UUID `json:"id"`
	UserID    uuid.UUID `json:"user_id"`
	Name      string    `json:"name"`
	Slug      *string   `json:"slug"`
	ColorHex  string    `json:"color_hex"`
	IsDefault bool      `json:"is_default"`
}

func (q *Queries) CreateCategory(ctx context.Context, arg CreateCategoryParams) (Category, error) {
	row := q.db.QueryRow(ctx, createCategory, arg.ID, arg.UserID, arg.Name, arg.Slug, arg.ColorHex, arg.IsDefault)
	var i Category
	err := row.Scan(
		&i.ID,
		&i.UserID,
		&i.Name,
		&i.Slug,
		&i.ColorHex,
		&i.IsDefault,
		&i.ArchivedAt,
		&i.CreatedAt,
		&i.UpdatedAt,
		&i.DeletedAt,
	)
	return i, err
}

const createChecklistItem = `-- name: CreateChecklistItem :one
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
RETURNING id, task_id, title, is_completed, position, created_at, updated_at
`

type CreateChecklistItemParams struct {
	ID          uuid.UUID `json:"id"`
	TaskID      uuid.UUID `json:"task_id"`
	Title       string    `json:"title"`
	IsCompleted bool      `json:"is_completed"`
	Position    int32     `json:"position"`
	UserID      uuid.UUID `json:"user_id"`
}

func (q *Queries) CreateChecklistItem(ctx context.Context, arg CreateChecklistItemParams) (TaskChecklistItem, error) {
	row := q.db.QueryRow(ctx, createChecklistItem, arg.ID, arg.TaskID, arg.Title, arg.IsCompleted, arg.Position, arg.UserID)
	var i TaskChecklistItem
	err := row.Scan(
		&i.ID,
		&i.TaskID,
		&i.Title,
		&i.IsCompleted,
		&i.Position,
		&i.CreatedAt,
		&i.UpdatedAt,
	)
	return i, err
}

const createTask = `-- name: CreateTask :one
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
RETURNING id, user_id, category_id, course_id, org_id, goal_id, milestone_id, habit_id, title, description, notes, submission_location, priority, status, due_date, due_at, start_time, end_time, completed_at, archived_at, created_at, updated_at, deleted_at
`

type CreateTaskParams struct {
	ID                 uuid.UUID     `json:"id"`
	UserID             uuid.UUID     `json:"user_id"`
	CategoryID         uuid.NullUUID `json:"category_id"`
	CourseID           uuid.NullUUID `json:"course_id"`
	OrgID              uuid.NullUUID `json:"org_id"`
	GoalID             uuid.NullUUID `json:"goal_id"`
	MilestoneID        uuid.NullUUID `json:"milestone_id"`
	HabitID            uuid.NullUUID `json:"habit_id"`
	Title              string        `json:"title"`
	Description        *string       `json:"description"`
	Notes              *string       `json:"notes"`
	SubmissionLocation *string       `json:"submission_location"`
	Priority           string        `json:"priority"`
	Status             string        `json:"status"`
	DueDate            pgtype.Date   `json:"due_date"`
	DueAt              *time.Time    `json:"due_at"`
	StartTime          pgtype.Time   `json:"start_time"`
	EndTime            pgtype.Time   `json:"end_time"`
	CompletedAt        *time.Time    `json:"completed_at"`
}

func (q *Queries) CreateTask(ctx context.Context, arg CreateTaskParams) (Task, error) {
	row := q.db.QueryRow(ctx, createTask,
		arg.ID,
		arg.UserID,
		arg.CategoryID,
		arg.CourseID,
		arg.OrgID,
		arg.GoalID,
		arg.MilestoneID,
		arg.HabitID,
		arg.Title,
		arg.Description,
		arg.Notes,
		arg.SubmissionLocation,
		arg.Priority,
		arg.Status,
		arg.DueDate,
		arg.DueAt,
		arg.StartTime,
		arg.EndTime,
		arg.CompletedAt,
	)
	var i Task
	err := row.Scan(
		&i.ID,
		&i.UserID,
		&i.CategoryID,
		&i.CourseID,
		&i.OrgID,
		&i.GoalID,
		&i.MilestoneID,
		&i.HabitID,
		&i.Title,
		&i.Description,
		&i.Notes,
		&i.SubmissionLocation,
		&i.Priority,
		&i.Status,
		&i.DueDate,
		&i.DueAt,
		&i.StartTime,
		&i.EndTime,
		&i.CompletedAt,
		&i.ArchivedAt,
		&i.CreatedAt,
		&i.UpdatedAt,
		&i.DeletedAt,
	)
	return i, err
}

const createWorkSession = `-- name: CreateWorkSession :one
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
RETURNING id, task_id, user_id, start_at, end_at, status, notes, created_at, updated_at
`

type CreateWorkSessionParams struct {
	ID      uuid.UUID `json:"id"`
	TaskID  uuid.UUID `json:"task_id"`
	UserID  uuid.UUID `json:"user_id"`
	StartAt time.Time `json:"start_at"`
	EndAt   time.Time `json:"end_at"`
	Status  string    `json:"status"`
	Notes   *string   `json:"notes"`
}

func (q *Queries) CreateWorkSession(ctx context.Context, arg CreateWorkSessionParams) (TaskWorkSession, error) {
	row := q.db.QueryRow(ctx, createWorkSession, arg.ID, arg.TaskID, arg.UserID, arg.StartAt, arg.EndAt, arg.Status, arg.Notes)
	var i TaskWorkSession
	err := row.Scan(
		&i.ID,
		&i.TaskID,
		&i.UserID,
		&i.StartAt,
		&i.EndAt,
		&i.Status,
		&i.Notes,
		&i.CreatedAt,
		&i.UpdatedAt,
	)
	return i, err
}

const deleteChecklistItem = `-- name: DeleteChecklistItem :execrows
DELETE FROM task_checklist_items ci
USING tasks t
WHERE ci.id = $1 AND ci.task_id = t.id AND t.user_id = $2 AND t.deleted_at IS NULL
`

type DeleteChecklistItemParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) DeleteChecklistItem(ctx context.Context, arg DeleteChecklistItemParams) (int64, error) {
	tag, err := q.db.Exec(ctx, deleteChecklistItem, arg.ID, arg.UserID)
	return tag.RowsAffected(), err
}

const deleteWorkSession = `-- name: DeleteWorkSession :execrows
DELETE FROM task_work_sessions
WHERE id = $1 AND user_id = $2
`

type DeleteWorkSessionParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) DeleteWorkSession(ctx context.Context, arg DeleteWorkSessionParams) (int64, error) {
	tag, err := q.db.Exec(ctx, deleteWorkSession, arg.ID, arg.UserID)
	return tag.RowsAffected(), err
}

const findOverlappingWorkSessions = `-- name: FindOverlappingWorkSessions :many
SELECT ws.id, ws.task_id, t.title AS task_title, ws.start_at, ws.end_at
FROM task_work_sessions ws
JOIN tasks t ON t.id = ws.task_id
WHERE ws.user_id = $1
  AND t.deleted_at IS NULL
  AND ws.status != 'cancelled'
  AND ws.id != $2
  AND ws.start_at < $4
  AND ws.end_at > $3
ORDER BY ws.start_at ASC
`

type FindOverlappingWorkSessionsParams struct {
	UserID    uuid.UUID `json:"user_id"`
	ExcludeID uuid.UUID `json:"exclude_id"`
	StartAt   time.Time `json:"start_at"`
	EndAt     time.Time `json:"end_at"`
}

type FindOverlappingWorkSessionsRow struct {
	ID        uuid.UUID `json:"id"`
	TaskID    uuid.UUID `json:"task_id"`
	TaskTitle string    `json:"task_title"`
	StartAt   time.Time `json:"start_at"`
	EndAt     time.Time `json:"end_at"`
}

func (q *Queries) FindOverlappingWorkSessions(ctx context.Context, arg FindOverlappingWorkSessionsParams) ([]FindOverlappingWorkSessionsRow, error) {
	rows, err := q.db.Query(ctx, findOverlappingWorkSessions, arg.UserID, arg.ExcludeID, arg.StartAt, arg.EndAt)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []FindOverlappingWorkSessionsRow{}
	for rows.Next() {
		var i FindOverlappingWorkSessionsRow
		if err := rows.Scan(&i.ID, &i.TaskID, &i.TaskTitle, &i.StartAt, &i.EndAt); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

const getCategoryByID = `-- name: GetCategoryByID :one
SELECT id, user_id, name, slug, color_hex, is_default, archived_at, created_at, updated_at, deleted_at
FROM categories
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
LIMIT 1
`

type GetCategoryByIDParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) GetCategoryByID(ctx context.Context, arg GetCategoryByIDParams) (Category, error) {
	row := q.db.QueryRow(ctx, getCategoryByID, arg.ID, arg.UserID)
	var i Category
	err := row.Scan(
		&i.ID,
		&i.UserID,
		&i.Name,
		&i.Slug,
		&i.ColorHex,
		&i.IsDefault,
		&i.ArchivedAt,
		&i.CreatedAt,
		&i.UpdatedAt,
		&i.DeletedAt,
	)
	return i, err
}

const getCategoryBySlugOrNameForUser = `-- name: GetCategoryBySlugOrNameForUser :one
SELECT id, user_id, name, slug, color_hex, is_default, archived_at, created_at, updated_at, deleted_at
FROM categories
WHERE user_id = $1
  AND deleted_at IS NULL
  AND archived_at IS NULL
  AND (LOWER(COALESCE(slug, '')) = LOWER($2) OR LOWER(name) = LOWER($2))
LIMIT 1
`

type GetCategoryBySlugOrNameForUserParams struct {
	UserID uuid.UUID `json:"user_id"`
	Slug   string    `json:"slug"`
}

func (q *Queries) GetCategoryBySlugOrNameForUser(ctx context.Context, arg GetCategoryBySlugOrNameForUserParams) (Category, error) {
	row := q.db.QueryRow(ctx, getCategoryBySlugOrNameForUser, arg.UserID, arg.Slug)
	var i Category
	err := row.Scan(
		&i.ID,
		&i.UserID,
		&i.Name,
		&i.Slug,
		&i.ColorHex,
		&i.IsDefault,
		&i.ArchivedAt,
		&i.CreatedAt,
		&i.UpdatedAt,
		&i.DeletedAt,
	)
	return i, err
}

const getChecklistItemByID = `-- name: GetChecklistItemByID :one
SELECT ci.id, ci.task_id, ci.title, ci.is_completed, ci.position, ci.created_at, ci.updated_at
FROM task_checklist_items ci
JOIN tasks t ON t.id = ci.task_id
WHERE ci.id = $1 AND t.user_id = $2 AND t.deleted_at IS NULL
LIMIT 1
`

type GetChecklistItemByIDParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) GetChecklistItemByID(ctx context.Context, arg GetChecklistItemByIDParams) (TaskChecklistItem, error) {
	row := q.db.QueryRow(ctx, getChecklistItemByID, arg.ID, arg.UserID)
	var i TaskChecklistItem
	err := row.Scan(
		&i.ID,
		&i.TaskID,
		&i.Title,
		&i.IsCompleted,
		&i.Position,
		&i.CreatedAt,
		&i.UpdatedAt,
	)
	return i, err
}

const getTaskByID = `-- name: GetTaskByID :one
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
LIMIT 1
`

type GetTaskByIDParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

type GetTaskByIDRow struct {
	ID                 uuid.UUID     `json:"id"`
	UserID             uuid.UUID     `json:"user_id"`
	CategoryID         uuid.NullUUID `json:"category_id"`
	CourseID           uuid.NullUUID `json:"course_id"`
	OrgID              uuid.NullUUID `json:"org_id"`
	GoalID             uuid.NullUUID `json:"goal_id"`
	MilestoneID        uuid.NullUUID `json:"milestone_id"`
	HabitID            uuid.NullUUID `json:"habit_id"`
	Title              string        `json:"title"`
	Description        *string       `json:"description"`
	Notes              *string       `json:"notes"`
	SubmissionLocation *string       `json:"submission_location"`
	Priority           string        `json:"priority"`
	Status             string        `json:"status"`
	DueDate            pgtype.Date   `json:"due_date"`
	DueAt              *time.Time    `json:"due_at"`
	StartTime          pgtype.Time   `json:"start_time"`
	EndTime            pgtype.Time   `json:"end_time"`
	CompletedAt        *time.Time    `json:"completed_at"`
	ArchivedAt         *time.Time    `json:"archived_at"`
	CreatedAt          time.Time     `json:"created_at"`
	UpdatedAt          time.Time     `json:"updated_at"`
	DeletedAt          *time.Time    `json:"deleted_at"`
	CategoryName       *string       `json:"category_name"`
	CategoryColorHex   *string       `json:"category_color_hex"`
	CourseTitle        *string       `json:"course_title"`
	CourseLecturer     *string       `json:"course_lecturer"`
	CourseClassCode    *string       `json:"course_class_code"`
	OrgName            *string       `json:"org_name"`
	GoalTitle          *string       `json:"goal_title"`
	MilestoneTitle     *string       `json:"milestone_title"`
	HabitTitle         *string       `json:"habit_title"`
}

func (q *Queries) GetTaskByID(ctx context.Context, arg GetTaskByIDParams) (GetTaskByIDRow, error) {
	row := q.db.QueryRow(ctx, getTaskByID, arg.ID, arg.UserID)
	var i GetTaskByIDRow
	err := row.Scan(
		&i.ID,
		&i.UserID,
		&i.CategoryID,
		&i.CourseID,
		&i.OrgID,
		&i.GoalID,
		&i.MilestoneID,
		&i.HabitID,
		&i.Title,
		&i.Description,
		&i.Notes,
		&i.SubmissionLocation,
		&i.Priority,
		&i.Status,
		&i.DueDate,
		&i.DueAt,
		&i.StartTime,
		&i.EndTime,
		&i.CompletedAt,
		&i.ArchivedAt,
		&i.CreatedAt,
		&i.UpdatedAt,
		&i.DeletedAt,
		&i.CategoryName,
		&i.CategoryColorHex,
		&i.CourseTitle,
		&i.CourseLecturer,
		&i.CourseClassCode,
		&i.OrgName,
		&i.GoalTitle,
		&i.MilestoneTitle,
		&i.HabitTitle,
	)
	return i, err
}

const getWorkSessionByID = `-- name: GetWorkSessionByID :one
SELECT id, task_id, user_id, start_at, end_at, status, notes, created_at, updated_at
FROM task_work_sessions
WHERE id = $1 AND user_id = $2
LIMIT 1
`

type GetWorkSessionByIDParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) GetWorkSessionByID(ctx context.Context, arg GetWorkSessionByIDParams) (TaskWorkSession, error) {
	row := q.db.QueryRow(ctx, getWorkSessionByID, arg.ID, arg.UserID)
	var i TaskWorkSession
	err := row.Scan(
		&i.ID,
		&i.TaskID,
		&i.UserID,
		&i.StartAt,
		&i.EndAt,
		&i.Status,
		&i.Notes,
		&i.CreatedAt,
		&i.UpdatedAt,
	)
	return i, err
}

const listCategoriesByUser = `-- name: ListCategoriesByUser :many
SELECT id, user_id, name, slug, color_hex, is_default, archived_at, created_at, updated_at, deleted_at
FROM categories
WHERE user_id = $1
  AND deleted_at IS NULL
  AND ($2::BOOLEAN IS TRUE OR archived_at IS NULL)
ORDER BY is_default DESC, created_at ASC
`

type ListCategoriesByUserParams struct {
	UserID          uuid.UUID `json:"user_id"`
	IncludeArchived *bool     `json:"include_archived"`
}

func (q *Queries) ListCategoriesByUser(ctx context.Context, arg ListCategoriesByUserParams) ([]Category, error) {
	rows, err := q.db.Query(ctx, listCategoriesByUser, arg.UserID, arg.IncludeArchived)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Category{}
	for rows.Next() {
		var i Category
		if err := rows.Scan(
			&i.ID,
			&i.UserID,
			&i.Name,
			&i.Slug,
			&i.ColorHex,
			&i.IsDefault,
			&i.ArchivedAt,
			&i.CreatedAt,
			&i.UpdatedAt,
			&i.DeletedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

const listChecklistItemsByTask = `-- name: ListChecklistItemsByTask :many
SELECT ci.id, ci.task_id, ci.title, ci.is_completed, ci.position, ci.created_at, ci.updated_at
FROM task_checklist_items ci
JOIN tasks t ON t.id = ci.task_id
WHERE ci.task_id = $1 AND t.user_id = $2 AND t.deleted_at IS NULL
ORDER BY ci.position ASC, ci.created_at ASC
`

type ListChecklistItemsByTaskParams struct {
	TaskID uuid.UUID `json:"task_id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) ListChecklistItemsByTask(ctx context.Context, arg ListChecklistItemsByTaskParams) ([]TaskChecklistItem, error) {
	rows, err := q.db.Query(ctx, listChecklistItemsByTask, arg.TaskID, arg.UserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []TaskChecklistItem{}
	for rows.Next() {
		var i TaskChecklistItem
		if err := rows.Scan(
			&i.ID,
			&i.TaskID,
			&i.Title,
			&i.IsCompleted,
			&i.Position,
			&i.CreatedAt,
			&i.UpdatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

const listTasksByUser = `-- name: ListTasksByUser :many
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
      $4::TEXT = 'all'
      OR ($4::TEXT = 'archived' AND t.archived_at IS NOT NULL)
      OR (COALESCE($4::TEXT, 'active') = 'active' AND t.archived_at IS NULL)
  )
  AND ($5::TEXT IS NULL OR t.status = $5)
  AND (
      $6::TEXT IS NULL
      OR ($6::TEXT = 'uncategorized' AND t.category_id IS NULL)
      OR ($6::TEXT <> 'uncategorized' AND t.category_id::TEXT = $6)
  )
  AND ($7::UUID IS NULL OR t.course_id = $7::UUID)
  AND ($8::UUID IS NULL OR t.org_id = $8::UUID)
  AND ($9::UUID IS NULL OR t.goal_id = $9::UUID)
  AND (
      $10::TEXT IS NULL
      OR t.title ILIKE '%' || $10::TEXT || '%'
      OR COALESCE(t.description, '') ILIKE '%' || $10::TEXT || '%'
  )
  AND (
      $11::DATE IS NULL
      OR t.due_date = $11::DATE
      OR (t.due_at IS NOT NULL AND (t.due_at AT TIME ZONE COALESCE($12::TEXT, 'Asia/Jakarta'))::DATE = $11::DATE)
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
  COALESCE(t.due_at, (t.due_date::TIMESTAMP AT TIME ZONE COALESCE($12::TEXT, 'Asia/Jakarta')), '9999-12-31 23:59:59+00'::TIMESTAMPTZ) ASC,
  t.created_at DESC
LIMIT $2 OFFSET $3
`

type ListTasksByUserParams struct {
	UserID         uuid.UUID     `json:"user_id"`
	Limit          int32         `json:"limit"`
	Offset         int32         `json:"offset"`
	ArchivedMode   *string       `json:"archived_mode"`
	StatusFilter   *string       `json:"status_filter"`
	CategoryFilter *string       `json:"category_filter"`
	CourseFilter   uuid.NullUUID `json:"course_filter"`
	OrgFilter      uuid.NullUUID `json:"org_filter"`
	GoalFilter     uuid.NullUUID `json:"goal_filter"`
	SearchQuery    *string       `json:"search_query"`
	DueOn          pgtype.Date   `json:"due_on"`
	Tz             *string       `json:"tz"`
}

type ListTasksByUserRow struct {
	ID                 uuid.UUID     `json:"id"`
	UserID             uuid.UUID     `json:"user_id"`
	CategoryID         uuid.NullUUID `json:"category_id"`
	CourseID           uuid.NullUUID `json:"course_id"`
	OrgID              uuid.NullUUID `json:"org_id"`
	GoalID             uuid.NullUUID `json:"goal_id"`
	MilestoneID        uuid.NullUUID `json:"milestone_id"`
	HabitID            uuid.NullUUID `json:"habit_id"`
	Title              string        `json:"title"`
	Description        *string       `json:"description"`
	Notes              *string       `json:"notes"`
	SubmissionLocation *string       `json:"submission_location"`
	Priority           string        `json:"priority"`
	Status             string        `json:"status"`
	DueDate            pgtype.Date   `json:"due_date"`
	DueAt              *time.Time    `json:"due_at"`
	StartTime          pgtype.Time   `json:"start_time"`
	EndTime            pgtype.Time   `json:"end_time"`
	CompletedAt        *time.Time    `json:"completed_at"`
	ArchivedAt         *time.Time    `json:"archived_at"`
	CreatedAt          time.Time     `json:"created_at"`
	UpdatedAt          time.Time     `json:"updated_at"`
	DeletedAt          *time.Time    `json:"deleted_at"`
	CategoryName       *string       `json:"category_name"`
	CategoryColorHex   *string       `json:"category_color_hex"`
	CourseTitle        *string       `json:"course_title"`
	CourseLecturer     *string       `json:"course_lecturer"`
	CourseClassCode    *string       `json:"course_class_code"`
	OrgName            *string       `json:"org_name"`
	GoalTitle          *string       `json:"goal_title"`
	MilestoneTitle     *string       `json:"milestone_title"`
	HabitTitle         *string       `json:"habit_title"`
	ChecklistTotal     int64         `json:"checklist_total"`
	ChecklistCompleted int64         `json:"checklist_completed"`
	SessionCount       int64         `json:"session_count"`
	UploadCount        int64         `json:"upload_count"`
	QuestionCount      int64         `json:"question_count"`
}

func (q *Queries) ListTasksByUser(ctx context.Context, arg ListTasksByUserParams) ([]ListTasksByUserRow, error) {
	rows, err := q.db.Query(ctx, listTasksByUser,
		arg.UserID,
		arg.Limit,
		arg.Offset,
		arg.ArchivedMode,
		arg.StatusFilter,
		arg.CategoryFilter,
		arg.CourseFilter,
		arg.OrgFilter,
		arg.GoalFilter,
		arg.SearchQuery,
		arg.DueOn,
		arg.Tz,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ListTasksByUserRow{}
	for rows.Next() {
		var i ListTasksByUserRow
		if err := rows.Scan(
			&i.ID,
			&i.UserID,
			&i.CategoryID,
			&i.CourseID,
			&i.OrgID,
			&i.GoalID,
			&i.MilestoneID,
			&i.HabitID,
			&i.Title,
			&i.Description,
			&i.Notes,
			&i.SubmissionLocation,
			&i.Priority,
			&i.Status,
			&i.DueDate,
			&i.DueAt,
			&i.StartTime,
			&i.EndTime,
			&i.CompletedAt,
			&i.ArchivedAt,
			&i.CreatedAt,
			&i.UpdatedAt,
			&i.DeletedAt,
			&i.CategoryName,
			&i.CategoryColorHex,
			&i.CourseTitle,
			&i.CourseLecturer,
			&i.CourseClassCode,
			&i.OrgName,
			&i.GoalTitle,
			&i.MilestoneTitle,
			&i.HabitTitle,
			&i.ChecklistTotal,
			&i.ChecklistCompleted,
			&i.SessionCount,
			&i.UploadCount,
			&i.QuestionCount,
		); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

const listWeekDaySummaryByUser = `-- name: ListWeekDaySummaryByUser :many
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
ORDER BY 1 ASC
`

type ListWeekDaySummaryByUserParams struct {
	UserID    uuid.UUID   `json:"user_id"`
	StartDate pgtype.Date `json:"start_date"`
	EndDate   pgtype.Date `json:"end_date"`
	Timezone  string      `json:"timezone"`
}

type ListWeekDaySummaryByUserRow struct {
	DayDate        pgtype.Date `json:"day_date"`
	TotalCount     int64       `json:"total_count"`
	CompletedCount int64       `json:"completed_count"`
}

func (q *Queries) ListWeekDaySummaryByUser(ctx context.Context, arg ListWeekDaySummaryByUserParams) ([]ListWeekDaySummaryByUserRow, error) {
	rows, err := q.db.Query(ctx, listWeekDaySummaryByUser, arg.UserID, arg.StartDate, arg.EndDate, arg.Timezone)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ListWeekDaySummaryByUserRow{}
	for rows.Next() {
		var i ListWeekDaySummaryByUserRow
		if err := rows.Scan(&i.DayDate, &i.TotalCount, &i.CompletedCount); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

const listWorkSessionsByTask = `-- name: ListWorkSessionsByTask :many
SELECT id, task_id, user_id, start_at, end_at, status, notes, created_at, updated_at
FROM task_work_sessions
WHERE task_id = $1 AND user_id = $2
ORDER BY start_at ASC
`

type ListWorkSessionsByTaskParams struct {
	TaskID uuid.UUID `json:"task_id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) ListWorkSessionsByTask(ctx context.Context, arg ListWorkSessionsByTaskParams) ([]TaskWorkSession, error) {
	rows, err := q.db.Query(ctx, listWorkSessionsByTask, arg.TaskID, arg.UserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []TaskWorkSession{}
	for rows.Next() {
		var i TaskWorkSession
		if err := rows.Scan(
			&i.ID,
			&i.TaskID,
			&i.UserID,
			&i.StartAt,
			&i.EndAt,
			&i.Status,
			&i.Notes,
			&i.CreatedAt,
			&i.UpdatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

const reopenTask = `-- name: ReopenTask :one
UPDATE tasks
SET status = $3,
    completed_at = NULL,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
RETURNING id, user_id, category_id, course_id, org_id, goal_id, milestone_id, habit_id, title, description, notes, submission_location, priority, status, due_date, due_at, start_time, end_time, completed_at, archived_at, created_at, updated_at, deleted_at
`

type ReopenTaskParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
	Status string    `json:"status"`
}

func (q *Queries) ReopenTask(ctx context.Context, arg ReopenTaskParams) (Task, error) {
	row := q.db.QueryRow(ctx, reopenTask, arg.ID, arg.UserID, arg.Status)
	var i Task
	err := row.Scan(
		&i.ID,
		&i.UserID,
		&i.CategoryID,
		&i.CourseID,
		&i.OrgID,
		&i.GoalID,
		&i.MilestoneID,
		&i.HabitID,
		&i.Title,
		&i.Description,
		&i.Notes,
		&i.SubmissionLocation,
		&i.Priority,
		&i.Status,
		&i.DueDate,
		&i.DueAt,
		&i.StartTime,
		&i.EndTime,
		&i.CompletedAt,
		&i.ArchivedAt,
		&i.CreatedAt,
		&i.UpdatedAt,
		&i.DeletedAt,
	)
	return i, err
}

const softDeleteCategory = `-- name: SoftDeleteCategory :execrows
UPDATE categories
SET deleted_at = NOW(),
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
`

type SoftDeleteCategoryParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) SoftDeleteCategory(ctx context.Context, arg SoftDeleteCategoryParams) (int64, error) {
	tag, err := q.db.Exec(ctx, softDeleteCategory, arg.ID, arg.UserID)
	return tag.RowsAffected(), err
}

const softDeleteTask = `-- name: SoftDeleteTask :execrows
UPDATE tasks
SET deleted_at = NOW(),
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
`

type SoftDeleteTaskParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) SoftDeleteTask(ctx context.Context, arg SoftDeleteTaskParams) (int64, error) {
	tag, err := q.db.Exec(ctx, softDeleteTask, arg.ID, arg.UserID)
	return tag.RowsAffected(), err
}

const updateCategory = `-- name: UpdateCategory :one
UPDATE categories
SET name = $3,
    slug = $4,
    color_hex = $5,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
RETURNING id, user_id, name, slug, color_hex, is_default, archived_at, created_at, updated_at, deleted_at
`

type UpdateCategoryParams struct {
	ID       uuid.UUID `json:"id"`
	UserID   uuid.UUID `json:"user_id"`
	Name     string    `json:"name"`
	Slug     *string   `json:"slug"`
	ColorHex string    `json:"color_hex"`
}

func (q *Queries) UpdateCategory(ctx context.Context, arg UpdateCategoryParams) (Category, error) {
	row := q.db.QueryRow(ctx, updateCategory, arg.ID, arg.UserID, arg.Name, arg.Slug, arg.ColorHex)
	var i Category
	err := row.Scan(
		&i.ID,
		&i.UserID,
		&i.Name,
		&i.Slug,
		&i.ColorHex,
		&i.IsDefault,
		&i.ArchivedAt,
		&i.CreatedAt,
		&i.UpdatedAt,
		&i.DeletedAt,
	)
	return i, err
}

const updateChecklistItem = `-- name: UpdateChecklistItem :one
UPDATE task_checklist_items ci
SET title = $3,
    is_completed = $4,
    position = $5,
    updated_at = NOW()
FROM tasks t
WHERE ci.id = $1 AND ci.task_id = t.id AND t.user_id = $2 AND t.deleted_at IS NULL
RETURNING ci.id, ci.task_id, ci.title, ci.is_completed, ci.position, ci.created_at, ci.updated_at
`

type UpdateChecklistItemParams struct {
	ID          uuid.UUID `json:"id"`
	UserID      uuid.UUID `json:"user_id"`
	Title       string    `json:"title"`
	IsCompleted bool      `json:"is_completed"`
	Position    int32     `json:"position"`
}

func (q *Queries) UpdateChecklistItem(ctx context.Context, arg UpdateChecklistItemParams) (TaskChecklistItem, error) {
	row := q.db.QueryRow(ctx, updateChecklistItem, arg.ID, arg.UserID, arg.Title, arg.IsCompleted, arg.Position)
	var i TaskChecklistItem
	err := row.Scan(
		&i.ID,
		&i.TaskID,
		&i.Title,
		&i.IsCompleted,
		&i.Position,
		&i.CreatedAt,
		&i.UpdatedAt,
	)
	return i, err
}

const updateTask = `-- name: UpdateTask :one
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
RETURNING id, user_id, category_id, course_id, org_id, goal_id, milestone_id, habit_id, title, description, notes, submission_location, priority, status, due_date, due_at, start_time, end_time, completed_at, archived_at, created_at, updated_at, deleted_at
`

type UpdateTaskParams struct {
	ID                 uuid.UUID     `json:"id"`
	UserID             uuid.UUID     `json:"user_id"`
	CategoryID         uuid.NullUUID `json:"category_id"`
	GoalID             uuid.NullUUID `json:"goal_id"`
	MilestoneID        uuid.NullUUID `json:"milestone_id"`
	HabitID            uuid.NullUUID `json:"habit_id"`
	Title              string        `json:"title"`
	Description        *string       `json:"description"`
	Notes              *string       `json:"notes"`
	SubmissionLocation *string       `json:"submission_location"`
	Priority           string        `json:"priority"`
	Status             string        `json:"status"`
	DueDate            pgtype.Date   `json:"due_date"`
	DueAt              *time.Time    `json:"due_at"`
	StartTime          pgtype.Time   `json:"start_time"`
	EndTime            pgtype.Time   `json:"end_time"`
	CompletedAt        *time.Time    `json:"completed_at"`
}

func (q *Queries) UpdateTask(ctx context.Context, arg UpdateTaskParams) (Task, error) {
	row := q.db.QueryRow(ctx, updateTask,
		arg.ID,
		arg.UserID,
		arg.CategoryID,
		arg.GoalID,
		arg.MilestoneID,
		arg.HabitID,
		arg.Title,
		arg.Description,
		arg.Notes,
		arg.SubmissionLocation,
		arg.Priority,
		arg.Status,
		arg.DueDate,
		arg.DueAt,
		arg.StartTime,
		arg.EndTime,
		arg.CompletedAt,
	)
	var i Task
	err := row.Scan(
		&i.ID,
		&i.UserID,
		&i.CategoryID,
		&i.CourseID,
		&i.OrgID,
		&i.GoalID,
		&i.MilestoneID,
		&i.HabitID,
		&i.Title,
		&i.Description,
		&i.Notes,
		&i.SubmissionLocation,
		&i.Priority,
		&i.Status,
		&i.DueDate,
		&i.DueAt,
		&i.StartTime,
		&i.EndTime,
		&i.CompletedAt,
		&i.ArchivedAt,
		&i.CreatedAt,
		&i.UpdatedAt,
		&i.DeletedAt,
	)
	return i, err
}

const syncMonthlyChecklistsByTaskStatus = `-- name: SyncMonthlyChecklistsByTaskStatus :exec
UPDATE monthly_checklist_items
SET status = $3,
    updated_at = NOW()
WHERE linked_task_id = $1 AND user_id = $2 AND status NOT IN ('cancelled', 'archived')
`

type SyncMonthlyChecklistsByTaskStatusParams struct {
	LinkedTaskID uuid.NullUUID `json:"linked_task_id"`
	UserID       uuid.UUID     `json:"user_id"`
	Status       string        `json:"status"`
}

func (q *Queries) SyncMonthlyChecklistsByTaskStatus(ctx context.Context, arg SyncMonthlyChecklistsByTaskStatusParams) error {
	_, err := q.db.Exec(ctx, syncMonthlyChecklistsByTaskStatus, arg.LinkedTaskID, arg.UserID, arg.Status)
	return err
}

const autoUnlinkMonthlyChecklistsByTask = `-- name: AutoUnlinkMonthlyChecklistsByTask :exec
UPDATE monthly_checklist_items
SET linked_task_id = NULL,
    unlinked_reason = $3,
    updated_at = NOW()
WHERE linked_task_id = $1 AND user_id = $2
`

type AutoUnlinkMonthlyChecklistsByTaskParams struct {
	LinkedTaskID   uuid.NullUUID `json:"linked_task_id"`
	UserID         uuid.UUID     `json:"user_id"`
	UnlinkedReason *string       `json:"unlinked_reason"`
}

func (q *Queries) AutoUnlinkMonthlyChecklistsByTask(ctx context.Context, arg AutoUnlinkMonthlyChecklistsByTaskParams) error {
	_, err := q.db.Exec(ctx, autoUnlinkMonthlyChecklistsByTask, arg.LinkedTaskID, arg.UserID, arg.UnlinkedReason)
	return err
}

const updateWorkSession = `-- name: UpdateWorkSession :one
UPDATE task_work_sessions
SET start_at = $3,
    end_at = $4,
    status = $5,
    notes = $6,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2
RETURNING id, task_id, user_id, start_at, end_at, status, notes, created_at, updated_at
`

type UpdateWorkSessionParams struct {
	ID      uuid.UUID `json:"id"`
	UserID  uuid.UUID `json:"user_id"`
	StartAt time.Time `json:"start_at"`
	EndAt   time.Time `json:"end_at"`
	Status  string    `json:"status"`
	Notes   *string   `json:"notes"`
}

func (q *Queries) UpdateWorkSession(ctx context.Context, arg UpdateWorkSessionParams) (TaskWorkSession, error) {
	row := q.db.QueryRow(ctx, updateWorkSession, arg.ID, arg.UserID, arg.StartAt, arg.EndAt, arg.Status, arg.Notes)
	var i TaskWorkSession
	err := row.Scan(
		&i.ID,
		&i.TaskID,
		&i.UserID,
		&i.StartAt,
		&i.EndAt,
		&i.Status,
		&i.Notes,
		&i.CreatedAt,
		&i.UpdatedAt,
	)
	return i, err
}

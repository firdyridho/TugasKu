package sqlc

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

const getUserCalendarPreferences = `-- name: GetUserCalendarPreferences :one
SELECT user_id, default_view_mobile, default_view_desktop, saved_filters, updated_at
FROM user_calendar_preferences
WHERE user_id = $1
LIMIT 1
`

func (q *Queries) GetUserCalendarPreferences(ctx context.Context, userID uuid.UUID) (UserCalendarPreference, error) {
	row := q.db.QueryRow(ctx, getUserCalendarPreferences, userID)
	var i UserCalendarPreference
	err := row.Scan(
		&i.UserID, &i.DefaultViewMobile, &i.DefaultViewDesktop, &i.SavedFilters, &i.UpdatedAt,
	)
	return i, err
}

const upsertUserCalendarPreferences = `-- name: UpsertUserCalendarPreferences :one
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
RETURNING user_id, default_view_mobile, default_view_desktop, saved_filters, updated_at
`

type UpsertUserCalendarPreferencesParams struct {
	UserID             uuid.UUID `json:"user_id"`
	DefaultViewMobile  string    `json:"default_view_mobile"`
	DefaultViewDesktop string    `json:"default_view_desktop"`
	SavedFilters       []byte    `json:"saved_filters"`
}

func (q *Queries) UpsertUserCalendarPreferences(ctx context.Context, arg UpsertUserCalendarPreferencesParams) (UserCalendarPreference, error) {
	row := q.db.QueryRow(ctx, upsertUserCalendarPreferences,
		arg.UserID, arg.DefaultViewMobile, arg.DefaultViewDesktop, arg.SavedFilters,
	)
	var i UserCalendarPreference
	err := row.Scan(
		&i.UserID, &i.DefaultViewMobile, &i.DefaultViewDesktop, &i.SavedFilters, &i.UpdatedAt,
	)
	return i, err
}

const createPersonalEvent = `-- name: CreatePersonalEvent :one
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
RETURNING id, user_id, category_id, title, description, location, is_all_day, event_date, start_at, end_at, created_at, updated_at, deleted_at
`

type CreatePersonalEventParams struct {
	ID          uuid.UUID     `json:"id"`
	UserID      uuid.UUID     `json:"user_id"`
	CategoryID  uuid.NullUUID `json:"category_id"`
	Title       string        `json:"title"`
	Description *string       `json:"description"`
	Location    *string       `json:"location"`
	IsAllDay    bool          `json:"is_all_day"`
	EventDate   pgtype.Date   `json:"event_date"`
	StartAt     *time.Time    `json:"start_at"`
	EndAt       *time.Time    `json:"end_at"`
}

func (q *Queries) CreatePersonalEvent(ctx context.Context, arg CreatePersonalEventParams) (PersonalEvent, error) {
	row := q.db.QueryRow(ctx, createPersonalEvent,
		arg.ID, arg.UserID, arg.CategoryID, arg.Title, arg.Description,
		arg.Location, arg.IsAllDay, arg.EventDate, arg.StartAt, arg.EndAt,
	)
	var i PersonalEvent
	err := row.Scan(
		&i.ID, &i.UserID, &i.CategoryID, &i.Title, &i.Description, &i.Location,
		&i.IsAllDay, &i.EventDate, &i.StartAt, &i.EndAt, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt,
	)
	return i, err
}

type PersonalEventRow struct {
	ID               uuid.UUID     `json:"id"`
	UserID           uuid.UUID     `json:"user_id"`
	CategoryID       uuid.NullUUID `json:"category_id"`
	CategoryName     *string       `json:"category_name"`
	CategoryColorHex *string       `json:"category_color_hex"`
	Title            string        `json:"title"`
	Description      *string       `json:"description"`
	Location         *string       `json:"location"`
	IsAllDay         bool          `json:"is_all_day"`
	EventDate        pgtype.Date   `json:"event_date"`
	StartAt          *time.Time    `json:"start_at"`
	EndAt            *time.Time    `json:"end_at"`
	CreatedAt        time.Time     `json:"created_at"`
	UpdatedAt        time.Time     `json:"updated_at"`
	DeletedAt        *time.Time    `json:"deleted_at"`
}

const getPersonalEventByID = `-- name: GetPersonalEventByID :one
SELECT
    pe.id, pe.user_id, pe.category_id,
    c.name AS category_name, c.color_hex AS category_color_hex,
    pe.title, pe.description, pe.location, pe.is_all_day,
    pe.event_date, pe.start_at, pe.end_at,
    pe.created_at, pe.updated_at, pe.deleted_at
FROM personal_events pe
LEFT JOIN categories c ON c.id = pe.category_id AND c.deleted_at IS NULL
WHERE pe.id = $1 AND pe.user_id = $2 AND pe.deleted_at IS NULL
LIMIT 1
`

type GetPersonalEventByIDParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) GetPersonalEventByID(ctx context.Context, arg GetPersonalEventByIDParams) (PersonalEventRow, error) {
	row := q.db.QueryRow(ctx, getPersonalEventByID, arg.ID, arg.UserID)
	var i PersonalEventRow
	err := row.Scan(
		&i.ID, &i.UserID, &i.CategoryID, &i.CategoryName, &i.CategoryColorHex,
		&i.Title, &i.Description, &i.Location, &i.IsAllDay,
		&i.EventDate, &i.StartAt, &i.EndAt, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt,
	)
	return i, err
}

const listPersonalEventsByUser = `-- name: ListPersonalEventsByUser :many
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
      $2::DATE IS NULL
      OR $3::DATE IS NULL
      OR (pe.is_all_day = TRUE AND pe.event_date >= $2::DATE AND pe.event_date <= $3::DATE)
      OR (pe.is_all_day = FALSE AND pe.start_at <= $5::TIMESTAMPTZ AND pe.end_at >= $4::TIMESTAMPTZ)
  )
ORDER BY COALESCE(pe.start_at, (pe.event_date::TEXT || ' 00:00:00')::TIMESTAMP AT TIME ZONE 'Asia/Jakarta') ASC, pe.created_at ASC
`

type ListPersonalEventsByUserParams struct {
	UserID    uuid.UUID   `json:"user_id"`
	StartDate pgtype.Date `json:"start_date"`
	EndDate   pgtype.Date `json:"end_date"`
	StartTs   *time.Time  `json:"start_ts"`
	EndTs     *time.Time  `json:"end_ts"`
}

func (q *Queries) ListPersonalEventsByUser(ctx context.Context, arg ListPersonalEventsByUserParams) ([]PersonalEventRow, error) {
	rows, err := q.db.Query(ctx, listPersonalEventsByUser,
		arg.UserID, arg.StartDate, arg.EndDate, arg.StartTs, arg.EndTs,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []PersonalEventRow{}
	for rows.Next() {
		var i PersonalEventRow
		if err := rows.Scan(
			&i.ID, &i.UserID, &i.CategoryID, &i.CategoryName, &i.CategoryColorHex,
			&i.Title, &i.Description, &i.Location, &i.IsAllDay,
			&i.EventDate, &i.StartAt, &i.EndAt, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, rows.Err()
}

const updatePersonalEvent = `-- name: UpdatePersonalEvent :one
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
RETURNING id, user_id, category_id, title, description, location, is_all_day, event_date, start_at, end_at, created_at, updated_at, deleted_at
`

type UpdatePersonalEventParams struct {
	ID          uuid.UUID     `json:"id"`
	UserID      uuid.UUID     `json:"user_id"`
	CategoryID  uuid.NullUUID `json:"category_id"`
	Title       string        `json:"title"`
	Description *string       `json:"description"`
	Location    *string       `json:"location"`
	IsAllDay    bool          `json:"is_all_day"`
	EventDate   pgtype.Date   `json:"event_date"`
	StartAt     *time.Time    `json:"start_at"`
	EndAt       *time.Time    `json:"end_at"`
}

func (q *Queries) UpdatePersonalEvent(ctx context.Context, arg UpdatePersonalEventParams) (PersonalEvent, error) {
	row := q.db.QueryRow(ctx, updatePersonalEvent,
		arg.ID, arg.UserID, arg.CategoryID, arg.Title, arg.Description,
		arg.Location, arg.IsAllDay, arg.EventDate, arg.StartAt, arg.EndAt,
	)
	var i PersonalEvent
	err := row.Scan(
		&i.ID, &i.UserID, &i.CategoryID, &i.Title, &i.Description, &i.Location,
		&i.IsAllDay, &i.EventDate, &i.StartAt, &i.EndAt, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt,
	)
	return i, err
}

const softDeletePersonalEvent = `-- name: SoftDeletePersonalEvent :execrows
UPDATE personal_events
SET deleted_at = NOW(),
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
`

type SoftDeletePersonalEventParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) SoftDeletePersonalEvent(ctx context.Context, arg SoftDeletePersonalEventParams) (int64, error) {
	result, err := q.db.Exec(ctx, softDeletePersonalEvent, arg.ID, arg.UserID)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected(), nil
}

const listCalendarWorkSessions = `-- name: ListCalendarWorkSessions :many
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
ORDER BY tws.start_at ASC
`

type ListCalendarWorkSessionsParams struct {
	UserID  uuid.UUID `json:"user_id"`
	StartAt time.Time `json:"start_at"`
	EndAt   time.Time `json:"end_at"`
}

type ListCalendarWorkSessionsRow struct {
	ID               uuid.UUID     `json:"id"`
	TaskID           uuid.UUID     `json:"task_id"`
	StartAt          time.Time     `json:"start_at"`
	EndAt            time.Time     `json:"end_at"`
	Status           string        `json:"status"`
	Notes            *string       `json:"notes"`
	TaskTitle        string        `json:"task_title"`
	TaskStatus       string        `json:"task_status"`
	TaskPriority     string        `json:"task_priority"`
	CategoryID       uuid.NullUUID `json:"category_id"`
	CategoryName     *string       `json:"category_name"`
	CategoryColorHex *string       `json:"category_color_hex"`
	CourseID         uuid.NullUUID `json:"course_id"`
	CourseTitle      *string       `json:"course_title"`
	OrgID            uuid.NullUUID `json:"org_id"`
	OrgName          *string       `json:"org_name"`
}

func (q *Queries) ListCalendarWorkSessions(ctx context.Context, arg ListCalendarWorkSessionsParams) ([]ListCalendarWorkSessionsRow, error) {
	rows, err := q.db.Query(ctx, listCalendarWorkSessions, arg.UserID, arg.StartAt, arg.EndAt)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ListCalendarWorkSessionsRow{}
	for rows.Next() {
		var i ListCalendarWorkSessionsRow
		if err := rows.Scan(
			&i.ID, &i.TaskID, &i.StartAt, &i.EndAt, &i.Status, &i.Notes,
			&i.TaskTitle, &i.TaskStatus, &i.TaskPriority,
			&i.CategoryID, &i.CategoryName, &i.CategoryColorHex,
			&i.CourseID, &i.CourseTitle, &i.OrgID, &i.OrgName,
		); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, rows.Err()
}

const listCalendarTaskDeadlines = `-- name: ListCalendarTaskDeadlines :many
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
ORDER BY COALESCE(t.due_at, (t.due_date::TEXT || ' 23:59:59')::TIMESTAMP AT TIME ZONE 'Asia/Jakarta') ASC
`

type ListCalendarTaskDeadlinesParams struct {
	UserID    uuid.UUID   `json:"user_id"`
	StartDate pgtype.Date `json:"start_date"`
	EndDate   pgtype.Date `json:"end_date"`
	StartAt   time.Time   `json:"start_at"`
	EndAt     time.Time   `json:"end_at"`
}

type ListCalendarTaskDeadlinesRow struct {
	ID                 uuid.UUID     `json:"id"`
	Title              string        `json:"title"`
	Status             string        `json:"status"`
	Priority           string        `json:"priority"`
	DueDate            pgtype.Date   `json:"due_date"`
	DueAt              *time.Time    `json:"due_at"`
	StartTime          pgtype.Time   `json:"start_time"`
	EndTime            pgtype.Time   `json:"end_time"`
	HabitID            uuid.NullUUID `json:"habit_id"`
	SubmissionLocation *string       `json:"submission_location"`
	CategoryID         uuid.NullUUID `json:"category_id"`
	CategoryName       *string       `json:"category_name"`
	CategoryColorHex   *string       `json:"category_color_hex"`
	CourseID           uuid.NullUUID `json:"course_id"`
	CourseTitle        *string       `json:"course_title"`
	OrgID              uuid.NullUUID `json:"org_id"`
	OrgName            *string       `json:"org_name"`
}

func (q *Queries) ListCalendarTaskDeadlines(ctx context.Context, arg ListCalendarTaskDeadlinesParams) ([]ListCalendarTaskDeadlinesRow, error) {
	rows, err := q.db.Query(ctx, listCalendarTaskDeadlines,
		arg.UserID, arg.StartDate, arg.EndDate, arg.StartAt, arg.EndAt,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ListCalendarTaskDeadlinesRow{}
	for rows.Next() {
		var i ListCalendarTaskDeadlinesRow
		if err := rows.Scan(
			&i.ID, &i.Title, &i.Status, &i.Priority, &i.DueDate, &i.DueAt,
			&i.StartTime, &i.EndTime, &i.HabitID,
			&i.SubmissionLocation, &i.CategoryID, &i.CategoryName, &i.CategoryColorHex,
			&i.CourseID, &i.CourseTitle, &i.OrgID, &i.OrgName,
		); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, rows.Err()
}

const listCalendarCourseExams = `-- name: ListCalendarCourseExams :many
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
ORDER BY ce.exam_at ASC
`

type ListCalendarCourseExamsParams struct {
	UserID  uuid.UUID `json:"user_id"`
	StartAt time.Time `json:"start_at"`
	EndAt   time.Time `json:"end_at"`
}

type ListCalendarCourseExamsRow struct {
	ID             uuid.UUID  `json:"id"`
	CourseID       uuid.UUID  `json:"course_id"`
	ExamType       string     `json:"exam_type"`
	Title          string     `json:"title"`
	ExamAt         *time.Time `json:"exam_at"`
	Description    *string    `json:"description"`
	CourseTitle    string     `json:"course_title"`
	CourseRoom     *string    `json:"course_room"`
	CourseColorHex *string    `json:"course_color_hex"`
}

func (q *Queries) ListCalendarCourseExams(ctx context.Context, arg ListCalendarCourseExamsParams) ([]ListCalendarCourseExamsRow, error) {
	rows, err := q.db.Query(ctx, listCalendarCourseExams, arg.UserID, arg.StartAt, arg.EndAt)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ListCalendarCourseExamsRow{}
	for rows.Next() {
		var i ListCalendarCourseExamsRow
		if err := rows.Scan(
			&i.ID, &i.CourseID, &i.ExamType, &i.Title, &i.ExamAt, &i.Description,
			&i.CourseTitle, &i.CourseRoom, &i.CourseColorHex,
		); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, rows.Err()
}

const listCalendarOrgAgendas = `-- name: ListCalendarOrgAgendas :many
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
ORDER BY oa.agenda_date ASC, oa.start_time ASC NULLS LAST
`

type ListCalendarOrgAgendasParams struct {
	UserID    uuid.UUID   `json:"user_id"`
	StartDate pgtype.Date `json:"start_date"`
	EndDate   pgtype.Date `json:"end_date"`
}

type ListCalendarOrgAgendasRow struct {
	ID          uuid.UUID   `json:"id"`
	OrgID       uuid.UUID   `json:"org_id"`
	OrgName     string      `json:"org_name"`
	Title       string      `json:"title"`
	Description *string     `json:"description"`
	AgendaDate  pgtype.Date `json:"agenda_date"`
	StartTime   pgtype.Time `json:"start_time"`
	EndTime     pgtype.Time `json:"end_time"`
	Location    *string     `json:"location"`
	AgendaType  string      `json:"agenda_type"`
	Status      string      `json:"status"`
}

func (q *Queries) ListCalendarOrgAgendas(ctx context.Context, arg ListCalendarOrgAgendasParams) ([]ListCalendarOrgAgendasRow, error) {
	rows, err := q.db.Query(ctx, listCalendarOrgAgendas, arg.UserID, arg.StartDate, arg.EndDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ListCalendarOrgAgendasRow{}
	for rows.Next() {
		var i ListCalendarOrgAgendasRow
		if err := rows.Scan(
			&i.ID, &i.OrgID, &i.OrgName, &i.Title, &i.Description,
			&i.AgendaDate, &i.StartTime, &i.EndTime, &i.Location,
			&i.AgendaType, &i.Status,
		); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, rows.Err()
}

const listCalendarGoalMilestones = `-- name: ListCalendarGoalMilestones :many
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
ORDER BY gm.target_date ASC, gm.position ASC
`

type ListCalendarGoalMilestonesParams struct {
	UserID    uuid.UUID   `json:"user_id"`
	StartDate pgtype.Date `json:"start_date"`
	EndDate   pgtype.Date `json:"end_date"`
}

type ListCalendarGoalMilestonesRow struct {
	ID               uuid.UUID     `json:"id"`
	GoalID           uuid.UUID     `json:"goal_id"`
	Title            string        `json:"title"`
	TargetDate       pgtype.Date   `json:"target_date"`
	Status           string        `json:"status"`
	GoalTitle        string        `json:"goal_title"`
	CategoryID       uuid.NullUUID `json:"category_id"`
	CategoryName     *string       `json:"category_name"`
	CategoryColorHex *string       `json:"category_color_hex"`
}

func (q *Queries) ListCalendarGoalMilestones(ctx context.Context, arg ListCalendarGoalMilestonesParams) ([]ListCalendarGoalMilestonesRow, error) {
	rows, err := q.db.Query(ctx, listCalendarGoalMilestones, arg.UserID, arg.StartDate, arg.EndDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ListCalendarGoalMilestonesRow{}
	for rows.Next() {
		var i ListCalendarGoalMilestonesRow
		if err := rows.Scan(
			&i.ID, &i.GoalID, &i.Title, &i.TargetDate, &i.Status,
			&i.GoalTitle, &i.CategoryID, &i.CategoryName, &i.CategoryColorHex,
		); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, rows.Err()
}

const listCalendarGoalTargets = `-- name: ListCalendarGoalTargets :many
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
ORDER BY g.target_date ASC
`

type ListCalendarGoalTargetsParams struct {
	UserID    uuid.UUID   `json:"user_id"`
	StartDate pgtype.Date `json:"start_date"`
	EndDate   pgtype.Date `json:"end_date"`
}

type ListCalendarGoalTargetsRow struct {
	ID               uuid.UUID     `json:"id"`
	Title            string        `json:"title"`
	GoalType         string        `json:"goal_type"`
	TargetDate       pgtype.Date   `json:"target_date"`
	Status           string        `json:"status"`
	CategoryID       uuid.NullUUID `json:"category_id"`
	CategoryName     *string       `json:"category_name"`
	CategoryColorHex *string       `json:"category_color_hex"`
}

func (q *Queries) ListCalendarGoalTargets(ctx context.Context, arg ListCalendarGoalTargetsParams) ([]ListCalendarGoalTargetsRow, error) {
	rows, err := q.db.Query(ctx, listCalendarGoalTargets, arg.UserID, arg.StartDate, arg.EndDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ListCalendarGoalTargetsRow{}
	for rows.Next() {
		var i ListCalendarGoalTargetsRow
		if err := rows.Scan(
			&i.ID, &i.Title, &i.GoalType, &i.TargetDate, &i.Status,
			&i.CategoryID, &i.CategoryName, &i.CategoryColorHex,
		); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, rows.Err()
}

const getDashboardCounts = `-- name: GetDashboardCounts :one
SELECT
    (SELECT COUNT(*)::BIGINT FROM organisations o WHERE o.user_id = $1 AND o.deleted_at IS NULL AND o.archived_at IS NULL) AS active_orgs_count,
    (SELECT COUNT(*)::BIGINT FROM courses c WHERE c.user_id = $1 AND c.deleted_at IS NULL AND c.archived_at IS NULL) AS active_courses_count,
    (SELECT COUNT(*)::BIGINT FROM tasks t WHERE t.user_id = $1 AND t.deleted_at IS NULL AND t.archived_at IS NULL AND t.status IN ('todo', 'in_progress')) AS incomplete_tasks_count,
    (SELECT COUNT(*)::BIGINT FROM tasks t WHERE t.user_id = $1 AND t.deleted_at IS NULL AND t.archived_at IS NULL AND t.status = 'completed') AS completed_tasks_count,
    (SELECT COUNT(*)::BIGINT FROM tasks t WHERE t.user_id = $1 AND t.deleted_at IS NULL AND t.archived_at IS NULL AND t.status IN ('todo', 'in_progress', 'completed')) AS total_tracked_tasks_count
`

type GetDashboardCountsRow struct {
	ActiveOrgsCount         int64 `json:"active_orgs_count"`
	ActiveCoursesCount      int64 `json:"active_courses_count"`
	IncompleteTasksCount    int64 `json:"incomplete_tasks_count"`
	CompletedTasksCount     int64 `json:"completed_tasks_count"`
	TotalTrackedTasksCount  int64 `json:"total_tracked_tasks_count"`
}

func (q *Queries) GetDashboardCounts(ctx context.Context, userID uuid.UUID) (GetDashboardCountsRow, error) {
	row := q.db.QueryRow(ctx, getDashboardCounts, userID)
	var i GetDashboardCountsRow
	err := row.Scan(
		&i.ActiveOrgsCount, &i.ActiveCoursesCount, &i.IncompleteTasksCount,
		&i.CompletedTasksCount, &i.TotalTrackedTasksCount,
	)
	return i, err
}

const listCompletedTaskTimestampsInRange = `-- name: ListCompletedTaskTimestampsInRange :many
SELECT completed_at
FROM tasks
WHERE user_id = $1
  AND deleted_at IS NULL
  AND status = 'completed'
  AND completed_at IS NOT NULL
  AND completed_at >= $2
  AND completed_at <= $3
`

type ListCompletedTaskTimestampsInRangeParams struct {
	UserID  uuid.UUID `json:"user_id"`
	StartAt time.Time `json:"start_at"`
	EndAt   time.Time `json:"end_at"`
}

func (q *Queries) ListCompletedTaskTimestampsInRange(ctx context.Context, arg ListCompletedTaskTimestampsInRangeParams) ([]*time.Time, error) {
	rows, err := q.db.Query(ctx, listCompletedTaskTimestampsInRange, arg.UserID, arg.StartAt, arg.EndAt)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []*time.Time{}
	for rows.Next() {
		var t *time.Time
		if err := rows.Scan(&t); err != nil {
			return nil, err
		}
		items = append(items, t)
	}
	return items, rows.Err()
}

const listActiveTasksCategoryDistribution = `-- name: ListActiveTasksCategoryDistribution :many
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
ORDER BY task_count DESC, category_name ASC
`

type ListActiveTasksCategoryDistributionRow struct {
	CategoryID   uuid.NullUUID `json:"category_id"`
	CategoryName string        `json:"category_name"`
	ColorHex     string        `json:"color_hex"`
	TaskCount    int64         `json:"task_count"`
}

func (q *Queries) ListActiveTasksCategoryDistribution(ctx context.Context, userID uuid.UUID) ([]ListActiveTasksCategoryDistributionRow, error) {
	rows, err := q.db.Query(ctx, listActiveTasksCategoryDistribution, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ListActiveTasksCategoryDistributionRow{}
	for rows.Next() {
		var i ListActiveTasksCategoryDistributionRow
		if err := rows.Scan(&i.CategoryID, &i.CategoryName, &i.ColorHex, &i.TaskCount); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, rows.Err()
}

const listUpcomingTaskDeadlines = `-- name: ListUpcomingTaskDeadlines :many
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
ORDER BY COALESCE(t.due_at, ((t.due_date::TEXT || ' 23:59:59')::TIMESTAMP AT TIME ZONE $2::TEXT)) ASC
LIMIT 5
`

type ListUpcomingTaskDeadlinesParams struct {
	UserID uuid.UUID `json:"user_id"`
	Tz     string    `json:"tz"`
}

type ListUpcomingTaskDeadlinesRow struct {
	ID               uuid.UUID     `json:"id"`
	Title            string        `json:"title"`
	Status           string        `json:"status"`
	Priority         string        `json:"priority"`
	DueDate          pgtype.Date   `json:"due_date"`
	DueAt            *time.Time    `json:"due_at"`
	CategoryID       uuid.NullUUID `json:"category_id"`
	CategoryName     *string       `json:"category_name"`
	CategoryColorHex *string       `json:"category_color_hex"`
	CourseID         uuid.NullUUID `json:"course_id"`
	CourseTitle      *string       `json:"course_title"`
	OrgID            uuid.NullUUID `json:"org_id"`
	OrgName          *string       `json:"org_name"`
}

func (q *Queries) ListUpcomingTaskDeadlines(ctx context.Context, arg ListUpcomingTaskDeadlinesParams) ([]ListUpcomingTaskDeadlinesRow, error) {
	rows, err := q.db.Query(ctx, listUpcomingTaskDeadlines, arg.UserID, arg.Tz)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ListUpcomingTaskDeadlinesRow{}
	for rows.Next() {
		var i ListUpcomingTaskDeadlinesRow
		if err := rows.Scan(
			&i.ID, &i.Title, &i.Status, &i.Priority, &i.DueDate, &i.DueAt,
			&i.CategoryID, &i.CategoryName, &i.CategoryColorHex,
			&i.CourseID, &i.CourseTitle, &i.OrgID, &i.OrgName,
		); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, rows.Err()
}

package sqlc

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

const createRecurrenceRule = `-- name: CreateRecurrenceRule :one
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
RETURNING id, user_id, task_id, personal_event_id, frequency, interval_count, weekdays, day_of_month, end_type, until_date, max_occurrences, created_at, updated_at, deleted_at
`

type CreateRecurrenceRuleParams struct {
	ID              uuid.UUID     `json:"id"`
	UserID          uuid.UUID     `json:"user_id"`
	TaskID          uuid.NullUUID `json:"task_id"`
	PersonalEventID uuid.NullUUID `json:"personal_event_id"`
	Frequency       string        `json:"frequency"`
	IntervalCount   int32         `json:"interval_count"`
	Weekdays        []byte        `json:"weekdays"`
	DayOfMonth      *int16        `json:"day_of_month"`
	EndType         string        `json:"end_type"`
	UntilDate       pgtype.Date   `json:"until_date"`
	MaxOccurrences  *int32        `json:"max_occurrences"`
}

func (q *Queries) CreateRecurrenceRule(ctx context.Context, arg CreateRecurrenceRuleParams) (RecurrenceRule, error) {
	row := q.db.QueryRow(ctx, createRecurrenceRule,
		arg.ID,
		arg.UserID,
		arg.TaskID,
		arg.PersonalEventID,
		arg.Frequency,
		arg.IntervalCount,
		arg.Weekdays,
		arg.DayOfMonth,
		arg.EndType,
		arg.UntilDate,
		arg.MaxOccurrences,
	)
	var i RecurrenceRule
	err := row.Scan(
		&i.ID,
		&i.UserID,
		&i.TaskID,
		&i.PersonalEventID,
		&i.Frequency,
		&i.IntervalCount,
		&i.Weekdays,
		&i.DayOfMonth,
		&i.EndType,
		&i.UntilDate,
		&i.MaxOccurrences,
		&i.CreatedAt,
		&i.UpdatedAt,
		&i.DeletedAt,
	)
	return i, err
}

const deleteRecurrenceExceptionsFromDate = `-- name: DeleteRecurrenceExceptionsFromDate :exec
DELETE FROM recurrence_exceptions
WHERE rule_id = $1
  AND user_id = $2
  AND occurrence_date >= $3
`

type DeleteRecurrenceExceptionsFromDateParams struct {
	RuleID         uuid.UUID   `json:"rule_id"`
	UserID         uuid.UUID   `json:"user_id"`
	OccurrenceDate pgtype.Date `json:"occurrence_date"`
}

func (q *Queries) DeleteRecurrenceExceptionsFromDate(ctx context.Context, arg DeleteRecurrenceExceptionsFromDateParams) error {
	_, err := q.db.Exec(ctx, deleteRecurrenceExceptionsFromDate, arg.RuleID, arg.UserID, arg.OccurrenceDate)
	return err
}

const getRecurrenceRuleByID = `-- name: GetRecurrenceRuleByID :one
SELECT id, user_id, task_id, personal_event_id, frequency, interval_count, weekdays, day_of_month, end_type, until_date, max_occurrences, created_at, updated_at, deleted_at
FROM recurrence_rules
WHERE id = $1
  AND user_id = $2
  AND deleted_at IS NULL
LIMIT 1
`

type GetRecurrenceRuleByIDParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) GetRecurrenceRuleByID(ctx context.Context, arg GetRecurrenceRuleByIDParams) (RecurrenceRule, error) {
	row := q.db.QueryRow(ctx, getRecurrenceRuleByID, arg.ID, arg.UserID)
	var i RecurrenceRule
	err := row.Scan(
		&i.ID,
		&i.UserID,
		&i.TaskID,
		&i.PersonalEventID,
		&i.Frequency,
		&i.IntervalCount,
		&i.Weekdays,
		&i.DayOfMonth,
		&i.EndType,
		&i.UntilDate,
		&i.MaxOccurrences,
		&i.CreatedAt,
		&i.UpdatedAt,
		&i.DeletedAt,
	)
	return i, err
}

const getRecurrenceRuleByPersonalEventID = `-- name: GetRecurrenceRuleByPersonalEventID :one
SELECT id, user_id, task_id, personal_event_id, frequency, interval_count, weekdays, day_of_month, end_type, until_date, max_occurrences, created_at, updated_at, deleted_at
FROM recurrence_rules
WHERE personal_event_id = $1
  AND user_id = $2
  AND deleted_at IS NULL
LIMIT 1
`

type GetRecurrenceRuleByPersonalEventIDParams struct {
	PersonalEventID uuid.NullUUID `json:"personal_event_id"`
	UserID          uuid.UUID     `json:"user_id"`
}

func (q *Queries) GetRecurrenceRuleByPersonalEventID(ctx context.Context, arg GetRecurrenceRuleByPersonalEventIDParams) (RecurrenceRule, error) {
	row := q.db.QueryRow(ctx, getRecurrenceRuleByPersonalEventID, arg.PersonalEventID, arg.UserID)
	var i RecurrenceRule
	err := row.Scan(
		&i.ID,
		&i.UserID,
		&i.TaskID,
		&i.PersonalEventID,
		&i.Frequency,
		&i.IntervalCount,
		&i.Weekdays,
		&i.DayOfMonth,
		&i.EndType,
		&i.UntilDate,
		&i.MaxOccurrences,
		&i.CreatedAt,
		&i.UpdatedAt,
		&i.DeletedAt,
	)
	return i, err
}

const getRecurrenceRuleByTaskID = `-- name: GetRecurrenceRuleByTaskID :one
SELECT id, user_id, task_id, personal_event_id, frequency, interval_count, weekdays, day_of_month, end_type, until_date, max_occurrences, created_at, updated_at, deleted_at
FROM recurrence_rules
WHERE task_id = $1
  AND user_id = $2
  AND deleted_at IS NULL
LIMIT 1
`

type GetRecurrenceRuleByTaskIDParams struct {
	TaskID uuid.NullUUID `json:"task_id"`
	UserID uuid.UUID     `json:"user_id"`
}

func (q *Queries) GetRecurrenceRuleByTaskID(ctx context.Context, arg GetRecurrenceRuleByTaskIDParams) (RecurrenceRule, error) {
	row := q.db.QueryRow(ctx, getRecurrenceRuleByTaskID, arg.TaskID, arg.UserID)
	var i RecurrenceRule
	err := row.Scan(
		&i.ID,
		&i.UserID,
		&i.TaskID,
		&i.PersonalEventID,
		&i.Frequency,
		&i.IntervalCount,
		&i.Weekdays,
		&i.DayOfMonth,
		&i.EndType,
		&i.UntilDate,
		&i.MaxOccurrences,
		&i.CreatedAt,
		&i.UpdatedAt,
		&i.DeletedAt,
	)
	return i, err
}

const listRecurrenceExceptionsByRule = `-- name: ListRecurrenceExceptionsByRule :many
SELECT id, rule_id, user_id, occurrence_date, exception_type, override_title, override_date, override_start_at, override_end_at, override_status, notes, created_at, updated_at
FROM recurrence_exceptions
WHERE rule_id = $1
  AND user_id = $2
ORDER BY occurrence_date ASC
`

type ListRecurrenceExceptionsByRuleParams struct {
	RuleID uuid.UUID `json:"rule_id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) ListRecurrenceExceptionsByRule(ctx context.Context, arg ListRecurrenceExceptionsByRuleParams) ([]RecurrenceException, error) {
	rows, err := q.db.Query(ctx, listRecurrenceExceptionsByRule, arg.RuleID, arg.UserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []RecurrenceException{}
	for rows.Next() {
		var i RecurrenceException
		if err := rows.Scan(
			&i.ID,
			&i.RuleID,
			&i.UserID,
			&i.OccurrenceDate,
			&i.ExceptionType,
			&i.OverrideTitle,
			&i.OverrideDate,
			&i.OverrideStartAt,
			&i.OverrideEndAt,
			&i.OverrideStatus,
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

const listRecurrenceExceptionsByUser = `-- name: ListRecurrenceExceptionsByUser :many
SELECT id, rule_id, user_id, occurrence_date, exception_type, override_title, override_date, override_start_at, override_end_at, override_status, notes, created_at, updated_at
FROM recurrence_exceptions
WHERE user_id = $1
ORDER BY occurrence_date ASC
`

func (q *Queries) ListRecurrenceExceptionsByUser(ctx context.Context, userID uuid.UUID) ([]RecurrenceException, error) {
	rows, err := q.db.Query(ctx, listRecurrenceExceptionsByUser, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []RecurrenceException{}
	for rows.Next() {
		var i RecurrenceException
		if err := rows.Scan(
			&i.ID,
			&i.RuleID,
			&i.UserID,
			&i.OccurrenceDate,
			&i.ExceptionType,
			&i.OverrideTitle,
			&i.OverrideDate,
			&i.OverrideStartAt,
			&i.OverrideEndAt,
			&i.OverrideStatus,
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

const listRecurrenceRulesByUser = `-- name: ListRecurrenceRulesByUser :many
SELECT id, user_id, task_id, personal_event_id, frequency, interval_count, weekdays, day_of_month, end_type, until_date, max_occurrences, created_at, updated_at, deleted_at
FROM recurrence_rules
WHERE user_id = $1
  AND deleted_at IS NULL
ORDER BY created_at ASC
`

func (q *Queries) ListRecurrenceRulesByUser(ctx context.Context, userID uuid.UUID) ([]RecurrenceRule, error) {
	rows, err := q.db.Query(ctx, listRecurrenceRulesByUser, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []RecurrenceRule{}
	for rows.Next() {
		var i RecurrenceRule
		if err := rows.Scan(
			&i.ID,
			&i.UserID,
			&i.TaskID,
			&i.PersonalEventID,
			&i.Frequency,
			&i.IntervalCount,
			&i.Weekdays,
			&i.DayOfMonth,
			&i.EndType,
			&i.UntilDate,
			&i.MaxOccurrences,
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

const listRecurringPersonalEventsForCalendar = `-- name: ListRecurringPersonalEventsForCalendar :many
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
  AND pe.deleted_at IS NULL
`

type ListRecurringPersonalEventsForCalendarRow struct {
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
	RuleID           uuid.UUID     `json:"rule_id"`
	Frequency        string        `json:"frequency"`
	IntervalCount    int32         `json:"interval_count"`
	Weekdays         []byte        `json:"weekdays"`
	DayOfMonth       *int16        `json:"day_of_month"`
	EndType          string        `json:"end_type"`
	UntilDate        pgtype.Date   `json:"until_date"`
	MaxOccurrences   *int32        `json:"max_occurrences"`
}

func (q *Queries) ListRecurringPersonalEventsForCalendar(ctx context.Context, userID uuid.UUID) ([]ListRecurringPersonalEventsForCalendarRow, error) {
	rows, err := q.db.Query(ctx, listRecurringPersonalEventsForCalendar, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ListRecurringPersonalEventsForCalendarRow{}
	for rows.Next() {
		var i ListRecurringPersonalEventsForCalendarRow
		if err := rows.Scan(
			&i.ID,
			&i.UserID,
			&i.CategoryID,
			&i.CategoryName,
			&i.CategoryColorHex,
			&i.Title,
			&i.Description,
			&i.Location,
			&i.IsAllDay,
			&i.EventDate,
			&i.StartAt,
			&i.EndAt,
			&i.RuleID,
			&i.Frequency,
			&i.IntervalCount,
			&i.Weekdays,
			&i.DayOfMonth,
			&i.EndType,
			&i.UntilDate,
			&i.MaxOccurrences,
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

const listRecurringTasksForCalendar = `-- name: ListRecurringTasksForCalendar :many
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
  AND (t.due_date IS NOT NULL OR t.due_at IS NOT NULL)
`

type ListRecurringTasksForCalendarRow struct {
	ID                 uuid.UUID     `json:"id"`
	UserID             uuid.UUID     `json:"user_id"`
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
	RuleID             uuid.UUID     `json:"rule_id"`
	Frequency          string        `json:"frequency"`
	IntervalCount      int32         `json:"interval_count"`
	Weekdays           []byte        `json:"weekdays"`
	DayOfMonth         *int16        `json:"day_of_month"`
	EndType            string        `json:"end_type"`
	UntilDate          pgtype.Date   `json:"until_date"`
	MaxOccurrences     *int32        `json:"max_occurrences"`
}

func (q *Queries) ListRecurringTasksForCalendar(ctx context.Context, userID uuid.UUID) ([]ListRecurringTasksForCalendarRow, error) {
	rows, err := q.db.Query(ctx, listRecurringTasksForCalendar, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ListRecurringTasksForCalendarRow{}
	for rows.Next() {
		var i ListRecurringTasksForCalendarRow
		if err := rows.Scan(
			&i.ID,
			&i.UserID,
			&i.Title,
			&i.Status,
			&i.Priority,
			&i.DueDate,
			&i.DueAt,
			&i.StartTime,
			&i.EndTime,
			&i.HabitID,
			&i.SubmissionLocation,
			&i.CategoryID,
			&i.CategoryName,
			&i.CategoryColorHex,
			&i.CourseID,
			&i.CourseTitle,
			&i.OrgID,
			&i.OrgName,
			&i.RuleID,
			&i.Frequency,
			&i.IntervalCount,
			&i.Weekdays,
			&i.DayOfMonth,
			&i.EndType,
			&i.UntilDate,
			&i.MaxOccurrences,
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

const softDeleteRecurrenceRule = `-- name: SoftDeleteRecurrenceRule :execrows
UPDATE recurrence_rules
SET deleted_at = NOW(),
    updated_at = NOW()
WHERE id = $1
  AND user_id = $2
  AND deleted_at IS NULL
`

type SoftDeleteRecurrenceRuleParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) SoftDeleteRecurrenceRule(ctx context.Context, arg SoftDeleteRecurrenceRuleParams) (int64, error) {
	result, err := q.db.Exec(ctx, softDeleteRecurrenceRule, arg.ID, arg.UserID)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected(), nil
}

const softDeleteRecurrenceRuleByPersonalEventID = `-- name: SoftDeleteRecurrenceRuleByPersonalEventID :execrows
UPDATE recurrence_rules
SET deleted_at = NOW(),
    updated_at = NOW()
WHERE personal_event_id = $1
  AND user_id = $2
  AND deleted_at IS NULL
`

type SoftDeleteRecurrenceRuleByPersonalEventIDParams struct {
	PersonalEventID uuid.NullUUID `json:"personal_event_id"`
	UserID          uuid.UUID     `json:"user_id"`
}

func (q *Queries) SoftDeleteRecurrenceRuleByPersonalEventID(ctx context.Context, arg SoftDeleteRecurrenceRuleByPersonalEventIDParams) (int64, error) {
	result, err := q.db.Exec(ctx, softDeleteRecurrenceRuleByPersonalEventID, arg.PersonalEventID, arg.UserID)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected(), nil
}

const softDeleteRecurrenceRuleByTaskID = `-- name: SoftDeleteRecurrenceRuleByTaskID :execrows
UPDATE recurrence_rules
SET deleted_at = NOW(),
    updated_at = NOW()
WHERE task_id = $1
  AND user_id = $2
  AND deleted_at IS NULL
`

type SoftDeleteRecurrenceRuleByTaskIDParams struct {
	TaskID uuid.NullUUID `json:"task_id"`
	UserID uuid.UUID     `json:"user_id"`
}

func (q *Queries) SoftDeleteRecurrenceRuleByTaskID(ctx context.Context, arg SoftDeleteRecurrenceRuleByTaskIDParams) (int64, error) {
	result, err := q.db.Exec(ctx, softDeleteRecurrenceRuleByTaskID, arg.TaskID, arg.UserID)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected(), nil
}

const updateRecurrenceRule = `-- name: UpdateRecurrenceRule :one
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
RETURNING id, user_id, task_id, personal_event_id, frequency, interval_count, weekdays, day_of_month, end_type, until_date, max_occurrences, created_at, updated_at, deleted_at
`

type UpdateRecurrenceRuleParams struct {
	ID             uuid.UUID   `json:"id"`
	UserID         uuid.UUID   `json:"user_id"`
	Frequency      string      `json:"frequency"`
	IntervalCount  int32       `json:"interval_count"`
	Weekdays       []byte      `json:"weekdays"`
	DayOfMonth     *int16      `json:"day_of_month"`
	EndType        string      `json:"end_type"`
	UntilDate      pgtype.Date `json:"until_date"`
	MaxOccurrences *int32      `json:"max_occurrences"`
}

func (q *Queries) UpdateRecurrenceRule(ctx context.Context, arg UpdateRecurrenceRuleParams) (RecurrenceRule, error) {
	row := q.db.QueryRow(ctx, updateRecurrenceRule,
		arg.ID,
		arg.UserID,
		arg.Frequency,
		arg.IntervalCount,
		arg.Weekdays,
		arg.DayOfMonth,
		arg.EndType,
		arg.UntilDate,
		arg.MaxOccurrences,
	)
	var i RecurrenceRule
	err := row.Scan(
		&i.ID,
		&i.UserID,
		&i.TaskID,
		&i.PersonalEventID,
		&i.Frequency,
		&i.IntervalCount,
		&i.Weekdays,
		&i.DayOfMonth,
		&i.EndType,
		&i.UntilDate,
		&i.MaxOccurrences,
		&i.CreatedAt,
		&i.UpdatedAt,
		&i.DeletedAt,
	)
	return i, err
}

const upsertRecurrenceException = `-- name: UpsertRecurrenceException :one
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
RETURNING id, rule_id, user_id, occurrence_date, exception_type, override_title, override_date, override_start_at, override_end_at, override_status, notes, created_at, updated_at
`

type UpsertRecurrenceExceptionParams struct {
	ID              uuid.UUID   `json:"id"`
	RuleID          uuid.UUID   `json:"rule_id"`
	UserID          uuid.UUID   `json:"user_id"`
	OccurrenceDate  pgtype.Date `json:"occurrence_date"`
	ExceptionType   string      `json:"exception_type"`
	OverrideTitle   *string     `json:"override_title"`
	OverrideDate    pgtype.Date `json:"override_date"`
	OverrideStartAt *time.Time  `json:"override_start_at"`
	OverrideEndAt   *time.Time  `json:"override_end_at"`
	OverrideStatus  *string     `json:"override_status"`
	Notes           *string     `json:"notes"`
}

func (q *Queries) UpsertRecurrenceException(ctx context.Context, arg UpsertRecurrenceExceptionParams) (RecurrenceException, error) {
	row := q.db.QueryRow(ctx, upsertRecurrenceException,
		arg.ID,
		arg.RuleID,
		arg.UserID,
		arg.OccurrenceDate,
		arg.ExceptionType,
		arg.OverrideTitle,
		arg.OverrideDate,
		arg.OverrideStartAt,
		arg.OverrideEndAt,
		arg.OverrideStatus,
		arg.Notes,
	)
	var i RecurrenceException
	err := row.Scan(
		&i.ID,
		&i.RuleID,
		&i.UserID,
		&i.OccurrenceDate,
		&i.ExceptionType,
		&i.OverrideTitle,
		&i.OverrideDate,
		&i.OverrideStartAt,
		&i.OverrideEndAt,
		&i.OverrideStatus,
		&i.Notes,
		&i.CreatedAt,
		&i.UpdatedAt,
	)
	return i, err
}

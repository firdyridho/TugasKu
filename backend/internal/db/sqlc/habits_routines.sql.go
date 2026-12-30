package sqlc

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

const archiveHabit = `-- name: ArchiveHabit :one
UPDATE habits
SET archived_at = CASE WHEN $3::BOOLEAN THEN COALESCE(archived_at, NOW()) ELSE NULL END,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
RETURNING id, user_id, category_id, title, habit_type, schedule_type, target_value::DOUBLE PRECISION AS target_value, unit, weekly_quota, start_time, end_time, notes, archived_at, created_at, updated_at, deleted_at
`

type ArchiveHabitParams struct {
	ID       uuid.UUID `json:"id"`
	UserID   uuid.UUID `json:"user_id"`
	Archived bool      `json:"archived"`
}

func (q *Queries) ArchiveHabit(ctx context.Context, arg ArchiveHabitParams) (Habit, error) {
	row := q.db.QueryRow(ctx, archiveHabit, arg.ID, arg.UserID, arg.Archived)
	var i Habit
	err := row.Scan(
		&i.ID, &i.UserID, &i.CategoryID, &i.Title, &i.HabitType, &i.ScheduleType,
		&i.TargetValue, &i.Unit, &i.WeeklyQuota, &i.StartTime, &i.EndTime, &i.Notes, &i.ArchivedAt, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt,
	)
	return i, err
}

const createHabit = `-- name: CreateHabit :one
INSERT INTO habits (
    id, user_id, category_id, title, habit_type, schedule_type, target_value, unit, weekly_quota, start_time, end_time, notes
) VALUES (
    $1, $2, $3, $4, $5, $6, $7::NUMERIC, $8, $9, $10, $11, $12
)
RETURNING id, user_id, category_id, title, habit_type, schedule_type, target_value::DOUBLE PRECISION AS target_value, unit, weekly_quota, start_time, end_time, notes, archived_at, created_at, updated_at, deleted_at
`

type CreateHabitParams struct {
	ID           uuid.UUID     `json:"id"`
	UserID       uuid.UUID     `json:"user_id"`
	CategoryID   uuid.NullUUID `json:"category_id"`
	Title        string        `json:"title"`
	HabitType    string        `json:"habit_type"`
	ScheduleType string        `json:"schedule_type"`
	TargetValue  *float64      `json:"target_value"`
	Unit         *string       `json:"unit"`
	WeeklyQuota  *int32        `json:"weekly_quota"`
	StartTime    pgtype.Time   `json:"start_time"`
	EndTime      pgtype.Time   `json:"end_time"`
	Notes        *string       `json:"notes"`
}

func (q *Queries) CreateHabit(ctx context.Context, arg CreateHabitParams) (Habit, error) {
	row := q.db.QueryRow(ctx, createHabit,
		arg.ID, arg.UserID, arg.CategoryID, arg.Title, arg.HabitType, arg.ScheduleType,
		arg.TargetValue, arg.Unit, arg.WeeklyQuota, arg.StartTime, arg.EndTime, arg.Notes,
	)
	var i Habit
	err := row.Scan(
		&i.ID, &i.UserID, &i.CategoryID, &i.Title, &i.HabitType, &i.ScheduleType,
		&i.TargetValue, &i.Unit, &i.WeeklyQuota, &i.StartTime, &i.EndTime, &i.Notes, &i.ArchivedAt, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt,
	)
	return i, err
}

const createHabitLog = `-- name: CreateHabitLog :one
INSERT INTO habit_logs (id, habit_id, user_id, log_date, value, notes)
SELECT $1, h.id, $2, $3, $4::NUMERIC, $5
FROM habits h
WHERE h.id = $6 AND h.user_id = $2 AND h.deleted_at IS NULL
RETURNING id, habit_id, user_id, log_date, value::DOUBLE PRECISION AS value, notes, created_at, updated_at
`

type CreateHabitLogParams struct {
	ID      uuid.UUID   `json:"id"`
	UserID  uuid.UUID   `json:"user_id"`
	LogDate pgtype.Date `json:"log_date"`
	Value   float64     `json:"value"`
	Notes   *string     `json:"notes"`
	HabitID uuid.UUID   `json:"habit_id"`
}

func (q *Queries) CreateHabitLog(ctx context.Context, arg CreateHabitLogParams) (HabitLog, error) {
	row := q.db.QueryRow(ctx, createHabitLog, arg.ID, arg.UserID, arg.LogDate, arg.Value, arg.Notes, arg.HabitID)
	var i HabitLog
	err := row.Scan(&i.ID, &i.HabitID, &i.UserID, &i.LogDate, &i.Value, &i.Notes, &i.CreatedAt, &i.UpdatedAt)
	return i, err
}

const createWeeklyRoutine = `-- name: CreateWeeklyRoutine :one
INSERT INTO weekly_routines (
    id, user_id, category_id, title, description, day_of_week, start_time, end_time, location, routine_type, color_hex
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11
)
RETURNING id, user_id, category_id, title, description, day_of_week, start_time, end_time, location, routine_type, color_hex, created_at, updated_at, deleted_at
`

type CreateWeeklyRoutineParams struct {
	ID          uuid.UUID     `json:"id"`
	UserID      uuid.UUID     `json:"user_id"`
	CategoryID  uuid.NullUUID `json:"category_id"`
	Title       string        `json:"title"`
	Description *string       `json:"description"`
	DayOfWeek   string        `json:"day_of_week"`
	StartTime   pgtype.Time   `json:"start_time"`
	EndTime     pgtype.Time   `json:"end_time"`
	Location    *string       `json:"location"`
	RoutineType string        `json:"routine_type"`
	ColorHex    string        `json:"color_hex"`
}

func (q *Queries) CreateWeeklyRoutine(ctx context.Context, arg CreateWeeklyRoutineParams) (WeeklyRoutine, error) {
	row := q.db.QueryRow(ctx, createWeeklyRoutine,
		arg.ID, arg.UserID, arg.CategoryID, arg.Title, arg.Description, arg.DayOfWeek,
		arg.StartTime, arg.EndTime, arg.Location, arg.RoutineType, arg.ColorHex,
	)
	var i WeeklyRoutine
	err := row.Scan(
		&i.ID, &i.UserID, &i.CategoryID, &i.Title, &i.Description, &i.DayOfWeek,
		&i.StartTime, &i.EndTime, &i.Location, &i.RoutineType, &i.ColorHex,
		&i.CreatedAt, &i.UpdatedAt, &i.DeletedAt,
	)
	return i, err
}

const deleteHabitException = `-- name: DeleteHabitException :execrows
DELETE FROM habit_schedule_exceptions e
USING habits h
WHERE e.id = $1 AND e.habit_id = h.id AND h.user_id = $2 AND h.deleted_at IS NULL
`

type DeleteHabitExceptionParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) DeleteHabitException(ctx context.Context, arg DeleteHabitExceptionParams) (int64, error) {
	tag, err := q.db.Exec(ctx, deleteHabitException, arg.ID, arg.UserID)
	return tag.RowsAffected(), err
}

const deleteHabitLog = `-- name: DeleteHabitLog :execrows
DELETE FROM habit_logs
WHERE id = $1 AND user_id = $2
`

type DeleteHabitLogParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) DeleteHabitLog(ctx context.Context, arg DeleteHabitLogParams) (int64, error) {
	tag, err := q.db.Exec(ctx, deleteHabitLog, arg.ID, arg.UserID)
	return tag.RowsAffected(), err
}

const deleteHabitScheduleDays = `-- name: DeleteHabitScheduleDays :exec
DELETE FROM habit_schedule_days
WHERE habit_id = $1
`

func (q *Queries) DeleteHabitScheduleDays(ctx context.Context, habitID uuid.UUID) error {
	_, err := q.db.Exec(ctx, deleteHabitScheduleDays, habitID)
	return err
}

const getHabitByID = `-- name: GetHabitByID :one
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
LIMIT 1
`

type GetHabitByIDParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

type GetHabitByIDRow struct {
	ID               uuid.UUID     `json:"id"`
	UserID           uuid.UUID     `json:"user_id"`
	CategoryID       uuid.NullUUID `json:"category_id"`
	Title            string        `json:"title"`
	HabitType        string        `json:"habit_type"`
	ScheduleType     string        `json:"schedule_type"`
	TargetValue      *float64      `json:"target_value"`
	Unit             *string       `json:"unit"`
	WeeklyQuota      *int32        `json:"weekly_quota"`
	StartTime        pgtype.Time   `json:"start_time"`
	EndTime          pgtype.Time   `json:"end_time"`
	Notes            *string       `json:"notes"`
	ArchivedAt       *time.Time    `json:"archived_at"`
	CreatedAt        time.Time     `json:"created_at"`
	UpdatedAt        time.Time     `json:"updated_at"`
	DeletedAt        *time.Time    `json:"deleted_at"`
	CategoryName     *string       `json:"category_name"`
	CategoryColorHex *string       `json:"category_color_hex"`
}

func (q *Queries) GetHabitByID(ctx context.Context, arg GetHabitByIDParams) (GetHabitByIDRow, error) {
	row := q.db.QueryRow(ctx, getHabitByID, arg.ID, arg.UserID)
	var i GetHabitByIDRow
	err := row.Scan(
		&i.ID, &i.UserID, &i.CategoryID, &i.Title, &i.HabitType, &i.ScheduleType,
		&i.TargetValue, &i.Unit, &i.WeeklyQuota, &i.StartTime, &i.EndTime, &i.Notes, &i.ArchivedAt, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt,
		&i.CategoryName, &i.CategoryColorHex,
	)
	return i, err
}

const getHabitLogByID = `-- name: GetHabitLogByID :one
SELECT id, habit_id, user_id, log_date, value::DOUBLE PRECISION AS value, notes, created_at, updated_at
FROM habit_logs
WHERE id = $1 AND user_id = $2
LIMIT 1
`

type GetHabitLogByIDParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) GetHabitLogByID(ctx context.Context, arg GetHabitLogByIDParams) (HabitLog, error) {
	row := q.db.QueryRow(ctx, getHabitLogByID, arg.ID, arg.UserID)
	var i HabitLog
	err := row.Scan(&i.ID, &i.HabitID, &i.UserID, &i.LogDate, &i.Value, &i.Notes, &i.CreatedAt, &i.UpdatedAt)
	return i, err
}

const getWeeklyRoutineByID = `-- name: GetWeeklyRoutineByID :one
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
LIMIT 1
`

type GetWeeklyRoutineByIDParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

type GetWeeklyRoutineByIDRow struct {
	ID               uuid.UUID     `json:"id"`
	UserID           uuid.UUID     `json:"user_id"`
	CategoryID       uuid.NullUUID `json:"category_id"`
	Title            string        `json:"title"`
	Description      *string       `json:"description"`
	DayOfWeek        string        `json:"day_of_week"`
	StartTime        pgtype.Time   `json:"start_time"`
	EndTime          pgtype.Time   `json:"end_time"`
	Location         *string       `json:"location"`
	RoutineType      string        `json:"routine_type"`
	ColorHex         string        `json:"color_hex"`
	CreatedAt        time.Time     `json:"created_at"`
	UpdatedAt        time.Time     `json:"updated_at"`
	DeletedAt        *time.Time    `json:"deleted_at"`
	CategoryName     *string       `json:"category_name"`
	CategoryColorHex *string       `json:"category_color_hex"`
}

func (q *Queries) GetWeeklyRoutineByID(ctx context.Context, arg GetWeeklyRoutineByIDParams) (GetWeeklyRoutineByIDRow, error) {
	row := q.db.QueryRow(ctx, getWeeklyRoutineByID, arg.ID, arg.UserID)
	var i GetWeeklyRoutineByIDRow
	err := row.Scan(
		&i.ID, &i.UserID, &i.CategoryID, &i.Title, &i.Description, &i.DayOfWeek,
		&i.StartTime, &i.EndTime, &i.Location, &i.RoutineType, &i.ColorHex,
		&i.CreatedAt, &i.UpdatedAt, &i.DeletedAt, &i.CategoryName, &i.CategoryColorHex,
	)
	return i, err
}

const listHabitExceptionsByHabit = `-- name: ListHabitExceptionsByHabit :many
SELECT id, habit_id, exception_date, exception_type, notes
FROM habit_schedule_exceptions
WHERE habit_id = $1
ORDER BY exception_date DESC
`

func (q *Queries) ListHabitExceptionsByHabit(ctx context.Context, habitID uuid.UUID) ([]HabitScheduleException, error) {
	rows, err := q.db.Query(ctx, listHabitExceptionsByHabit, habitID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []HabitScheduleException{}
	for rows.Next() {
		var i HabitScheduleException
		if err := rows.Scan(&i.ID, &i.HabitID, &i.ExceptionDate, &i.ExceptionType, &i.Notes); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, rows.Err()
}

const listHabitExceptionsByUser = `-- name: ListHabitExceptionsByUser :many
SELECT e.id, e.habit_id, e.exception_date, e.exception_type, e.notes
FROM habit_schedule_exceptions e
JOIN habits h ON h.id = e.habit_id
WHERE h.user_id = $1 AND h.deleted_at IS NULL
  AND ($2::DATE IS NULL OR e.exception_date >= $2::DATE)
ORDER BY e.exception_date DESC
`

type ListHabitExceptionsByUserParams struct {
	UserID   uuid.UUID   `json:"user_id"`
	FromDate pgtype.Date `json:"from_date"`
}

func (q *Queries) ListHabitExceptionsByUser(ctx context.Context, arg ListHabitExceptionsByUserParams) ([]HabitScheduleException, error) {
	rows, err := q.db.Query(ctx, listHabitExceptionsByUser, arg.UserID, arg.FromDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []HabitScheduleException{}
	for rows.Next() {
		var i HabitScheduleException
		if err := rows.Scan(&i.ID, &i.HabitID, &i.ExceptionDate, &i.ExceptionType, &i.Notes); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, rows.Err()
}

const listHabitLogsByHabit = `-- name: ListHabitLogsByHabit :many
SELECT id, habit_id, user_id, log_date, value::DOUBLE PRECISION AS value, notes, created_at, updated_at
FROM habit_logs
WHERE habit_id = $1 AND user_id = $2
  AND ($3::DATE IS NULL OR log_date >= $3::DATE)
  AND ($4::DATE IS NULL OR log_date <= $4::DATE)
ORDER BY log_date DESC, created_at DESC
`

type ListHabitLogsByHabitParams struct {
	HabitID  uuid.UUID   `json:"habit_id"`
	UserID   uuid.UUID   `json:"user_id"`
	FromDate pgtype.Date `json:"from_date"`
	ToDate   pgtype.Date `json:"to_date"`
}

func (q *Queries) ListHabitLogsByHabit(ctx context.Context, arg ListHabitLogsByHabitParams) ([]HabitLog, error) {
	rows, err := q.db.Query(ctx, listHabitLogsByHabit, arg.HabitID, arg.UserID, arg.FromDate, arg.ToDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []HabitLog{}
	for rows.Next() {
		var i HabitLog
		if err := rows.Scan(&i.ID, &i.HabitID, &i.UserID, &i.LogDate, &i.Value, &i.Notes, &i.CreatedAt, &i.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, rows.Err()
}

const listHabitLogsByUser = `-- name: ListHabitLogsByUser :many
SELECT hl.id, hl.habit_id, hl.user_id, hl.log_date, hl.value::DOUBLE PRECISION AS value, hl.notes, hl.created_at, hl.updated_at
FROM habit_logs hl
JOIN habits h ON h.id = hl.habit_id
WHERE hl.user_id = $1 AND h.deleted_at IS NULL
  AND ($2::DATE IS NULL OR hl.log_date >= $2::DATE)
ORDER BY hl.log_date DESC, hl.created_at DESC
`

type ListHabitLogsByUserParams struct {
	UserID   uuid.UUID   `json:"user_id"`
	FromDate pgtype.Date `json:"from_date"`
}

func (q *Queries) ListHabitLogsByUser(ctx context.Context, arg ListHabitLogsByUserParams) ([]HabitLog, error) {
	rows, err := q.db.Query(ctx, listHabitLogsByUser, arg.UserID, arg.FromDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []HabitLog{}
	for rows.Next() {
		var i HabitLog
		if err := rows.Scan(&i.ID, &i.HabitID, &i.UserID, &i.LogDate, &i.Value, &i.Notes, &i.CreatedAt, &i.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, rows.Err()
}

const listHabitScheduleDaysByHabit = `-- name: ListHabitScheduleDaysByHabit :many
SELECT habit_id, day_of_week, is_rest_day
FROM habit_schedule_days
WHERE habit_id = $1
ORDER BY day_of_week ASC
`

func (q *Queries) ListHabitScheduleDaysByHabit(ctx context.Context, habitID uuid.UUID) ([]HabitScheduleDay, error) {
	rows, err := q.db.Query(ctx, listHabitScheduleDaysByHabit, habitID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []HabitScheduleDay{}
	for rows.Next() {
		var i HabitScheduleDay
		if err := rows.Scan(&i.HabitID, &i.DayOfWeek, &i.IsRestDay); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, rows.Err()
}

const listHabitScheduleDaysByUser = `-- name: ListHabitScheduleDaysByUser :many
SELECT d.habit_id, d.day_of_week, d.is_rest_day
FROM habit_schedule_days d
JOIN habits h ON h.id = d.habit_id
WHERE h.user_id = $1 AND h.deleted_at IS NULL
`

func (q *Queries) ListHabitScheduleDaysByUser(ctx context.Context, userID uuid.UUID) ([]HabitScheduleDay, error) {
	rows, err := q.db.Query(ctx, listHabitScheduleDaysByUser, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []HabitScheduleDay{}
	for rows.Next() {
		var i HabitScheduleDay
		if err := rows.Scan(&i.HabitID, &i.DayOfWeek, &i.IsRestDay); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, rows.Err()
}

const listHabitsByUser = `-- name: ListHabitsByUser :many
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
ORDER BY h.created_at DESC
`

type ListHabitsByUserParams struct {
	UserID          uuid.UUID `json:"user_id"`
	IncludeArchived *bool     `json:"include_archived"`
	SearchQuery     *string   `json:"search_query"`
}

type ListHabitsByUserRow = GetHabitByIDRow

func (q *Queries) ListHabitsByUser(ctx context.Context, arg ListHabitsByUserParams) ([]ListHabitsByUserRow, error) {
	rows, err := q.db.Query(ctx, listHabitsByUser, arg.UserID, arg.IncludeArchived, arg.SearchQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ListHabitsByUserRow{}
	for rows.Next() {
		var i ListHabitsByUserRow
		if err := rows.Scan(
			&i.ID, &i.UserID, &i.CategoryID, &i.Title, &i.HabitType, &i.ScheduleType,
			&i.TargetValue, &i.Unit, &i.WeeklyQuota, &i.StartTime, &i.EndTime, &i.Notes, &i.ArchivedAt, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt,
			&i.CategoryName, &i.CategoryColorHex,
		); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, rows.Err()
}

const listWeeklyRoutinesByUser = `-- name: ListWeeklyRoutinesByUser :many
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
  wr.title ASC
`

type ListWeeklyRoutinesByUserParams struct {
	UserID      uuid.UUID `json:"user_id"`
	DayOfWeek   *string   `json:"day_of_week"`
	RoutineType *string   `json:"routine_type"`
}

type ListWeeklyRoutinesByUserRow = GetWeeklyRoutineByIDRow

func (q *Queries) ListWeeklyRoutinesByUser(ctx context.Context, arg ListWeeklyRoutinesByUserParams) ([]ListWeeklyRoutinesByUserRow, error) {
	rows, err := q.db.Query(ctx, listWeeklyRoutinesByUser, arg.UserID, arg.DayOfWeek, arg.RoutineType)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ListWeeklyRoutinesByUserRow{}
	for rows.Next() {
		var i ListWeeklyRoutinesByUserRow
		if err := rows.Scan(
			&i.ID, &i.UserID, &i.CategoryID, &i.Title, &i.Description, &i.DayOfWeek,
			&i.StartTime, &i.EndTime, &i.Location, &i.RoutineType, &i.ColorHex,
			&i.CreatedAt, &i.UpdatedAt, &i.DeletedAt, &i.CategoryName, &i.CategoryColorHex,
		); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, rows.Err()
}

const softDeleteHabit = `-- name: SoftDeleteHabit :execrows
UPDATE habits
SET deleted_at = NOW(),
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
`

type SoftDeleteHabitParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) SoftDeleteHabit(ctx context.Context, arg SoftDeleteHabitParams) (int64, error) {
	tag, err := q.db.Exec(ctx, softDeleteHabit, arg.ID, arg.UserID)
	return tag.RowsAffected(), err
}

const softDeleteWeeklyRoutine = `-- name: SoftDeleteWeeklyRoutine :execrows
UPDATE weekly_routines
SET deleted_at = NOW(),
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
`

type SoftDeleteWeeklyRoutineParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) SoftDeleteWeeklyRoutine(ctx context.Context, arg SoftDeleteWeeklyRoutineParams) (int64, error) {
	tag, err := q.db.Exec(ctx, softDeleteWeeklyRoutine, arg.ID, arg.UserID)
	return tag.RowsAffected(), err
}

const updateHabit = `-- name: UpdateHabit :one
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
RETURNING id, user_id, category_id, title, habit_type, schedule_type, target_value::DOUBLE PRECISION AS target_value, unit, weekly_quota, start_time, end_time, notes, archived_at, created_at, updated_at, deleted_at
`

type UpdateHabitParams struct {
	ID           uuid.UUID     `json:"id"`
	UserID       uuid.UUID     `json:"user_id"`
	CategoryID   uuid.NullUUID `json:"category_id"`
	Title        string        `json:"title"`
	HabitType    string        `json:"habit_type"`
	ScheduleType string        `json:"schedule_type"`
	TargetValue  *float64      `json:"target_value"`
	Unit         *string       `json:"unit"`
	WeeklyQuota  *int32        `json:"weekly_quota"`
	StartTime    pgtype.Time   `json:"start_time"`
	EndTime      pgtype.Time   `json:"end_time"`
	Notes        *string       `json:"notes"`
}

func (q *Queries) UpdateHabit(ctx context.Context, arg UpdateHabitParams) (Habit, error) {
	row := q.db.QueryRow(ctx, updateHabit,
		arg.ID, arg.UserID, arg.CategoryID, arg.Title, arg.HabitType, arg.ScheduleType,
		arg.TargetValue, arg.Unit, arg.WeeklyQuota, arg.StartTime, arg.EndTime, arg.Notes,
	)
	var i Habit
	err := row.Scan(
		&i.ID, &i.UserID, &i.CategoryID, &i.Title, &i.HabitType, &i.ScheduleType,
		&i.TargetValue, &i.Unit, &i.WeeklyQuota, &i.StartTime, &i.EndTime, &i.Notes, &i.ArchivedAt, &i.CreatedAt, &i.UpdatedAt, &i.DeletedAt,
	)
	return i, err
}

const deleteHabitLogsByHabitAndDate = `-- name: DeleteHabitLogsByHabitAndDate :exec
DELETE FROM habit_logs
WHERE habit_id = $1 AND user_id = $2 AND log_date = $3
`

type DeleteHabitLogsByHabitAndDateParams struct {
	HabitID uuid.UUID   `json:"habit_id"`
	UserID  uuid.UUID   `json:"user_id"`
	LogDate pgtype.Date `json:"log_date"`
}

func (q *Queries) DeleteHabitLogsByHabitAndDate(ctx context.Context, arg DeleteHabitLogsByHabitAndDateParams) error {
	_, err := q.db.Exec(ctx, deleteHabitLogsByHabitAndDate, arg.HabitID, arg.UserID, arg.LogDate)
	return err
}

const listHabitDailyStatesByHabit = `-- name: ListHabitDailyStatesByHabit :many
SELECT habit_id, user_id, state_date, status, updated_at
FROM habit_daily_states
WHERE habit_id = $1 AND user_id = $2
  AND ($3::DATE IS NULL OR state_date >= $3::DATE)
ORDER BY state_date DESC
`

type ListHabitDailyStatesByHabitParams struct {
	HabitID  uuid.UUID   `json:"habit_id"`
	UserID   uuid.UUID   `json:"user_id"`
	FromDate pgtype.Date `json:"from_date"`
}

func (q *Queries) ListHabitDailyStatesByHabit(ctx context.Context, arg ListHabitDailyStatesByHabitParams) ([]HabitDailyState, error) {
	rows, err := q.db.Query(ctx, listHabitDailyStatesByHabit, arg.HabitID, arg.UserID, arg.FromDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []HabitDailyState{}
	for rows.Next() {
		var i HabitDailyState
		if err := rows.Scan(&i.HabitID, &i.UserID, &i.StateDate, &i.Status, &i.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, rows.Err()
}

const listHabitDailyStatesByUser = `-- name: ListHabitDailyStatesByUser :many
SELECT habit_id, user_id, state_date, status, updated_at
FROM habit_daily_states
WHERE user_id = $1
  AND ($2::DATE IS NULL OR state_date >= $2::DATE)
ORDER BY state_date DESC
`

type ListHabitDailyStatesByUserParams struct {
	UserID   uuid.UUID   `json:"user_id"`
	FromDate pgtype.Date `json:"from_date"`
}

func (q *Queries) ListHabitDailyStatesByUser(ctx context.Context, arg ListHabitDailyStatesByUserParams) ([]HabitDailyState, error) {
	rows, err := q.db.Query(ctx, listHabitDailyStatesByUser, arg.UserID, arg.FromDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []HabitDailyState{}
	for rows.Next() {
		var i HabitDailyState
		if err := rows.Scan(&i.HabitID, &i.UserID, &i.StateDate, &i.Status, &i.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, rows.Err()
}

const upsertHabitDailyState = `-- name: UpsertHabitDailyState :one
INSERT INTO habit_daily_states (habit_id, user_id, state_date, status)
SELECT h.id, $2, $3, $4
FROM habits h
WHERE h.id = $1 AND h.user_id = $2 AND h.deleted_at IS NULL
ON CONFLICT (habit_id, state_date)
DO UPDATE SET status = EXCLUDED.status, updated_at = NOW()
RETURNING habit_id, user_id, state_date, status, updated_at
`

type UpsertHabitDailyStateParams struct {
	HabitID   uuid.UUID   `json:"habit_id"`
	UserID    uuid.UUID   `json:"user_id"`
	StateDate pgtype.Date `json:"state_date"`
	Status    string      `json:"status"`
}

func (q *Queries) UpsertHabitDailyState(ctx context.Context, arg UpsertHabitDailyStateParams) (HabitDailyState, error) {
	row := q.db.QueryRow(ctx, upsertHabitDailyState, arg.HabitID, arg.UserID, arg.StateDate, arg.Status)
	var i HabitDailyState
	err := row.Scan(&i.HabitID, &i.UserID, &i.StateDate, &i.Status, &i.UpdatedAt)
	return i, err
}

const deleteHabitDailyState = `-- name: DeleteHabitDailyState :exec
DELETE FROM habit_daily_states
WHERE habit_id = $1 AND user_id = $2 AND state_date = $3
`

type DeleteHabitDailyStateParams struct {
	HabitID   uuid.UUID   `json:"habit_id"`
	UserID    uuid.UUID   `json:"user_id"`
	StateDate pgtype.Date `json:"state_date"`
}

func (q *Queries) DeleteHabitDailyState(ctx context.Context, arg DeleteHabitDailyStateParams) error {
	_, err := q.db.Exec(ctx, deleteHabitDailyState, arg.HabitID, arg.UserID, arg.StateDate)
	return err
}

type LinkedHabitTaskRow struct {
	ID      uuid.UUID   `json:"id"`
	Title   string      `json:"title"`
	Status  string      `json:"status"`
	DueDate pgtype.Date `json:"due_date"`
	DueAt   *time.Time  `json:"due_at"`
}

const listLinkedTasksByHabit = `-- name: ListLinkedTasksByHabit :many
SELECT id, title, status, due_date, due_at
FROM tasks
WHERE habit_id = $1 AND user_id = $2 AND deleted_at IS NULL AND archived_at IS NULL
ORDER BY created_at DESC
`

type ListLinkedTasksByHabitParams struct {
	HabitID uuid.UUID `json:"habit_id"`
	UserID  uuid.UUID `json:"user_id"`
}

func (q *Queries) ListLinkedTasksByHabit(ctx context.Context, arg ListLinkedTasksByHabitParams) ([]LinkedHabitTaskRow, error) {
	rows, err := q.db.Query(ctx, listLinkedTasksByHabit, arg.HabitID, arg.UserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []LinkedHabitTaskRow{}
	for rows.Next() {
		var i LinkedHabitTaskRow
		if err := rows.Scan(&i.ID, &i.Title, &i.Status, &i.DueDate, &i.DueAt); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, rows.Err()
}

const setTaskHabitLink = `-- name: SetTaskHabitLink :execrows
UPDATE tasks
SET habit_id = $3,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
`

type SetTaskHabitLinkParams struct {
	ID      uuid.UUID     `json:"id"`
	UserID  uuid.UUID     `json:"user_id"`
	HabitID uuid.NullUUID `json:"habit_id"`
}

func (q *Queries) SetTaskHabitLink(ctx context.Context, arg SetTaskHabitLinkParams) (int64, error) {
	tag, err := q.db.Exec(ctx, setTaskHabitLink, arg.ID, arg.UserID, arg.HabitID)
	return tag.RowsAffected(), err
}

const clearHabitTaskLinks = `-- name: ClearHabitTaskLinks :exec
UPDATE tasks
SET habit_id = NULL,
    updated_at = NOW()
WHERE habit_id = $1 AND user_id = $2 AND deleted_at IS NULL
`

type ClearHabitTaskLinksParams struct {
	HabitID uuid.UUID `json:"habit_id"`
	UserID  uuid.UUID `json:"user_id"`
}

func (q *Queries) ClearHabitTaskLinks(ctx context.Context, arg ClearHabitTaskLinksParams) error {
	_, err := q.db.Exec(ctx, clearHabitTaskLinks, arg.HabitID, arg.UserID)
	return err
}

const updateWeeklyRoutine = `-- name: UpdateWeeklyRoutine :one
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
RETURNING id, user_id, category_id, title, description, day_of_week, start_time, end_time, location, routine_type, color_hex, created_at, updated_at, deleted_at
`

type UpdateWeeklyRoutineParams struct {
	ID          uuid.UUID     `json:"id"`
	UserID      uuid.UUID     `json:"user_id"`
	CategoryID  uuid.NullUUID `json:"category_id"`
	Title       string        `json:"title"`
	Description *string       `json:"description"`
	DayOfWeek   string        `json:"day_of_week"`
	StartTime   pgtype.Time   `json:"start_time"`
	EndTime     pgtype.Time   `json:"end_time"`
	Location    *string       `json:"location"`
	RoutineType string        `json:"routine_type"`
	ColorHex    string        `json:"color_hex"`
}

func (q *Queries) UpdateWeeklyRoutine(ctx context.Context, arg UpdateWeeklyRoutineParams) (WeeklyRoutine, error) {
	row := q.db.QueryRow(ctx, updateWeeklyRoutine,
		arg.ID, arg.UserID, arg.CategoryID, arg.Title, arg.Description, arg.DayOfWeek,
		arg.StartTime, arg.EndTime, arg.Location, arg.RoutineType, arg.ColorHex,
	)
	var i WeeklyRoutine
	err := row.Scan(
		&i.ID, &i.UserID, &i.CategoryID, &i.Title, &i.Description, &i.DayOfWeek,
		&i.StartTime, &i.EndTime, &i.Location, &i.RoutineType, &i.ColorHex,
		&i.CreatedAt, &i.UpdatedAt, &i.DeletedAt,
	)
	return i, err
}

const upsertHabitException = `-- name: UpsertHabitException :one
INSERT INTO habit_schedule_exceptions (id, habit_id, exception_date, exception_type, notes)
SELECT $1, h.id, $3, $4, $5
FROM habits h
WHERE h.id = $2 AND h.user_id = $6 AND h.deleted_at IS NULL
ON CONFLICT (habit_id, exception_date)
DO UPDATE SET exception_type = EXCLUDED.exception_type, notes = EXCLUDED.notes
RETURNING id, habit_id, exception_date, exception_type, notes
`

type UpsertHabitExceptionParams struct {
	ID            uuid.UUID   `json:"id"`
	HabitID       uuid.UUID   `json:"habit_id"`
	ExceptionDate pgtype.Date `json:"exception_date"`
	ExceptionType string      `json:"exception_type"`
	Notes         *string     `json:"notes"`
	UserID        uuid.UUID   `json:"user_id"`
}

func (q *Queries) UpsertHabitException(ctx context.Context, arg UpsertHabitExceptionParams) (HabitScheduleException, error) {
	row := q.db.QueryRow(ctx, upsertHabitException, arg.ID, arg.HabitID, arg.ExceptionDate, arg.ExceptionType, arg.Notes, arg.UserID)
	var i HabitScheduleException
	err := row.Scan(&i.ID, &i.HabitID, &i.ExceptionDate, &i.ExceptionType, &i.Notes)
	return i, err
}

const upsertHabitScheduleDay = `-- name: UpsertHabitScheduleDay :exec
INSERT INTO habit_schedule_days (habit_id, day_of_week, is_rest_day)
VALUES ($1, $2, $3)
ON CONFLICT (habit_id, day_of_week)
DO UPDATE SET is_rest_day = EXCLUDED.is_rest_day
`

type UpsertHabitScheduleDayParams struct {
	HabitID   uuid.UUID `json:"habit_id"`
	DayOfWeek string    `json:"day_of_week"`
	IsRestDay bool      `json:"is_rest_day"`
}

func (q *Queries) UpsertHabitScheduleDay(ctx context.Context, arg UpsertHabitScheduleDayParams) error {
	_, err := q.db.Exec(ctx, upsertHabitScheduleDay, arg.HabitID, arg.DayOfWeek, arg.IsRestDay)
	return err
}

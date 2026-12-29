package sqlc

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type ScheduledReminderRef struct {
	ID          uuid.UUID `json:"id"`
	AsynqTaskID *string   `json:"asynq_task_id"`
}

const createReminder = `-- name: CreateReminder :one
INSERT INTO reminders (
    user_id,
    task_id,
    exam_id,
    org_agenda_id,
    personal_event_id,
    title,
    message,
    remind_at,
    offset_minutes,
    status,
    asynq_task_id
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, 'scheduled', $10
)
RETURNING id, user_id, task_id, exam_id, org_agenda_id, personal_event_id, title, message, remind_at, offset_minutes, status, asynq_task_id, sent_at, created_at, updated_at, deleted_at
`

type CreateReminderParams struct {
	UserID          uuid.UUID     `json:"user_id"`
	TaskID          uuid.NullUUID `json:"task_id"`
	ExamID          uuid.NullUUID `json:"exam_id"`
	OrgAgendaID     uuid.NullUUID `json:"org_agenda_id"`
	PersonalEventID uuid.NullUUID `json:"personal_event_id"`
	Title           string        `json:"title"`
	Message         *string       `json:"message"`
	RemindAt        time.Time     `json:"remind_at"`
	OffsetMinutes   *int32        `json:"offset_minutes"`
	AsynqTaskID     *string       `json:"asynq_task_id"`
}

func scanReminder(row interface {
	Scan(dest ...any) error
}) (Reminder, error) {
	var i Reminder
	err := row.Scan(
		&i.ID,
		&i.UserID,
		&i.TaskID,
		&i.ExamID,
		&i.OrgAgendaID,
		&i.PersonalEventID,
		&i.Title,
		&i.Message,
		&i.RemindAt,
		&i.OffsetMinutes,
		&i.Status,
		&i.AsynqTaskID,
		&i.SentAt,
		&i.CreatedAt,
		&i.UpdatedAt,
		&i.DeletedAt,
	)
	return i, err
}

func (q *Queries) CreateReminder(ctx context.Context, arg CreateReminderParams) (Reminder, error) {
	row := q.db.QueryRow(ctx, createReminder,
		arg.UserID,
		arg.TaskID,
		arg.ExamID,
		arg.OrgAgendaID,
		arg.PersonalEventID,
		arg.Title,
		arg.Message,
		arg.RemindAt,
		arg.OffsetMinutes,
		arg.AsynqTaskID,
	)
	return scanReminder(row)
}

const getReminderByID = `-- name: GetReminderByID :one
SELECT id, user_id, task_id, exam_id, org_agenda_id, personal_event_id, title, message, remind_at, offset_minutes, status, asynq_task_id, sent_at, created_at, updated_at, deleted_at
FROM reminders
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
`

type GetReminderByIDParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) GetReminderByID(ctx context.Context, arg GetReminderByIDParams) (Reminder, error) {
	row := q.db.QueryRow(ctx, getReminderByID, arg.ID, arg.UserID)
	return scanReminder(row)
}

const getReminderByIDForDispatch = `-- name: GetReminderByIDForDispatch :one
SELECT id, user_id, task_id, exam_id, org_agenda_id, personal_event_id, title, message, remind_at, offset_minutes, status, asynq_task_id, sent_at, created_at, updated_at, deleted_at
FROM reminders
WHERE id = $1 AND deleted_at IS NULL
`

func (q *Queries) GetReminderByIDForDispatch(ctx context.Context, id uuid.UUID) (Reminder, error) {
	row := q.db.QueryRow(ctx, getReminderByIDForDispatch, id)
	return scanReminder(row)
}

const listRemindersByUser = `-- name: ListRemindersByUser :many
SELECT id, user_id, task_id, exam_id, org_agenda_id, personal_event_id, title, message, remind_at, offset_minutes, status, asynq_task_id, sent_at, created_at, updated_at, deleted_at
FROM reminders
WHERE user_id = $1
  AND deleted_at IS NULL
  AND ($4::varchar IS NULL OR status = $4::varchar)
  AND ($5::uuid IS NULL OR task_id = $5::uuid)
  AND ($6::uuid IS NULL OR exam_id = $6::uuid)
  AND ($7::uuid IS NULL OR org_agenda_id = $7::uuid)
  AND ($8::uuid IS NULL OR personal_event_id = $8::uuid)
ORDER BY remind_at ASC, created_at DESC
LIMIT $2 OFFSET $3
`

type ListRemindersByUserParams struct {
	UserID          uuid.UUID     `json:"user_id"`
	Limit           int32         `json:"limit"`
	Offset          int32         `json:"offset"`
	Status          *string       `json:"status"`
	TaskID          uuid.NullUUID `json:"task_id"`
	ExamID          uuid.NullUUID `json:"exam_id"`
	OrgAgendaID     uuid.NullUUID `json:"org_agenda_id"`
	PersonalEventID uuid.NullUUID `json:"personal_event_id"`
}

func (q *Queries) ListRemindersByUser(ctx context.Context, arg ListRemindersByUserParams) ([]Reminder, error) {
	rows, err := q.db.Query(ctx, listRemindersByUser,
		arg.UserID,
		arg.Limit,
		arg.Offset,
		arg.Status,
		arg.TaskID,
		arg.ExamID,
		arg.OrgAgendaID,
		arg.PersonalEventID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Reminder{}
	for rows.Next() {
		item, err := scanReminder(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

const countRemindersByUser = `-- name: CountRemindersByUser :one
SELECT COUNT(*)::bigint AS total
FROM reminders
WHERE user_id = $1
  AND deleted_at IS NULL
  AND ($2::varchar IS NULL OR status = $2::varchar)
  AND ($3::uuid IS NULL OR task_id = $3::uuid)
  AND ($4::uuid IS NULL OR exam_id = $4::uuid)
  AND ($5::uuid IS NULL OR org_agenda_id = $5::uuid)
  AND ($6::uuid IS NULL OR personal_event_id = $6::uuid)
`

type CountRemindersByUserParams struct {
	UserID          uuid.UUID     `json:"user_id"`
	Status          *string       `json:"status"`
	TaskID          uuid.NullUUID `json:"task_id"`
	ExamID          uuid.NullUUID `json:"exam_id"`
	OrgAgendaID     uuid.NullUUID `json:"org_agenda_id"`
	PersonalEventID uuid.NullUUID `json:"personal_event_id"`
}

func (q *Queries) CountRemindersByUser(ctx context.Context, arg CountRemindersByUserParams) (int64, error) {
	row := q.db.QueryRow(ctx, countRemindersByUser,
		arg.UserID,
		arg.Status,
		arg.TaskID,
		arg.ExamID,
		arg.OrgAgendaID,
		arg.PersonalEventID,
	)
	var total int64
	err := row.Scan(&total)
	return total, err
}

const updateReminder = `-- name: UpdateReminder :one
UPDATE reminders
SET title = $3,
    message = $4,
    remind_at = $5,
    offset_minutes = $6,
    status = $7,
    asynq_task_id = $8,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
RETURNING id, user_id, task_id, exam_id, org_agenda_id, personal_event_id, title, message, remind_at, offset_minutes, status, asynq_task_id, sent_at, created_at, updated_at, deleted_at
`

type UpdateReminderParams struct {
	ID            uuid.UUID `json:"id"`
	UserID        uuid.UUID `json:"user_id"`
	Title         string    `json:"title"`
	Message       *string   `json:"message"`
	RemindAt      time.Time `json:"remind_at"`
	OffsetMinutes *int32    `json:"offset_minutes"`
	Status        string    `json:"status"`
	AsynqTaskID   *string   `json:"asynq_task_id"`
}

func (q *Queries) UpdateReminder(ctx context.Context, arg UpdateReminderParams) (Reminder, error) {
	row := q.db.QueryRow(ctx, updateReminder,
		arg.ID,
		arg.UserID,
		arg.Title,
		arg.Message,
		arg.RemindAt,
		arg.OffsetMinutes,
		arg.Status,
		arg.AsynqTaskID,
	)
	return scanReminder(row)
}

const updateReminderAsynqTaskID = `-- name: UpdateReminderAsynqTaskID :exec
UPDATE reminders
SET asynq_task_id = $3,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
`

type UpdateReminderAsynqTaskIDParams struct {
	ID          uuid.UUID `json:"id"`
	UserID      uuid.UUID `json:"user_id"`
	AsynqTaskID *string   `json:"asynq_task_id"`
}

func (q *Queries) UpdateReminderAsynqTaskID(ctx context.Context, arg UpdateReminderAsynqTaskIDParams) error {
	_, err := q.db.Exec(ctx, updateReminderAsynqTaskID, arg.ID, arg.UserID, arg.AsynqTaskID)
	return err
}

const markReminderSent = `-- name: MarkReminderSent :execrows
UPDATE reminders
SET status = 'sent',
    sent_at = NOW(),
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND status = 'scheduled' AND deleted_at IS NULL
`

type MarkReminderSentParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) MarkReminderSent(ctx context.Context, arg MarkReminderSentParams) (int64, error) {
	res, err := q.db.Exec(ctx, markReminderSent, arg.ID, arg.UserID)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected(), nil
}

const markReminderCancelled = `-- name: MarkReminderCancelled :execrows
UPDATE reminders
SET status = 'cancelled',
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND status = 'scheduled' AND deleted_at IS NULL
`

type MarkReminderCancelledParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) MarkReminderCancelled(ctx context.Context, arg MarkReminderCancelledParams) (int64, error) {
	res, err := q.db.Exec(ctx, markReminderCancelled, arg.ID, arg.UserID)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected(), nil
}

const markReminderFailed = `-- name: MarkReminderFailed :exec
UPDATE reminders
SET status = 'failed',
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND status = 'scheduled' AND deleted_at IS NULL
`

type MarkReminderFailedParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) MarkReminderFailed(ctx context.Context, arg MarkReminderFailedParams) error {
	_, err := q.db.Exec(ctx, markReminderFailed, arg.ID, arg.UserID)
	return err
}

const softDeleteReminder = `-- name: SoftDeleteReminder :execrows
UPDATE reminders
SET status = CASE WHEN status = 'scheduled' THEN 'cancelled' ELSE status END,
    deleted_at = NOW(),
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
`

type SoftDeleteReminderParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) SoftDeleteReminder(ctx context.Context, arg SoftDeleteReminderParams) (int64, error) {
	res, err := q.db.Exec(ctx, softDeleteReminder, arg.ID, arg.UserID)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected(), nil
}

func scanScheduledReminderRefs(rows interface {
	Next() bool
	Scan(dest ...any) error
	Err() error
	Close()
}) ([]ScheduledReminderRef, error) {
	defer rows.Close()
	items := []ScheduledReminderRef{}
	for rows.Next() {
		var i ScheduledReminderRef
		if err := rows.Scan(&i.ID, &i.AsynqTaskID); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

const listScheduledRemindersByTask = `-- name: ListScheduledRemindersByTask :many
SELECT id, asynq_task_id FROM reminders
WHERE task_id = $1 AND user_id = $2 AND status = 'scheduled' AND deleted_at IS NULL
`

type ListScheduledRemindersByTaskParams struct {
	TaskID uuid.UUID `json:"task_id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) ListScheduledRemindersByTask(ctx context.Context, arg ListScheduledRemindersByTaskParams) ([]ScheduledReminderRef, error) {
	rows, err := q.db.Query(ctx, listScheduledRemindersByTask, arg.TaskID, arg.UserID)
	if err != nil {
		return nil, err
	}
	return scanScheduledReminderRefs(rows)
}

const cancelScheduledRemindersByTask = `-- name: CancelScheduledRemindersByTask :execrows
UPDATE reminders
SET status = 'cancelled',
    updated_at = NOW()
WHERE task_id = $1 AND user_id = $2 AND status = 'scheduled' AND deleted_at IS NULL
`

type CancelScheduledRemindersByTaskParams struct {
	TaskID uuid.UUID `json:"task_id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) CancelScheduledRemindersByTask(ctx context.Context, arg CancelScheduledRemindersByTaskParams) (int64, error) {
	res, err := q.db.Exec(ctx, cancelScheduledRemindersByTask, arg.TaskID, arg.UserID)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected(), nil
}

const listScheduledRemindersByExam = `-- name: ListScheduledRemindersByExam :many
SELECT id, asynq_task_id FROM reminders
WHERE exam_id = $1 AND user_id = $2 AND status = 'scheduled' AND deleted_at IS NULL
`

type ListScheduledRemindersByExamParams struct {
	ExamID uuid.UUID `json:"exam_id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) ListScheduledRemindersByExam(ctx context.Context, arg ListScheduledRemindersByExamParams) ([]ScheduledReminderRef, error) {
	rows, err := q.db.Query(ctx, listScheduledRemindersByExam, arg.ExamID, arg.UserID)
	if err != nil {
		return nil, err
	}
	return scanScheduledReminderRefs(rows)
}

const cancelScheduledRemindersByExam = `-- name: CancelScheduledRemindersByExam :execrows
UPDATE reminders
SET status = 'cancelled',
    updated_at = NOW()
WHERE exam_id = $1 AND user_id = $2 AND status = 'scheduled' AND deleted_at IS NULL
`

type CancelScheduledRemindersByExamParams struct {
	ExamID uuid.UUID `json:"exam_id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) CancelScheduledRemindersByExam(ctx context.Context, arg CancelScheduledRemindersByExamParams) (int64, error) {
	res, err := q.db.Exec(ctx, cancelScheduledRemindersByExam, arg.ExamID, arg.UserID)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected(), nil
}

const listScheduledRemindersByCourse = `-- name: ListScheduledRemindersByCourse :many
SELECT r.id, r.asynq_task_id FROM reminders r
JOIN course_exams ce ON ce.id = r.exam_id
WHERE ce.course_id = $1 AND r.user_id = $2 AND r.status = 'scheduled' AND r.deleted_at IS NULL
`

type ListScheduledRemindersByCourseParams struct {
	CourseID uuid.UUID `json:"course_id"`
	UserID   uuid.UUID `json:"user_id"`
}

func (q *Queries) ListScheduledRemindersByCourse(ctx context.Context, arg ListScheduledRemindersByCourseParams) ([]ScheduledReminderRef, error) {
	rows, err := q.db.Query(ctx, listScheduledRemindersByCourse, arg.CourseID, arg.UserID)
	if err != nil {
		return nil, err
	}
	return scanScheduledReminderRefs(rows)
}

const cancelScheduledRemindersByCourse = `-- name: CancelScheduledRemindersByCourse :execrows
UPDATE reminders r
SET status = 'cancelled',
    updated_at = NOW()
FROM course_exams ce
WHERE r.exam_id = ce.id AND ce.course_id = $1 AND r.user_id = $2 AND r.status = 'scheduled' AND r.deleted_at IS NULL
`

type CancelScheduledRemindersByCourseParams struct {
	CourseID uuid.UUID `json:"course_id"`
	UserID   uuid.UUID `json:"user_id"`
}

func (q *Queries) CancelScheduledRemindersByCourse(ctx context.Context, arg CancelScheduledRemindersByCourseParams) (int64, error) {
	res, err := q.db.Exec(ctx, cancelScheduledRemindersByCourse, arg.CourseID, arg.UserID)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected(), nil
}

const listScheduledRemindersByOrgAgenda = `-- name: ListScheduledRemindersByOrgAgenda :many
SELECT id, asynq_task_id FROM reminders
WHERE org_agenda_id = $1 AND user_id = $2 AND status = 'scheduled' AND deleted_at IS NULL
`

type ListScheduledRemindersByOrgAgendaParams struct {
	OrgAgendaID uuid.UUID `json:"org_agenda_id"`
	UserID      uuid.UUID `json:"user_id"`
}

func (q *Queries) ListScheduledRemindersByOrgAgenda(ctx context.Context, arg ListScheduledRemindersByOrgAgendaParams) ([]ScheduledReminderRef, error) {
	rows, err := q.db.Query(ctx, listScheduledRemindersByOrgAgenda, arg.OrgAgendaID, arg.UserID)
	if err != nil {
		return nil, err
	}
	return scanScheduledReminderRefs(rows)
}

const cancelScheduledRemindersByOrgAgenda = `-- name: CancelScheduledRemindersByOrgAgenda :execrows
UPDATE reminders
SET status = 'cancelled',
    updated_at = NOW()
WHERE org_agenda_id = $1 AND user_id = $2 AND status = 'scheduled' AND deleted_at IS NULL
`

type CancelScheduledRemindersByOrgAgendaParams struct {
	OrgAgendaID uuid.UUID `json:"org_agenda_id"`
	UserID      uuid.UUID `json:"user_id"`
}

func (q *Queries) CancelScheduledRemindersByOrgAgenda(ctx context.Context, arg CancelScheduledRemindersByOrgAgendaParams) (int64, error) {
	res, err := q.db.Exec(ctx, cancelScheduledRemindersByOrgAgenda, arg.OrgAgendaID, arg.UserID)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected(), nil
}

const listScheduledRemindersByOrg = `-- name: ListScheduledRemindersByOrg :many
SELECT r.id, r.asynq_task_id FROM reminders r
JOIN org_agendas oa ON oa.id = r.org_agenda_id
WHERE oa.org_id = $1 AND r.user_id = $2 AND r.status = 'scheduled' AND r.deleted_at IS NULL
`

type ListScheduledRemindersByOrgParams struct {
	OrgID  uuid.UUID `json:"org_id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) ListScheduledRemindersByOrg(ctx context.Context, arg ListScheduledRemindersByOrgParams) ([]ScheduledReminderRef, error) {
	rows, err := q.db.Query(ctx, listScheduledRemindersByOrg, arg.OrgID, arg.UserID)
	if err != nil {
		return nil, err
	}
	return scanScheduledReminderRefs(rows)
}

const cancelScheduledRemindersByOrg = `-- name: CancelScheduledRemindersByOrg :execrows
UPDATE reminders r
SET status = 'cancelled',
    updated_at = NOW()
FROM org_agendas oa
WHERE r.org_agenda_id = oa.id AND oa.org_id = $1 AND r.user_id = $2 AND r.status = 'scheduled' AND r.deleted_at IS NULL
`

type CancelScheduledRemindersByOrgParams struct {
	OrgID  uuid.UUID `json:"org_id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) CancelScheduledRemindersByOrg(ctx context.Context, arg CancelScheduledRemindersByOrgParams) (int64, error) {
	res, err := q.db.Exec(ctx, cancelScheduledRemindersByOrg, arg.OrgID, arg.UserID)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected(), nil
}

const listScheduledRemindersByPersonalEvent = `-- name: ListScheduledRemindersByPersonalEvent :many
SELECT id, asynq_task_id FROM reminders
WHERE personal_event_id = $1 AND user_id = $2 AND status = 'scheduled' AND deleted_at IS NULL
`

type ListScheduledRemindersByPersonalEventParams struct {
	PersonalEventID uuid.UUID `json:"personal_event_id"`
	UserID          uuid.UUID `json:"user_id"`
}

func (q *Queries) ListScheduledRemindersByPersonalEvent(ctx context.Context, arg ListScheduledRemindersByPersonalEventParams) ([]ScheduledReminderRef, error) {
	rows, err := q.db.Query(ctx, listScheduledRemindersByPersonalEvent, arg.PersonalEventID, arg.UserID)
	if err != nil {
		return nil, err
	}
	return scanScheduledReminderRefs(rows)
}

const cancelScheduledRemindersByPersonalEvent = `-- name: CancelScheduledRemindersByPersonalEvent :execrows
UPDATE reminders
SET status = 'cancelled',
    updated_at = NOW()
WHERE personal_event_id = $1 AND user_id = $2 AND status = 'scheduled' AND deleted_at IS NULL
`

type CancelScheduledRemindersByPersonalEventParams struct {
	PersonalEventID uuid.UUID `json:"personal_event_id"`
	UserID          uuid.UUID `json:"user_id"`
}

func (q *Queries) CancelScheduledRemindersByPersonalEvent(ctx context.Context, arg CancelScheduledRemindersByPersonalEventParams) (int64, error) {
	res, err := q.db.Exec(ctx, cancelScheduledRemindersByPersonalEvent, arg.PersonalEventID, arg.UserID)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected(), nil
}

const createNotificationIdempotent = `-- name: CreateNotificationIdempotent :one
INSERT INTO notifications (
    user_id,
    reminder_id,
    source_type,
    source_id,
    title,
    body,
    action_url
) VALUES (
    $1, $2, $3, $4, $5, $6, $7
)
ON CONFLICT (reminder_id) WHERE reminder_id IS NOT NULL AND deleted_at IS NULL
DO NOTHING
RETURNING id, user_id, reminder_id, source_type, source_id, title, body, action_url, is_read, read_at, created_at, deleted_at
`

type CreateNotificationIdempotentParams struct {
	UserID     uuid.UUID     `json:"user_id"`
	ReminderID uuid.NullUUID `json:"reminder_id"`
	SourceType string        `json:"source_type"`
	SourceID   uuid.NullUUID `json:"source_id"`
	Title      string        `json:"title"`
	Body       string        `json:"body"`
	ActionURL  *string       `json:"action_url"`
}

func scanNotification(row interface {
	Scan(dest ...any) error
}) (Notification, error) {
	var i Notification
	err := row.Scan(
		&i.ID,
		&i.UserID,
		&i.ReminderID,
		&i.SourceType,
		&i.SourceID,
		&i.Title,
		&i.Body,
		&i.ActionURL,
		&i.IsRead,
		&i.ReadAt,
		&i.CreatedAt,
		&i.DeletedAt,
	)
	return i, err
}

func (q *Queries) CreateNotificationIdempotent(ctx context.Context, arg CreateNotificationIdempotentParams) (Notification, error) {
	row := q.db.QueryRow(ctx, createNotificationIdempotent,
		arg.UserID,
		arg.ReminderID,
		arg.SourceType,
		arg.SourceID,
		arg.Title,
		arg.Body,
		arg.ActionURL,
	)
	return scanNotification(row)
}

const listNotificationsByUser = `-- name: ListNotificationsByUser :many
SELECT id, user_id, reminder_id, source_type, source_id, title, body, action_url, is_read, read_at, created_at, deleted_at
FROM notifications
WHERE user_id = $1
  AND deleted_at IS NULL
  AND ($4::boolean IS NULL OR ($4::boolean = TRUE AND is_read = FALSE))
ORDER BY created_at DESC
LIMIT $2 OFFSET $3
`

type ListNotificationsByUserParams struct {
	UserID     uuid.UUID `json:"user_id"`
	Limit      int32     `json:"limit"`
	Offset     int32     `json:"offset"`
	UnreadOnly *bool     `json:"unread_only"`
}

func (q *Queries) ListNotificationsByUser(ctx context.Context, arg ListNotificationsByUserParams) ([]Notification, error) {
	rows, err := q.db.Query(ctx, listNotificationsByUser,
		arg.UserID,
		arg.Limit,
		arg.Offset,
		arg.UnreadOnly,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Notification{}
	for rows.Next() {
		item, err := scanNotification(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

const countNotificationsByUser = `-- name: CountNotificationsByUser :one
SELECT COUNT(*)::bigint AS total
FROM notifications
WHERE user_id = $1
  AND deleted_at IS NULL
  AND ($2::boolean IS NULL OR ($2::boolean = TRUE AND is_read = FALSE))
`

type CountNotificationsByUserParams struct {
	UserID     uuid.UUID `json:"user_id"`
	UnreadOnly *bool     `json:"unread_only"`
}

func (q *Queries) CountNotificationsByUser(ctx context.Context, arg CountNotificationsByUserParams) (int64, error) {
	row := q.db.QueryRow(ctx, countNotificationsByUser, arg.UserID, arg.UnreadOnly)
	var total int64
	err := row.Scan(&total)
	return total, err
}

const countUnreadNotificationsByUser = `-- name: CountUnreadNotificationsByUser :one
SELECT COUNT(*)::bigint AS unread_count
FROM notifications
WHERE user_id = $1 AND is_read = FALSE AND deleted_at IS NULL
`

func (q *Queries) CountUnreadNotificationsByUser(ctx context.Context, userID uuid.UUID) (int64, error) {
	row := q.db.QueryRow(ctx, countUnreadNotificationsByUser, userID)
	var count int64
	err := row.Scan(&count)
	return count, err
}

const markNotificationRead = `-- name: MarkNotificationRead :one
UPDATE notifications
SET is_read = TRUE,
    read_at = COALESCE(read_at, NOW())
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
RETURNING id, user_id, reminder_id, source_type, source_id, title, body, action_url, is_read, read_at, created_at, deleted_at
`

type MarkNotificationReadParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) MarkNotificationRead(ctx context.Context, arg MarkNotificationReadParams) (Notification, error) {
	row := q.db.QueryRow(ctx, markNotificationRead, arg.ID, arg.UserID)
	return scanNotification(row)
}

const markAllNotificationsRead = `-- name: MarkAllNotificationsRead :execrows
UPDATE notifications
SET is_read = TRUE,
    read_at = COALESCE(read_at, NOW())
WHERE user_id = $1 AND is_read = FALSE AND deleted_at IS NULL
`

func (q *Queries) MarkAllNotificationsRead(ctx context.Context, userID uuid.UUID) (int64, error) {
	res, err := q.db.Exec(ctx, markAllNotificationsRead, userID)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected(), nil
}

const softDeleteNotification = `-- name: SoftDeleteNotification :execrows
UPDATE notifications
SET deleted_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
`

type SoftDeleteNotificationParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) SoftDeleteNotification(ctx context.Context, arg SoftDeleteNotificationParams) (int64, error) {
	res, err := q.db.Exec(ctx, softDeleteNotification, arg.ID, arg.UserID)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected(), nil
}

const getUserReminderPreferences = `-- name: GetUserReminderPreferences :one
SELECT user_id, in_app_enabled, default_offset_minutes, remind_tasks, remind_exams, remind_org_agendas, remind_personal_events, updated_at
FROM user_reminder_preferences
WHERE user_id = $1
`

func scanUserReminderPreference(row interface {
	Scan(dest ...any) error
}) (UserReminderPreference, error) {
	var i UserReminderPreference
	err := row.Scan(
		&i.UserID,
		&i.InAppEnabled,
		&i.DefaultOffsetMinutes,
		&i.RemindTasks,
		&i.RemindExams,
		&i.RemindOrgAgendas,
		&i.RemindPersonalEvents,
		&i.UpdatedAt,
	)
	return i, err
}

func (q *Queries) GetUserReminderPreferences(ctx context.Context, userID uuid.UUID) (UserReminderPreference, error) {
	row := q.db.QueryRow(ctx, getUserReminderPreferences, userID)
	return scanUserReminderPreference(row)
}

const ensureUserReminderPreferences = `-- name: EnsureUserReminderPreferences :one
INSERT INTO user_reminder_preferences (user_id)
VALUES ($1)
ON CONFLICT (user_id) DO UPDATE SET user_id = EXCLUDED.user_id
RETURNING user_id, in_app_enabled, default_offset_minutes, remind_tasks, remind_exams, remind_org_agendas, remind_personal_events, updated_at
`

func (q *Queries) EnsureUserReminderPreferences(ctx context.Context, userID uuid.UUID) (UserReminderPreference, error) {
	row := q.db.QueryRow(ctx, ensureUserReminderPreferences, userID)
	return scanUserReminderPreference(row)
}

const updateUserReminderPreferences = `-- name: UpdateUserReminderPreferences :one
INSERT INTO user_reminder_preferences (
    user_id,
    in_app_enabled,
    default_offset_minutes,
    remind_tasks,
    remind_exams,
    remind_org_agendas,
    remind_personal_events,
    updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, NOW()
)
ON CONFLICT (user_id) DO UPDATE SET
    in_app_enabled = EXCLUDED.in_app_enabled,
    default_offset_minutes = EXCLUDED.default_offset_minutes,
    remind_tasks = EXCLUDED.remind_tasks,
    remind_exams = EXCLUDED.remind_exams,
    remind_org_agendas = EXCLUDED.remind_org_agendas,
    remind_personal_events = EXCLUDED.remind_personal_events,
    updated_at = NOW()
RETURNING user_id, in_app_enabled, default_offset_minutes, remind_tasks, remind_exams, remind_org_agendas, remind_personal_events, updated_at
`

type UpdateUserReminderPreferencesParams struct {
	UserID               uuid.UUID `json:"user_id"`
	InAppEnabled         bool      `json:"in_app_enabled"`
	DefaultOffsetMinutes int32     `json:"default_offset_minutes"`
	RemindTasks          bool      `json:"remind_tasks"`
	RemindExams          bool      `json:"remind_exams"`
	RemindOrgAgendas     bool      `json:"remind_org_agendas"`
	RemindPersonalEvents bool      `json:"remind_personal_events"`
}

func (q *Queries) UpdateUserReminderPreferences(ctx context.Context, arg UpdateUserReminderPreferencesParams) (UserReminderPreference, error) {
	row := q.db.QueryRow(ctx, updateUserReminderPreferences,
		arg.UserID,
		arg.InAppEnabled,
		arg.DefaultOffsetMinutes,
		arg.RemindTasks,
		arg.RemindExams,
		arg.RemindOrgAgendas,
		arg.RemindPersonalEvents,
	)
	return scanUserReminderPreference(row)
}

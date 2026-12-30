package tasks

import (
	"bytes"
	"encoding/json"
	"fmt"
	"time"

	"github.com/firdyridho/pleriva/backend/internal/db/sqlc"
	"github.com/firdyridho/pleriva/backend/internal/modules/recurrence"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// Optional preserves distinction between an omitted JSON key and an explicit null value in PATCH requests.
type Optional[T any] struct {
	Set   bool
	Value *T
}

func (o *Optional[T]) UnmarshalJSON(data []byte) error {
	o.Set = true
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		o.Value = nil
		return nil
	}
	var v T
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	o.Value = &v
	return nil
}

type TaskDTO struct {
	ID                 uuid.UUID  `json:"id"`
	CategoryID         *uuid.UUID `json:"category_id"`
	CategoryName       *string    `json:"category_name"`
	CategoryColorHex   *string    `json:"category_color_hex"`
	CourseID           *uuid.UUID `json:"course_id"`
	CourseTitle        *string    `json:"course_title"`
	CourseLecturer     *string    `json:"course_lecturer"`
	CourseClassCode    *string    `json:"course_class_code"`
	OrgID              *uuid.UUID `json:"org_id"`
	OrgName            *string    `json:"org_name"`
	GoalID             *uuid.UUID `json:"goal_id"`
	GoalTitle          *string    `json:"goal_title"`
	MilestoneID        *uuid.UUID `json:"milestone_id"`
	MilestoneTitle     *string    `json:"milestone_title"`
	HabitID            *uuid.UUID `json:"habit_id"`
	HabitTitle         *string    `json:"habit_title"`
	Title              string     `json:"title"`
	Description        *string    `json:"description"`
	Notes              *string    `json:"notes"`
	SubmissionLocation *string    `json:"submission_location"`
	Priority           string     `json:"priority"`
	Status             string     `json:"status"`
	DueDate            *string    `json:"due_date"`
	DueAt              *time.Time `json:"due_at"`
	StartTime          *string    `json:"start_time"`
	EndTime            *string    `json:"end_time"`
	CompletedAt        *time.Time `json:"completed_at"`
	ArchivedAt         *time.Time `json:"archived_at"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
	ChecklistTotal     int64      `json:"checklist_total"`
	ChecklistCompleted int64      `json:"checklist_completed"`
	SessionCount       int64               `json:"session_count"`
	UploadCount        int64               `json:"upload_count"`
	QuestionCount      int64               `json:"question_count"`
	RecurrenceRule     *recurrence.RuleDTO `json:"recurrence_rule,omitempty"`
}

type ChecklistItemDTO struct {
	ID          uuid.UUID `json:"id"`
	TaskID      uuid.UUID `json:"task_id"`
	Title       string    `json:"title"`
	IsCompleted bool      `json:"is_completed"`
	Position    int32     `json:"position"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type WorkSessionDTO struct {
	ID        uuid.UUID `json:"id"`
	TaskID    uuid.UUID `json:"task_id"`
	StartAt   time.Time `json:"start_at"`
	EndAt     time.Time `json:"end_at"`
	Status    string    `json:"status"`
	Notes     *string   `json:"notes"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type OverlapWarningDTO struct {
	SessionID uuid.UUID `json:"session_id"`
	TaskID    uuid.UUID `json:"task_id"`
	TaskTitle string    `json:"task_title"`
	StartAt   time.Time `json:"start_at"`
	EndAt     time.Time `json:"end_at"`
	Message   string    `json:"message"`
}

type TaskDetailDTO struct {
	TaskDTO
	ChecklistItems []ChecklistItemDTO `json:"checklist_items"`
	WorkSessions   []WorkSessionDTO   `json:"work_sessions"`
}

type CompleteTaskResult struct {
	Task                    TaskDTO `json:"task"`
	CancelledFutureSessions int64   `json:"cancelled_future_sessions"`
}

type WorkSessionResult struct {
	Session  WorkSessionDTO      `json:"session"`
	Warnings []OverlapWarningDTO `json:"warnings"`
}

type WeekDaySummaryDTO struct {
	Date           string `json:"date"`
	TotalCount     int64  `json:"total_count"`
	CompletedCount int64  `json:"completed_count"`
}

type CreateTaskRequest struct {
	Title              string                `json:"title"`
	CategoryID         *uuid.UUID            `json:"category_id"`
	CourseID           *uuid.UUID            `json:"course_id"`
	OrgID              *uuid.UUID            `json:"org_id"`
	GoalID             *uuid.UUID            `json:"goal_id"`
	MilestoneID        *uuid.UUID            `json:"milestone_id"`
	HabitID            *uuid.UUID            `json:"habit_id"`
	Description        *string               `json:"description"`
	Notes              *string               `json:"notes"`
	SubmissionLocation *string               `json:"submission_location"`
	Priority           string                `json:"priority"`
	Status             string                `json:"status"`
	DueDate            *string               `json:"due_date"`
	DueAt              *time.Time            `json:"due_at"`
	StartTime          *string               `json:"start_time"`
	EndTime            *string               `json:"end_time"`
	Recurrence         *recurrence.RuleInput `json:"recurrence"`
}

type UpdateTaskRequest struct {
	Title              Optional[string]               `json:"title"`
	CategoryID         Optional[uuid.UUID]            `json:"category_id"`
	GoalID             Optional[uuid.UUID]            `json:"goal_id"`
	MilestoneID        Optional[uuid.UUID]            `json:"milestone_id"`
	HabitID            Optional[uuid.UUID]            `json:"habit_id"`
	Description        Optional[string]               `json:"description"`
	Notes              Optional[string]               `json:"notes"`
	SubmissionLocation Optional[string]               `json:"submission_location"`
	Priority           Optional[string]               `json:"priority"`
	Status             Optional[string]               `json:"status"`
	DueDate            Optional[string]               `json:"due_date"`
	DueAt              Optional[time.Time]            `json:"due_at"`
	StartTime          Optional[string]               `json:"start_time"`
	EndTime            Optional[string]               `json:"end_time"`
	Recurrence         Optional[recurrence.RuleInput] `json:"recurrence"`
}

type ConvertToGoalRequest struct {
	Title        *string `json:"title"`
	GoalType     string  `json:"goal_type"`
	ProgressMode string  `json:"progress_mode"`
	TargetDate   *string `json:"target_date"`
}

type ConvertToGoalResultDTO struct {
	GoalID       uuid.UUID `json:"goal_id"`
	Title        string    `json:"title"`
	GoalType     string    `json:"goal_type"`
	ProgressMode string    `json:"progress_mode"`
	Status       string    `json:"status"`
}

type ArchiveTaskRequest struct {
	Archived bool `json:"archived"`
}

type ReopenTaskRequest struct {
	Status string `json:"status"`
}

type CreateWorkSessionRequest struct {
	StartAt time.Time `json:"start_at"`
	EndAt   time.Time `json:"end_at"`
	Status  string    `json:"status"`
	Notes   *string   `json:"notes"`
}

type UpdateWorkSessionRequest struct {
	StartAt Optional[time.Time] `json:"start_at"`
	EndAt   Optional[time.Time] `json:"end_at"`
	Status  Optional[string]    `json:"status"`
	Notes   Optional[string]    `json:"notes"`
}

type CreateChecklistItemRequest struct {
	Title       string `json:"title"`
	IsCompleted bool   `json:"is_completed"`
	Position    *int32 `json:"position"`
}

type UpdateChecklistItemRequest struct {
	Title       Optional[string] `json:"title"`
	IsCompleted Optional[bool]   `json:"is_completed"`
	Position    Optional[int32]  `json:"position"`
}

type ListTasksFilter struct {
	Page         int
	PerPage      int
	ArchivedMode string
	Status       string
	CategoryID   string
	CourseID     string
	OrgID        string
	GoalID       string
	Search       string
	DueDate      string
	Timezone     string
}

func nullUUIDPtr(n uuid.NullUUID) *uuid.UUID {
	if !n.Valid {
		return nil
	}
	v := n.UUID
	return &v
}

func pgDatePtr(d pgtype.Date) *string {
	if !d.Valid {
		return nil
	}
	s := d.Time.Format("2006-01-02")
	return &s
}

func pgTimePtr(t pgtype.Time) *string {
	if !t.Valid || t.Microseconds < 0 {
		return nil
	}
	totalMins := t.Microseconds / 60_000_000
	h := totalMins / 60
	m := totalMins % 60
	s := fmt.Sprintf("%02d:%02d", h, m)
	return &s
}

func TaskFromModel(t sqlc.Task, catName, catColor *string, chkTotal, chkDone, sessCount int64) TaskDTO {
	return TaskDTO{
		ID:                 t.ID,
		CategoryID:         nullUUIDPtr(t.CategoryID),
		CategoryName:       catName,
		CategoryColorHex:   catColor,
		CourseID:           nullUUIDPtr(t.CourseID),
		OrgID:              nullUUIDPtr(t.OrgID),
		GoalID:             nullUUIDPtr(t.GoalID),
		MilestoneID:        nullUUIDPtr(t.MilestoneID),
		HabitID:            nullUUIDPtr(t.HabitID),
		Title:              t.Title,
		Description:        t.Description,
		Notes:              t.Notes,
		SubmissionLocation: t.SubmissionLocation,
		Priority:           t.Priority,
		Status:             t.Status,
		DueDate:            pgDatePtr(t.DueDate),
		DueAt:              t.DueAt,
		StartTime:          pgTimePtr(t.StartTime),
		EndTime:            pgTimePtr(t.EndTime),
		CompletedAt:        t.CompletedAt,
		ArchivedAt:         t.ArchivedAt,
		CreatedAt:          t.CreatedAt,
		UpdatedAt:          t.UpdatedAt,
		ChecklistTotal:     chkTotal,
		ChecklistCompleted: chkDone,
		SessionCount:       sessCount,
	}
}

func TaskFromListRow(r sqlc.ListTasksByUserRow) TaskDTO {
	return TaskDTO{
		ID:                 r.ID,
		CategoryID:         nullUUIDPtr(r.CategoryID),
		CategoryName:       r.CategoryName,
		CategoryColorHex:   r.CategoryColorHex,
		CourseID:           nullUUIDPtr(r.CourseID),
		CourseTitle:        r.CourseTitle,
		CourseLecturer:     r.CourseLecturer,
		CourseClassCode:    r.CourseClassCode,
		OrgID:              nullUUIDPtr(r.OrgID),
		OrgName:            r.OrgName,
		GoalID:             nullUUIDPtr(r.GoalID),
		GoalTitle:          r.GoalTitle,
		MilestoneID:        nullUUIDPtr(r.MilestoneID),
		MilestoneTitle:     r.MilestoneTitle,
		HabitID:            nullUUIDPtr(r.HabitID),
		HabitTitle:         r.HabitTitle,
		Title:              r.Title,
		Description:        r.Description,
		Notes:              r.Notes,
		SubmissionLocation: r.SubmissionLocation,
		Priority:           r.Priority,
		Status:             r.Status,
		DueDate:            pgDatePtr(r.DueDate),
		DueAt:              r.DueAt,
		StartTime:          pgTimePtr(r.StartTime),
		EndTime:            pgTimePtr(r.EndTime),
		CompletedAt:        r.CompletedAt,
		ArchivedAt:         r.ArchivedAt,
		CreatedAt:          r.CreatedAt,
		UpdatedAt:          r.UpdatedAt,
		ChecklistTotal:     r.ChecklistTotal,
		ChecklistCompleted: r.ChecklistCompleted,
		SessionCount:       r.SessionCount,
		UploadCount:        r.UploadCount,
		QuestionCount:      r.QuestionCount,
	}
}

func TaskFromGetRow(r sqlc.GetTaskByIDRow) TaskDTO {
	return TaskDTO{
		ID:                 r.ID,
		CategoryID:         nullUUIDPtr(r.CategoryID),
		CategoryName:       r.CategoryName,
		CategoryColorHex:   r.CategoryColorHex,
		CourseID:           nullUUIDPtr(r.CourseID),
		CourseTitle:        r.CourseTitle,
		CourseLecturer:     r.CourseLecturer,
		CourseClassCode:    r.CourseClassCode,
		OrgID:              nullUUIDPtr(r.OrgID),
		OrgName:            r.OrgName,
		GoalID:             nullUUIDPtr(r.GoalID),
		GoalTitle:          r.GoalTitle,
		MilestoneID:        nullUUIDPtr(r.MilestoneID),
		MilestoneTitle:     r.MilestoneTitle,
		HabitID:            nullUUIDPtr(r.HabitID),
		HabitTitle:         r.HabitTitle,
		Title:              r.Title,
		Description:        r.Description,
		Notes:              r.Notes,
		SubmissionLocation: r.SubmissionLocation,
		Priority:           r.Priority,
		Status:             r.Status,
		DueDate:            pgDatePtr(r.DueDate),
		DueAt:              r.DueAt,
		StartTime:          pgTimePtr(r.StartTime),
		EndTime:            pgTimePtr(r.EndTime),
		CompletedAt:        r.CompletedAt,
		ArchivedAt:         tPtrCopy(r.ArchivedAt),
		CreatedAt:          r.CreatedAt,
		UpdatedAt:          r.UpdatedAt,
	}
}

func tPtrCopy(t *time.Time) *time.Time {
	return t
}

func ToChecklistItemDTO(c sqlc.TaskChecklistItem) ChecklistItemDTO {
	return ChecklistItemDTO{
		ID:          c.ID,
		TaskID:      c.TaskID,
		Title:       c.Title,
		IsCompleted: c.IsCompleted,
		Position:    c.Position,
		CreatedAt:   c.CreatedAt,
		UpdatedAt:   c.UpdatedAt,
	}
}

func ToWorkSessionDTO(ws sqlc.TaskWorkSession) WorkSessionDTO {
	return WorkSessionDTO{
		ID:        ws.ID,
		TaskID:    ws.TaskID,
		StartAt:   ws.StartAt,
		EndAt:     ws.EndAt,
		Status:    ws.Status,
		Notes:     ws.Notes,
		CreatedAt: ws.CreatedAt,
		UpdatedAt: ws.UpdatedAt,
	}
}

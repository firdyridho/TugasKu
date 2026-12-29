package notifications

import (
	"time"

	"github.com/firdyridho/pleriva/backend/internal/db/sqlc"
	"github.com/google/uuid"
)

type ReminderDTO struct {
	ID              uuid.UUID  `json:"id"`
	SourceType      string     `json:"source_type"`
	SourceID        *uuid.UUID `json:"source_id"`
	TaskID          *uuid.UUID `json:"task_id"`
	ExamID          *uuid.UUID `json:"exam_id"`
	OrgAgendaID     *uuid.UUID `json:"org_agenda_id"`
	PersonalEventID *uuid.UUID `json:"personal_event_id"`
	Title           string     `json:"title"`
	Message         *string    `json:"message"`
	RemindAt        time.Time  `json:"remind_at"`
	OffsetMinutes   *int32     `json:"offset_minutes"`
	Status          string     `json:"status"`
	SentAt          *time.Time `json:"sent_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

func ReminderFromModel(r sqlc.Reminder) ReminderDTO {
	var taskID, examID, agendaID, eventID, sourceID *uuid.UUID
	sourceType := "task"
	if r.TaskID.Valid {
		id := r.TaskID.UUID
		taskID = &id
		sourceID = &id
		sourceType = "task"
	} else if r.ExamID.Valid {
		id := r.ExamID.UUID
		examID = &id
		sourceID = &id
		sourceType = "exam"
	} else if r.OrgAgendaID.Valid {
		id := r.OrgAgendaID.UUID
		agendaID = &id
		sourceID = &id
		sourceType = "org_agenda"
	} else if r.PersonalEventID.Valid {
		id := r.PersonalEventID.UUID
		eventID = &id
		sourceID = &id
		sourceType = "personal_event"
	}

	return ReminderDTO{
		ID:              r.ID,
		SourceType:      sourceType,
		SourceID:        sourceID,
		TaskID:          taskID,
		ExamID:          examID,
		OrgAgendaID:     agendaID,
		PersonalEventID: eventID,
		Title:           r.Title,
		Message:         r.Message,
		RemindAt:        r.RemindAt,
		OffsetMinutes:   r.OffsetMinutes,
		Status:          r.Status,
		SentAt:          r.SentAt,
		CreatedAt:       r.CreatedAt,
		UpdatedAt:       r.UpdatedAt,
	}
}

type NotificationDTO struct {
	ID         uuid.UUID  `json:"id"`
	ReminderID *uuid.UUID `json:"reminder_id"`
	SourceType string     `json:"source_type"`
	SourceID   *uuid.UUID `json:"source_id"`
	Title      string     `json:"title"`
	Body       string     `json:"body"`
	ActionURL  *string    `json:"action_url"`
	IsRead     bool       `json:"is_read"`
	ReadAt     *time.Time `json:"read_at"`
	CreatedAt  time.Time  `json:"created_at"`
}

func NotificationFromModel(n sqlc.Notification) NotificationDTO {
	var remID, srcID *uuid.UUID
	if n.ReminderID.Valid {
		id := n.ReminderID.UUID
		remID = &id
	}
	if n.SourceID.Valid {
		id := n.SourceID.UUID
		srcID = &id
	}
	return NotificationDTO{
		ID:         n.ID,
		ReminderID: remID,
		SourceType: n.SourceType,
		SourceID:   srcID,
		Title:      n.Title,
		Body:       n.Body,
		ActionURL:  n.ActionURL,
		IsRead:     n.IsRead,
		ReadAt:     n.ReadAt,
		CreatedAt:  n.CreatedAt,
	}
}

type ReminderPreferencesDTO struct {
	InAppEnabled         bool      `json:"in_app_enabled"`
	DefaultOffsetMinutes int32     `json:"default_offset_minutes"`
	RemindTasks          bool      `json:"remind_tasks"`
	RemindExams          bool      `json:"remind_exams"`
	RemindOrgAgendas     bool      `json:"remind_org_agendas"`
	RemindPersonalEvents bool      `json:"remind_personal_events"`
	UpdatedAt            time.Time `json:"updated_at"`
}

func ReminderPreferencesFromModel(p sqlc.UserReminderPreference) ReminderPreferencesDTO {
	return ReminderPreferencesDTO{
		InAppEnabled:         p.InAppEnabled,
		DefaultOffsetMinutes: p.DefaultOffsetMinutes,
		RemindTasks:          p.RemindTasks,
		RemindExams:          p.RemindExams,
		RemindOrgAgendas:     p.RemindOrgAgendas,
		RemindPersonalEvents: p.RemindPersonalEvents,
		UpdatedAt:            p.UpdatedAt,
	}
}

type ListRemindersFilter struct {
	Page            int64
	PerPage         int64
	Status          string
	SourceType      string
	SourceID        string
	TaskID          string
	ExamID          string
	OrgAgendaID     string
	PersonalEventID string
}

type ListNotificationsFilter struct {
	Page       int64
	PerPage    int64
	UnreadOnly bool
}

type CreateReminderRequest struct {
	TaskID          *string `json:"task_id"`
	ExamID          *string `json:"exam_id"`
	OrgAgendaID     *string `json:"org_agenda_id"`
	PersonalEventID *string `json:"personal_event_id"`
	Title           string  `json:"title"`
	Message         *string `json:"message"`
	RemindAt        *string `json:"remind_at"`
	OffsetMinutes   *int32  `json:"offset_minutes"`
}

type UpdateReminderRequest struct {
	Title         *string `json:"title"`
	Message       *string `json:"message"`
	ClearMessage  bool    `json:"clear_message"`
	RemindAt      *string `json:"remind_at"`
	OffsetMinutes *int32  `json:"offset_minutes"`
	Status        *string `json:"status"`
}

type UpdateReminderPreferencesRequest struct {
	InAppEnabled         *bool  `json:"in_app_enabled"`
	DefaultOffsetMinutes *int32 `json:"default_offset_minutes"`
	RemindTasks          *bool  `json:"remind_tasks"`
	RemindExams          *bool  `json:"remind_exams"`
	RemindOrgAgendas     *bool  `json:"remind_org_agendas"`
	RemindPersonalEvents *bool  `json:"remind_personal_events"`
}

type UnreadCountDTO struct {
	UnreadCount int64 `json:"unread_count"`
}

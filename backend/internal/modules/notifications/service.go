package notifications

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/firdyridho/pleriva/backend/internal/db/sqlc"
	"github.com/firdyridho/pleriva/backend/internal/shared/response"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrReminderNotFound     = errors.New("reminder not found")
	ErrNotificationNotFound = errors.New("notification not found")
	ErrTargetNotFound       = errors.New("target entity not found")
)

type ValidationError struct {
	Fields []response.FieldError
}

func (e *ValidationError) Error() string {
	return "validation failed"
}

type Service struct {
	pool    *pgxpool.Pool
	queries sqlc.Querier
	queue   QueueManager
}

func NewService(pool *pgxpool.Pool, queries sqlc.Querier, queue QueueManager) *Service {
	if queue == nil {
		queue = &NoopQueueManager{}
	}
	return &Service{
		pool:    pool,
		queries: queries,
		queue:   queue,
	}
}

type resolvedTarget struct {
	SourceType      string
	SourceID        uuid.UUID
	TaskID          uuid.NullUUID
	ExamID          uuid.NullUUID
	OrgAgendaID     uuid.NullUUID
	PersonalEventID uuid.NullUUID
	DefaultTitle    string
	AnchorTime      *time.Time
	ActionURL       string
	BodySummary     string
	IsActive        bool
}

func (s *Service) loadUserLocation(ctx context.Context, userID uuid.UUID) *time.Location {
	prefs, err := s.queries.GetUserPreferences(ctx, userID)
	if err == nil && strings.TrimSpace(prefs.Timezone) != "" {
		if loc, loadErr := time.LoadLocation(prefs.Timezone); loadErr == nil {
			return loc
		}
	}
	loc, _ := time.LoadLocation("Asia/Jakarta")
	if loc == nil {
		return time.FixedZone("WIB", 7*3600)
	}
	return loc
}

func dateAndOptionalPGTime(loc *time.Location, d pgtype.Date, t pgtype.Time) *time.Time {
	if !d.Valid {
		return nil
	}
	hour, min, sec := 9, 0, 0
	if t.Valid && t.Microseconds >= 0 {
		totalSec := t.Microseconds / 1_000_000
		hour = int(totalSec / 3600)
		min = int((totalSec % 3600) / 60)
		sec = int(totalSec % 60)
	}
	dt := time.Date(d.Time.Year(), d.Time.Month(), d.Time.Day(), hour, min, sec, 0, loc)
	return &dt
}

func (s *Service) resolveTarget(
	ctx context.Context,
	userID uuid.UUID,
	taskID, examID, agendaID, eventID uuid.NullUUID,
) (*resolvedTarget, error) {
	loc := s.loadUserLocation(ctx, userID)

	if taskID.Valid {
		row, err := s.queries.GetTaskByID(ctx, sqlc.GetTaskByIDParams{ID: taskID.UUID, UserID: userID})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, ErrTargetNotFound
			}
			return nil, err
		}
		isActive := row.Status != "completed" && row.Status != "cancelled" && row.ArchivedAt == nil
		var anchor *time.Time
		if row.DueAt != nil {
			t := row.DueAt.In(loc)
			anchor = &t
		} else if row.DueDate.Valid {
			t := time.Date(row.DueDate.Time.Year(), row.DueDate.Time.Month(), row.DueDate.Time.Day(), 9, 0, 0, 0, loc)
			anchor = &t
		}
		body := fmt.Sprintf("Pengingat tugas: %s", row.Title)
		if anchor != nil {
			body = fmt.Sprintf("Pengingat tugas \"%s\" (target %s).", row.Title, anchor.In(loc).Format("02 Jan 15:04"))
		}
		return &resolvedTarget{
			SourceType:   "task",
			SourceID:     row.ID,
			TaskID:       taskID,
			DefaultTitle: "Pengingat Tugas: " + row.Title,
			AnchorTime:   anchor,
			ActionURL:    fmt.Sprintf("/tasks/%s", row.ID.String()),
			BodySummary:  body,
			IsActive:     isActive,
		}, nil
	}

	if examID.Valid {
		exam, err := s.queries.GetExamByID(ctx, sqlc.GetExamByIDParams{ID: examID.UUID, UserID: userID})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, ErrTargetNotFound
			}
			return nil, err
		}
		var anchor *time.Time
		if exam.ExamAt != nil {
			t := exam.ExamAt.In(loc)
			anchor = &t
		}
		body := fmt.Sprintf("Persiapan ujian %s: %s", strings.ToUpper(exam.ExamType), exam.Title)
		if anchor != nil {
			body = fmt.Sprintf("Ujian %s (%s) dijadwalkan pada %s.", exam.Title, strings.ToUpper(exam.ExamType), anchor.In(loc).Format("02 Jan 15:04"))
		}
		return &resolvedTarget{
			SourceType:   "exam",
			SourceID:     exam.ID,
			ExamID:       examID,
			DefaultTitle: fmt.Sprintf("Ujian %s: %s", strings.ToUpper(exam.ExamType), exam.Title),
			AnchorTime:   anchor,
			ActionURL:    fmt.Sprintf("/courses/%s?tab=exams", exam.CourseID.String()),
			BodySummary:  body,
			IsActive:     true,
		}, nil
	}

	if agendaID.Valid {
		agenda, err := s.queries.GetOrgAgendaByID(ctx, sqlc.GetOrgAgendaByIDParams{ID: agendaID.UUID, UserID: userID})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, ErrTargetNotFound
			}
			return nil, err
		}
		isActive := agenda.Status != "completed" && agenda.Status != "cancelled"
		anchor := dateAndOptionalPGTime(loc, agenda.AgendaDate, agenda.StartTime)
		body := fmt.Sprintf("Agenda organisasi: %s", agenda.Title)
		if anchor != nil {
			body = fmt.Sprintf("Agenda organisasi \"%s\" dimulai %s.", agenda.Title, anchor.In(loc).Format("02 Jan 15:04"))
		}
		return &resolvedTarget{
			SourceType:   "org_agenda",
			SourceID:     agenda.ID,
			OrgAgendaID:  agendaID,
			DefaultTitle: "Agenda Organisasi: " + agenda.Title,
			AnchorTime:   anchor,
			ActionURL:    fmt.Sprintf("/organisations/%s?tab=agendas", agenda.OrgID.String()),
			BodySummary:  body,
			IsActive:     isActive,
		}, nil
	}

	if eventID.Valid {
		ev, err := s.queries.GetPersonalEventByID(ctx, sqlc.GetPersonalEventByIDParams{ID: eventID.UUID, UserID: userID})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, ErrTargetNotFound
			}
			return nil, err
		}
		var anchor *time.Time
		dayStr := time.Now().In(loc).Format("2006-01-02")
		if ev.StartAt != nil {
			t := ev.StartAt.In(loc)
			anchor = &t
			dayStr = t.Format("2006-01-02")
		} else if ev.EventDate.Valid {
			t := time.Date(ev.EventDate.Time.Year(), ev.EventDate.Time.Month(), ev.EventDate.Time.Day(), 9, 0, 0, 0, loc)
			anchor = &t
			dayStr = ev.EventDate.Time.Format("2006-01-02")
		}
		body := fmt.Sprintf("Acara pribadi: %s", ev.Title)
		if anchor != nil {
			body = fmt.Sprintf("Acara pribadi \"%s\" pada %s.", ev.Title, anchor.In(loc).Format("02 Jan 15:04"))
		}
		return &resolvedTarget{
			SourceType:      "personal_event",
			SourceID:        ev.ID,
			PersonalEventID: eventID,
			DefaultTitle:    "Acara: " + ev.Title,
			AnchorTime:      anchor,
			ActionURL:       fmt.Sprintf("/calendar/day/%s", dayStr),
			BodySummary:     body,
			IsActive:        true,
		}, nil
	}

	return nil, ErrTargetNotFound
}

func parseSingleTarget(req CreateReminderRequest) (taskID, examID, agendaID, eventID uuid.NullUUID, errs []response.FieldError) {
	count := 0
	parseOne := func(raw *string, field string, dst *uuid.NullUUID) {
		if raw == nil || strings.TrimSpace(*raw) == "" {
			return
		}
		count++
		id, err := uuid.Parse(strings.TrimSpace(*raw))
		if err != nil {
			errs = append(errs, response.FieldError{Field: field, Message: "Format UUID target tidak valid."})
			return
		}
		*dst = uuid.NullUUID{UUID: id, Valid: true}
	}

	parseOne(req.TaskID, "task_id", &taskID)
	parseOne(req.ExamID, "exam_id", &examID)
	parseOne(req.OrgAgendaID, "org_agenda_id", &agendaID)
	parseOne(req.PersonalEventID, "personal_event_id", &eventID)

	if count != 1 {
		errs = append(errs, response.FieldError{
			Field:   "target",
			Message: "Pilih tepat satu target pengingat (task_id, exam_id, org_agenda_id, atau personal_event_id).",
		})
	}
	return taskID, examID, agendaID, eventID, errs
}

func computeRemindAt(remindAtStr *string, offsetMinutes *int32, anchor *time.Time) (time.Time, *int32, []response.FieldError) {
	var errs []response.FieldError
	now := time.Now().UTC()

	if remindAtStr != nil && strings.TrimSpace(*remindAtStr) != "" {
		parsed, err := time.Parse(time.RFC3339, strings.TrimSpace(*remindAtStr))
		if err != nil {
			errs = append(errs, response.FieldError{Field: "remind_at", Message: "Format remind_at harus RFC3339 (contoh: 2026-12-29T09:00:00+07:00)."})
			return time.Time{}, nil, errs
		}
		parsedUTC := parsed.UTC()
		if parsedUTC.Before(now.Add(-60 * time.Second)) {
			errs = append(errs, response.FieldError{Field: "remind_at", Message: "Waktu pengingat tidak boleh berada di masa lalu."})
			return time.Time{}, nil, errs
		}
		return parsedUTC, offsetMinutes, nil
	}

	if offsetMinutes != nil {
		if *offsetMinutes < 0 || *offsetMinutes > 10080 {
			errs = append(errs, response.FieldError{Field: "offset_minutes", Message: "Offset pengingat harus antara 0 hingga 10080 menit (7 hari)."})
			return time.Time{}, nil, errs
		}
		if anchor == nil {
			errs = append(errs, response.FieldError{Field: "remind_at", Message: "Target belum memiliki tanggal/jam acuan; isi waktu remind_at secara manual."})
			return time.Time{}, nil, errs
		}
		calculated := anchor.UTC().Add(-time.Duration(*offsetMinutes) * time.Minute)
		if calculated.Before(now.Add(-60 * time.Second)) {
			errs = append(errs, response.FieldError{Field: "offset_minutes", Message: "Waktu pengingat hasil perhitungan offset sudah terlewat."})
			return time.Time{}, nil, errs
		}
		return calculated, offsetMinutes, nil
	}

	errs = append(errs, response.FieldError{Field: "remind_at", Message: "Isi remind_at atau offset_minutes."})
	return time.Time{}, nil, errs
}

func sanitizeOptString(s *string) *string {
	if s == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*s)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func (s *Service) ListReminders(ctx context.Context, userID uuid.UUID, filter ListRemindersFilter) ([]ReminderDTO, response.Meta, error) {
	page := filter.Page
	if page < 1 {
		page = 1
	}
	perPage := filter.PerPage
	if perPage < 1 {
		perPage = 20
	} else if perPage > 100 {
		perPage = 100
	}
	offset := (page - 1) * perPage

	var statusPtr *string
	if trimmed := strings.ToLower(strings.TrimSpace(filter.Status)); trimmed != "" && trimmed != "all" {
		switch trimmed {
		case "scheduled", "sent", "cancelled", "failed":
			statusPtr = &trimmed
		default:
			return nil, response.Meta{}, &ValidationError{
				Fields: []response.FieldError{{Field: "status", Message: "Status reminder tidak valid."}},
			}
		}
	}

	var taskID, examID, agendaID, eventID uuid.NullUUID
	parseOptUUID := func(raw string, dst *uuid.NullUUID, field string) error {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			return nil
		}
		id, err := uuid.Parse(trimmed)
		if err != nil {
			return &ValidationError{Fields: []response.FieldError{{Field: field, Message: "Format UUID tidak valid."}}}
		}
		*dst = uuid.NullUUID{UUID: id, Valid: true}
		return nil
	}

	if err := parseOptUUID(filter.TaskID, &taskID, "task_id"); err != nil {
		return nil, response.Meta{}, err
	}
	if err := parseOptUUID(filter.ExamID, &examID, "exam_id"); err != nil {
		return nil, response.Meta{}, err
	}
	if err := parseOptUUID(filter.OrgAgendaID, &agendaID, "org_agenda_id"); err != nil {
		return nil, response.Meta{}, err
	}
	if err := parseOptUUID(filter.PersonalEventID, &eventID, "personal_event_id"); err != nil {
		return nil, response.Meta{}, err
	}

	if srcType := strings.ToLower(strings.TrimSpace(filter.SourceType)); srcType != "" && strings.TrimSpace(filter.SourceID) != "" {
		id, err := uuid.Parse(strings.TrimSpace(filter.SourceID))
		if err != nil {
			return nil, response.Meta{}, &ValidationError{
				Fields: []response.FieldError{{Field: "source_id", Message: "Format source_id tidak valid."}},
			}
		}
		switch srcType {
		case "task":
			taskID = uuid.NullUUID{UUID: id, Valid: true}
		case "exam":
			examID = uuid.NullUUID{UUID: id, Valid: true}
		case "org_agenda":
			agendaID = uuid.NullUUID{UUID: id, Valid: true}
		case "personal_event":
			eventID = uuid.NullUUID{UUID: id, Valid: true}
		default:
			return nil, response.Meta{}, &ValidationError{
				Fields: []response.FieldError{{Field: "source_type", Message: "source_type tidak valid."}},
			}
		}
	}

	total, err := s.queries.CountRemindersByUser(ctx, sqlc.CountRemindersByUserParams{
		UserID:          userID,
		Status:          statusPtr,
		TaskID:          taskID,
		ExamID:          examID,
		OrgAgendaID:     agendaID,
		PersonalEventID: eventID,
	})
	if err != nil {
		return nil, response.Meta{}, err
	}

	rows, err := s.queries.ListRemindersByUser(ctx, sqlc.ListRemindersByUserParams{
		UserID:          userID,
		Limit:           int32(perPage),
		Offset:          int32(offset),
		Status:          statusPtr,
		TaskID:          taskID,
		ExamID:          examID,
		OrgAgendaID:     agendaID,
		PersonalEventID: eventID,
	})
	if err != nil {
		return nil, response.Meta{}, err
	}

	items := make([]ReminderDTO, 0, len(rows))
	for _, row := range rows {
		items = append(items, ReminderFromModel(row))
	}

	totalPages := total / perPage
	if total%perPage != 0 {
		totalPages++
	}
	return items, response.Meta{
		Page:       int(page),
		PerPage:    int(perPage),
		Total:      int(total),
		TotalPages: int(totalPages),
	}, nil
}

func (s *Service) CreateReminder(ctx context.Context, userID uuid.UUID, req CreateReminderRequest) (*ReminderDTO, error) {
	taskID, examID, agendaID, eventID, errs := parseSingleTarget(req)
	if len(errs) > 0 {
		return nil, &ValidationError{Fields: errs}
	}

	target, err := s.resolveTarget(ctx, userID, taskID, examID, agendaID, eventID)
	if err != nil {
		return nil, err
	}
	if !target.IsActive {
		return nil, &ValidationError{
			Fields: []response.FieldError{{Field: "target", Message: "Target sudah selesai, dibatalkan, atau diarsipkan."}},
		}
	}

	remindAt, offsetMin, timeErrs := computeRemindAt(req.RemindAt, req.OffsetMinutes, target.AnchorTime)
	if len(timeErrs) > 0 {
		return nil, &ValidationError{Fields: timeErrs}
	}

	title := strings.TrimSpace(req.Title)
	if title == "" {
		title = target.DefaultTitle
	}
	if len([]rune(title)) > 255 {
		return nil, &ValidationError{
			Fields: []response.FieldError{{Field: "title", Message: "Judul pengingat maksimal 255 karakter."}},
		}
	}

	created, err := s.queries.CreateReminder(ctx, sqlc.CreateReminderParams{
		UserID:          userID,
		TaskID:          taskID,
		ExamID:          examID,
		OrgAgendaID:     agendaID,
		PersonalEventID: eventID,
		Title:           title,
		Message:         sanitizeOptString(req.Message),
		RemindAt:        remindAt,
		OffsetMinutes:   offsetMin,
		AsynqTaskID:     nil,
	})
	if err != nil {
		return nil, err
	}

	if s.queue.Enabled() {
		asynqID, enqErr := s.queue.EnqueueDispatch(ctx, created.ID, created.RemindAt)
		if enqErr != nil {
			log.Printf("[notifications] failed to enqueue reminder %s to Redis/Asynq: %v", created.ID, enqErr)
		} else if asynqID != "" {
			_ = s.queries.UpdateReminderAsynqTaskID(ctx, sqlc.UpdateReminderAsynqTaskIDParams{
				ID:          created.ID,
				UserID:      userID,
				AsynqTaskID: &asynqID,
			})
			created.AsynqTaskID = &asynqID
		}
	}

	dto := ReminderFromModel(created)
	return &dto, nil
}

func (s *Service) UpdateReminder(ctx context.Context, userID, reminderID uuid.UUID, req UpdateReminderRequest) (*ReminderDTO, error) {
	existing, err := s.queries.GetReminderByID(ctx, sqlc.GetReminderByIDParams{ID: reminderID, UserID: userID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrReminderNotFound
		}
		return nil, err
	}

	target, err := s.resolveTarget(ctx, userID, existing.TaskID, existing.ExamID, existing.OrgAgendaID, existing.PersonalEventID)
	if err != nil && !errors.Is(err, ErrTargetNotFound) {
		return nil, err
	}

	title := existing.Title
	if req.Title != nil {
		trimmed := strings.TrimSpace(*req.Title)
		if trimmed == "" {
			return nil, &ValidationError{Fields: []response.FieldError{{Field: "title", Message: "Judul pengingat tidak boleh kosong."}}}
		}
		if len([]rune(trimmed)) > 255 {
			return nil, &ValidationError{Fields: []response.FieldError{{Field: "title", Message: "Judul pengingat maksimal 255 karakter."}}}
		}
		title = trimmed
	}

	message := existing.Message
	if req.ClearMessage {
		message = nil
	} else if req.Message != nil {
		message = sanitizeOptString(req.Message)
	}

	status := existing.Status
	if req.Status != nil {
		nextStatus := strings.ToLower(strings.TrimSpace(*req.Status))
		if nextStatus != "cancelled" && nextStatus != "scheduled" {
			return nil, &ValidationError{Fields: []response.FieldError{{Field: "status", Message: "Status pembaruan harus scheduled atau cancelled."}}}
		}
		status = nextStatus
	}

	remindAt := existing.RemindAt
	offsetMin := existing.OffsetMinutes
	reschedule := false
	if req.RemindAt != nil || req.OffsetMinutes != nil {
		var anchor *time.Time
		if target != nil {
			anchor = target.AnchorTime
		}
		nextAt, nextOffset, timeErrs := computeRemindAt(req.RemindAt, req.OffsetMinutes, anchor)
		if len(timeErrs) > 0 {
			return nil, &ValidationError{Fields: timeErrs}
		}
		remindAt = nextAt
		offsetMin = nextOffset
		reschedule = true
		if req.Status == nil && existing.Status == "cancelled" {
			status = "scheduled"
		}
	}

	if status == "cancelled" && existing.AsynqTaskID != nil {
		_ = s.queue.DeleteScheduledTask(ctx, *existing.AsynqTaskID)
	}

	asynqTaskID := existing.AsynqTaskID
	if status == "cancelled" {
		asynqTaskID = nil
	}

	if status == "scheduled" && (reschedule || existing.Status != "scheduled") {
		if existing.AsynqTaskID != nil {
			_ = s.queue.DeleteScheduledTask(ctx, *existing.AsynqTaskID)
		}
		if s.queue.Enabled() {
			nextTaskID, enqErr := s.queue.EnqueueDispatch(ctx, existing.ID, remindAt)
			if enqErr != nil {
				log.Printf("[notifications] failed to reschedule reminder %s: %v", existing.ID, enqErr)
				asynqTaskID = nil
			} else if nextTaskID != "" {
				asynqTaskID = &nextTaskID
			}
		} else {
			asynqTaskID = nil
		}
	}

	updated, err := s.queries.UpdateReminder(ctx, sqlc.UpdateReminderParams{
		ID:            existing.ID,
		UserID:        userID,
		Title:         title,
		Message:       message,
		RemindAt:      remindAt,
		OffsetMinutes: offsetMin,
		Status:        status,
		AsynqTaskID:   asynqTaskID,
	})
	if err != nil {
		return nil, err
	}

	dto := ReminderFromModel(updated)
	return &dto, nil
}

func (s *Service) DeleteReminder(ctx context.Context, userID, reminderID uuid.UUID) error {
	existing, err := s.queries.GetReminderByID(ctx, sqlc.GetReminderByIDParams{ID: reminderID, UserID: userID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrReminderNotFound
		}
		return err
	}
	if existing.AsynqTaskID != nil {
		_ = s.queue.DeleteScheduledTask(ctx, *existing.AsynqTaskID)
	}
	rows, err := s.queries.SoftDeleteReminder(ctx, sqlc.SoftDeleteReminderParams{
		ID:     reminderID,
		UserID: userID,
	})
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrReminderNotFound
	}
	return nil
}

// DispatchReminder is executed by the Asynq worker.
// It re-validates fresh PostgreSQL state and preferences before creating an idempotent notification.
func (s *Service) DispatchReminder(ctx context.Context, reminderID uuid.UUID) error {
	rem, err := s.queries.GetReminderByIDForDispatch(ctx, reminderID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return err
	}
	if rem.Status != "scheduled" {
		return nil
	}

	prefs, err := s.queries.EnsureUserReminderPreferences(ctx, rem.UserID)
	if err != nil {
		return err
	}

	target, err := s.resolveTarget(ctx, rem.UserID, rem.TaskID, rem.ExamID, rem.OrgAgendaID, rem.PersonalEventID)
	if err != nil {
		if errors.Is(err, ErrTargetNotFound) {
			_, _ = s.queries.MarkReminderCancelled(ctx, sqlc.MarkReminderCancelledParams{ID: rem.ID, UserID: rem.UserID})
			return nil
		}
		return err
	}

	if !target.IsActive || !isAllowedByPreferences(prefs, target.SourceType) {
		_, _ = s.queries.MarkReminderCancelled(ctx, sqlc.MarkReminderCancelledParams{ID: rem.ID, UserID: rem.UserID})
		return nil
	}

	body := target.BodySummary
	if rem.Message != nil && strings.TrimSpace(*rem.Message) != "" {
		body = strings.TrimSpace(*rem.Message)
	}

	var actionURL *string
	if target.ActionURL != "" {
		urlCopy := target.ActionURL
		actionURL = &urlCopy
	}

	return s.persistNotificationAndMarkSent(ctx, rem, target.SourceType, target.SourceID, body, actionURL)
}

func isAllowedByPreferences(prefs sqlc.UserReminderPreference, sourceType string) bool {
	if !prefs.InAppEnabled {
		return false
	}
	switch sourceType {
	case "task":
		return prefs.RemindTasks
	case "exam":
		return prefs.RemindExams
	case "org_agenda":
		return prefs.RemindOrgAgendas
	case "personal_event":
		return prefs.RemindPersonalEvents
	default:
		return true
	}
}

func (s *Service) persistNotificationAndMarkSent(
	ctx context.Context,
	rem sqlc.Reminder,
	sourceType string,
	sourceID uuid.UUID,
	body string,
	actionURL *string,
) error {
	runWithQuerier := func(q sqlc.Querier) error {
		_, err := q.CreateNotificationIdempotent(ctx, sqlc.CreateNotificationIdempotentParams{
			UserID:     rem.UserID,
			ReminderID: uuid.NullUUID{UUID: rem.ID, Valid: true},
			SourceType: sourceType,
			SourceID:   uuid.NullUUID{UUID: sourceID, Valid: true},
			Title:      rem.Title,
			Body:       body,
			ActionURL:  actionURL,
		})
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		_, err = q.MarkReminderSent(ctx, sqlc.MarkReminderSentParams{
			ID:     rem.ID,
			UserID: rem.UserID,
		})
		return err
	}

	if s.pool == nil {
		return runWithQuerier(s.queries)
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := runWithQuerier(sqlc.New(tx)); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *Service) deleteQueueTasks(ctx context.Context, refs []sqlc.ScheduledReminderRef) {
	for _, ref := range refs {
		if ref.AsynqTaskID != nil {
			_ = s.queue.DeleteScheduledTask(ctx, *ref.AsynqTaskID)
		}
	}
}

func (s *Service) CancelForTask(ctx context.Context, userID, taskID uuid.UUID) {
	refs, err := s.queries.ListScheduledRemindersByTask(ctx, sqlc.ListScheduledRemindersByTaskParams{TaskID: taskID, UserID: userID})
	if err == nil {
		s.deleteQueueTasks(ctx, refs)
	}
	_, _ = s.queries.CancelScheduledRemindersByTask(ctx, sqlc.CancelScheduledRemindersByTaskParams{TaskID: taskID, UserID: userID})
}

func (s *Service) CancelForExam(ctx context.Context, userID, examID uuid.UUID) {
	refs, err := s.queries.ListScheduledRemindersByExam(ctx, sqlc.ListScheduledRemindersByExamParams{ExamID: examID, UserID: userID})
	if err == nil {
		s.deleteQueueTasks(ctx, refs)
	}
	_, _ = s.queries.CancelScheduledRemindersByExam(ctx, sqlc.CancelScheduledRemindersByExamParams{ExamID: examID, UserID: userID})
}

func (s *Service) CancelForCourse(ctx context.Context, userID, courseID uuid.UUID) {
	refs, err := s.queries.ListScheduledRemindersByCourse(ctx, sqlc.ListScheduledRemindersByCourseParams{CourseID: courseID, UserID: userID})
	if err == nil {
		s.deleteQueueTasks(ctx, refs)
	}
	_, _ = s.queries.CancelScheduledRemindersByCourse(ctx, sqlc.CancelScheduledRemindersByCourseParams{CourseID: courseID, UserID: userID})
}

func (s *Service) CancelForOrgAgenda(ctx context.Context, userID, agendaID uuid.UUID) {
	refs, err := s.queries.ListScheduledRemindersByOrgAgenda(ctx, sqlc.ListScheduledRemindersByOrgAgendaParams{OrgAgendaID: agendaID, UserID: userID})
	if err == nil {
		s.deleteQueueTasks(ctx, refs)
	}
	_, _ = s.queries.CancelScheduledRemindersByOrgAgenda(ctx, sqlc.CancelScheduledRemindersByOrgAgendaParams{OrgAgendaID: agendaID, UserID: userID})
}

func (s *Service) CancelForOrg(ctx context.Context, userID, orgID uuid.UUID) {
	refs, err := s.queries.ListScheduledRemindersByOrg(ctx, sqlc.ListScheduledRemindersByOrgParams{OrgID: orgID, UserID: userID})
	if err == nil {
		s.deleteQueueTasks(ctx, refs)
	}
	_, _ = s.queries.CancelScheduledRemindersByOrg(ctx, sqlc.CancelScheduledRemindersByOrgParams{OrgID: orgID, UserID: userID})
}

func (s *Service) CancelForPersonalEvent(ctx context.Context, userID, eventID uuid.UUID) {
	refs, err := s.queries.ListScheduledRemindersByPersonalEvent(ctx, sqlc.ListScheduledRemindersByPersonalEventParams{PersonalEventID: eventID, UserID: userID})
	if err == nil {
		s.deleteQueueTasks(ctx, refs)
	}
	_, _ = s.queries.CancelScheduledRemindersByPersonalEvent(ctx, sqlc.CancelScheduledRemindersByPersonalEventParams{PersonalEventID: eventID, UserID: userID})
}

func (s *Service) ListNotifications(ctx context.Context, userID uuid.UUID, filter ListNotificationsFilter) ([]NotificationDTO, response.Meta, error) {
	page := filter.Page
	if page < 1 {
		page = 1
	}
	perPage := filter.PerPage
	if perPage < 1 {
		perPage = 20
	} else if perPage > 100 {
		perPage = 100
	}
	offset := (page - 1) * perPage

	var unreadOnlyPtr *bool
	if filter.UnreadOnly {
		t := true
		unreadOnlyPtr = &t
	}

	total, err := s.queries.CountNotificationsByUser(ctx, sqlc.CountNotificationsByUserParams{
		UserID:     userID,
		UnreadOnly: unreadOnlyPtr,
	})
	if err != nil {
		return nil, response.Meta{}, err
	}

	rows, err := s.queries.ListNotificationsByUser(ctx, sqlc.ListNotificationsByUserParams{
		UserID:     userID,
		Limit:      int32(perPage),
		Offset:     int32(offset),
		UnreadOnly: unreadOnlyPtr,
	})
	if err != nil {
		return nil, response.Meta{}, err
	}

	items := make([]NotificationDTO, 0, len(rows))
	for _, row := range rows {
		items = append(items, NotificationFromModel(row))
	}

	totalPages := total / perPage
	if total%perPage != 0 {
		totalPages++
	}
	return items, response.Meta{
		Page:       int(page),
		PerPage:    int(perPage),
		Total:      int(total),
		TotalPages: int(totalPages),
	}, nil
}

func (s *Service) UnreadCount(ctx context.Context, userID uuid.UUID) (UnreadCountDTO, error) {
	count, err := s.queries.CountUnreadNotificationsByUser(ctx, userID)
	if err != nil {
		return UnreadCountDTO{}, err
	}
	return UnreadCountDTO{UnreadCount: count}, nil
}

func (s *Service) MarkRead(ctx context.Context, userID, notificationID uuid.UUID) (*NotificationDTO, error) {
	updated, err := s.queries.MarkNotificationRead(ctx, sqlc.MarkNotificationReadParams{
		ID:     notificationID,
		UserID: userID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotificationNotFound
		}
		return nil, err
	}
	dto := NotificationFromModel(updated)
	return &dto, nil
}

func (s *Service) MarkAllRead(ctx context.Context, userID uuid.UUID) (int64, error) {
	return s.queries.MarkAllNotificationsRead(ctx, userID)
}

func (s *Service) DeleteNotification(ctx context.Context, userID, notificationID uuid.UUID) error {
	rows, err := s.queries.SoftDeleteNotification(ctx, sqlc.SoftDeleteNotificationParams{
		ID:     notificationID,
		UserID: userID,
	})
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrNotificationNotFound
	}
	return nil
}

func (s *Service) GetPreferences(ctx context.Context, userID uuid.UUID) (*ReminderPreferencesDTO, error) {
	prefs, err := s.queries.EnsureUserReminderPreferences(ctx, userID)
	if err != nil {
		return nil, err
	}
	dto := ReminderPreferencesFromModel(prefs)
	return &dto, nil
}

func (s *Service) UpdatePreferences(ctx context.Context, userID uuid.UUID, req UpdateReminderPreferencesRequest) (*ReminderPreferencesDTO, error) {
	current, err := s.queries.EnsureUserReminderPreferences(ctx, userID)
	if err != nil {
		return nil, err
	}

	inAppEnabled := current.InAppEnabled
	if req.InAppEnabled != nil {
		inAppEnabled = *req.InAppEnabled
	}
	defaultOffset := current.DefaultOffsetMinutes
	if req.DefaultOffsetMinutes != nil {
		if *req.DefaultOffsetMinutes < 0 || *req.DefaultOffsetMinutes > 10080 {
			return nil, &ValidationError{
				Fields: []response.FieldError{{Field: "default_offset_minutes", Message: "Offset bawaan harus antara 0 hingga 10080 menit."}},
			}
		}
		defaultOffset = *req.DefaultOffsetMinutes
	}
	remindTasks := current.RemindTasks
	if req.RemindTasks != nil {
		remindTasks = *req.RemindTasks
	}
	remindExams := current.RemindExams
	if req.RemindExams != nil {
		remindExams = *req.RemindExams
	}
	remindAgendas := current.RemindOrgAgendas
	if req.RemindOrgAgendas != nil {
		remindAgendas = *req.RemindOrgAgendas
	}
	remindEvents := current.RemindPersonalEvents
	if req.RemindPersonalEvents != nil {
		remindEvents = *req.RemindPersonalEvents
	}

	updated, err := s.queries.UpdateUserReminderPreferences(ctx, sqlc.UpdateUserReminderPreferencesParams{
		UserID:               userID,
		InAppEnabled:         inAppEnabled,
		DefaultOffsetMinutes: defaultOffset,
		RemindTasks:          remindTasks,
		RemindExams:          remindExams,
		RemindOrgAgendas:     remindAgendas,
		RemindPersonalEvents: remindEvents,
	})
	if err != nil {
		return nil, err
	}
	dto := ReminderPreferencesFromModel(updated)
	return &dto, nil
}

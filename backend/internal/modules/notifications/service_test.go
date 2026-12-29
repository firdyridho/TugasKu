package notifications

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/firdyridho/pleriva/backend/internal/db/sqlc"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type stubQueue struct {
	enabled      bool
	enqueuedIDs  []uuid.UUID
	deletedTasks []string
}

func (q *stubQueue) Enabled() bool { return q.enabled }
func (q *stubQueue) EnqueueDispatch(_ context.Context, reminderID uuid.UUID, _ time.Time) (string, error) {
	q.enqueuedIDs = append(q.enqueuedIDs, reminderID)
	return "asynq-" + reminderID.String(), nil
}
func (q *stubQueue) DeleteScheduledTask(_ context.Context, taskID string) error {
	q.deletedTasks = append(q.deletedTasks, taskID)
	return nil
}
func (q *stubQueue) PingRedis(_ context.Context) (string, int64, error)             { return "ok", 1, nil }
func (q *stubQueue) StartWorker(_ func(context.Context, uuid.UUID) error) error { return nil }
func (q *stubQueue) Close() error                                               { return nil }

type stubNotifQuerier struct {
	sqlc.Querier
	taskRow       sqlc.GetTaskByIDRow
	reminder      sqlc.Reminder
	prefs         sqlc.UserReminderPreference
	createdNotif  int
	sentCount     int
	cancelledIDs  []uuid.UUID
	scheduledRefs []sqlc.ScheduledReminderRef
}

func (s *stubNotifQuerier) GetUserPreferences(_ context.Context, userID uuid.UUID) (sqlc.UserPreference, error) {
	return sqlc.UserPreference{UserID: userID, Timezone: "Asia/Jakarta"}, nil
}

func (s *stubNotifQuerier) GetTaskByID(_ context.Context, arg sqlc.GetTaskByIDParams) (sqlc.GetTaskByIDRow, error) {
	if s.taskRow.ID != arg.ID {
		return sqlc.GetTaskByIDRow{}, pgx.ErrNoRows
	}
	return s.taskRow, nil
}

func (s *stubNotifQuerier) CreateReminder(_ context.Context, arg sqlc.CreateReminderParams) (sqlc.Reminder, error) {
	s.reminder = sqlc.Reminder{
		ID:            uuid.New(),
		UserID:        arg.UserID,
		TaskID:        arg.TaskID,
		Title:         arg.Title,
		Message:       arg.Message,
		RemindAt:      arg.RemindAt,
		OffsetMinutes: arg.OffsetMinutes,
		Status:        "scheduled",
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}
	return s.reminder, nil
}

func (s *stubNotifQuerier) UpdateReminderAsynqTaskID(_ context.Context, arg sqlc.UpdateReminderAsynqTaskIDParams) error {
	s.reminder.AsynqTaskID = arg.AsynqTaskID
	return nil
}

func (s *stubNotifQuerier) GetReminderByIDForDispatch(_ context.Context, id uuid.UUID) (sqlc.Reminder, error) {
	if s.reminder.ID != id {
		return sqlc.Reminder{}, pgx.ErrNoRows
	}
	return s.reminder, nil
}

func (s *stubNotifQuerier) EnsureUserReminderPreferences(_ context.Context, _ uuid.UUID) (sqlc.UserReminderPreference, error) {
	return s.prefs, nil
}

func (s *stubNotifQuerier) CreateNotificationIdempotent(_ context.Context, arg sqlc.CreateNotificationIdempotentParams) (sqlc.Notification, error) {
	s.createdNotif++
	return sqlc.Notification{
		ID:         uuid.New(),
		UserID:     arg.UserID,
		ReminderID: arg.ReminderID,
		SourceType: arg.SourceType,
		SourceID:   arg.SourceID,
		Title:      arg.Title,
		Body:       arg.Body,
		CreatedAt:  time.Now(),
	}, nil
}

func (s *stubNotifQuerier) MarkReminderSent(_ context.Context, arg sqlc.MarkReminderSentParams) (int64, error) {
	s.sentCount++
	s.reminder.Status = "sent"
	return 1, nil
}

func (s *stubNotifQuerier) MarkReminderCancelled(_ context.Context, arg sqlc.MarkReminderCancelledParams) (int64, error) {
	s.cancelledIDs = append(s.cancelledIDs, arg.ID)
	s.reminder.Status = "cancelled"
	return 1, nil
}

func (s *stubNotifQuerier) ListScheduledRemindersByTask(_ context.Context, _ sqlc.ListScheduledRemindersByTaskParams) ([]sqlc.ScheduledReminderRef, error) {
	return s.scheduledRefs, nil
}

func (s *stubNotifQuerier) CancelScheduledRemindersByTask(_ context.Context, _ sqlc.CancelScheduledRemindersByTaskParams) (int64, error) {
	return int64(len(s.scheduledRefs)), nil
}

func TestCreateReminderSingleTargetValidation(t *testing.T) {
	svc := NewService(nil, &stubNotifQuerier{}, &stubQueue{enabled: true})
	userID := uuid.New()
	a := uuid.New().String()
	b := uuid.New().String()

	_, err := svc.CreateReminder(context.Background(), userID, CreateReminderRequest{
		TaskID: &a,
		ExamID: &b,
	})
	var valErr *ValidationError
	if !errors.As(err, &valErr) {
		t.Fatalf("expected ValidationError for multiple targets, got %v", err)
	}
}

func TestCreateReminderWithOffsetAndDispatch(t *testing.T) {
	userID := uuid.New()
	taskID := uuid.New()
	due := time.Now().UTC().Add(2 * time.Hour)
	q := &stubNotifQuerier{
		taskRow: sqlc.GetTaskByIDRow{
			ID:     taskID,
			UserID: userID,
			Title:  "Kumpulkan Makalah",
			Status: "todo",
			DueAt:  &due,
		},
		prefs: sqlc.UserReminderPreference{
			UserID:               userID,
			InAppEnabled:         true,
			DefaultOffsetMinutes: 30,
			RemindTasks:          true,
		},
	}
	mq := &stubQueue{enabled: true}
	svc := NewService(nil, q, mq)

	offset := int32(30)
	taskStr := taskID.String()
	created, err := svc.CreateReminder(context.Background(), userID, CreateReminderRequest{
		TaskID:        &taskStr,
		OffsetMinutes: &offset,
	})
	if err != nil {
		t.Fatalf("unexpected create error: %v", err)
	}
	if len(mq.enqueuedIDs) != 1 || mq.enqueuedIDs[0] != created.ID {
		t.Fatalf("expected reminder to be enqueued to Asynq, got %+v", mq.enqueuedIDs)
	}

	if err := svc.DispatchReminder(context.Background(), created.ID); err != nil {
		t.Fatalf("unexpected dispatch error: %v", err)
	}
	if q.createdNotif != 1 || q.sentCount != 1 {
		t.Fatalf("expected 1 notification & 1 mark sent, got notif=%d sent=%d", q.createdNotif, q.sentCount)
	}

	// Second dispatch should be a safe no-op because reminder is already sent.
	if err := svc.DispatchReminder(context.Background(), created.ID); err != nil {
		t.Fatalf("unexpected second dispatch error: %v", err)
	}
	if q.createdNotif != 1 {
		t.Fatalf("expected idempotent no-op on already sent reminder, got %d", q.createdNotif)
	}
}

func TestDispatchCancelsWhenTargetCompletedOrPrefDisabled(t *testing.T) {
	userID := uuid.New()
	taskID := uuid.New()
	remID := uuid.New()
	q := &stubNotifQuerier{
		taskRow: sqlc.GetTaskByIDRow{
			ID:     taskID,
			UserID: userID,
			Title:  "Tugas Selesai",
			Status: "completed",
		},
		reminder: sqlc.Reminder{
			ID:     remID,
			UserID: userID,
			TaskID: uuid.NullUUID{UUID: taskID, Valid: true},
			Status: "scheduled",
		},
		prefs: sqlc.UserReminderPreference{
			UserID:       userID,
			InAppEnabled: true,
			RemindTasks:  true,
		},
	}
	svc := NewService(nil, q, &stubQueue{enabled: true})
	if err := svc.DispatchReminder(context.Background(), remID); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if q.createdNotif != 0 || len(q.cancelledIDs) != 1 {
		t.Fatalf("expected reminder to cancel without notification, got created=%d cancelled=%d", q.createdNotif, len(q.cancelledIDs))
	}
}

func TestCancelForTaskDeletesAsynqTasks(t *testing.T) {
	userID := uuid.New()
	taskID := uuid.New()
	taskIDStr := "rem:abc"
	q := &stubNotifQuerier{
		scheduledRefs: []sqlc.ScheduledReminderRef{
			{ID: uuid.New(), AsynqTaskID: &taskIDStr},
		},
	}
	mq := &stubQueue{enabled: true}
	svc := NewService(nil, q, mq)
	svc.CancelForTask(context.Background(), userID, taskID)
	if len(mq.deletedTasks) != 1 || mq.deletedTasks[0] != "rem:abc" {
		t.Fatalf("expected Asynq pending task deletion, got %+v", mq.deletedTasks)
	}
}

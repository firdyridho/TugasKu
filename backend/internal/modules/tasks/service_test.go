package tasks

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/firdyridho/pleriva/backend/internal/db/sqlc"
	"github.com/google/uuid"
)

func TestValidateCreateTask(t *testing.T) {
	dueDate := "2026-12-30"
	dueAt := time.Now().UTC().Add(24 * time.Hour)
	courseID := uuid.New()
	orgID := uuid.New()

	t.Run("valid minimal inbox capture requires only title", func(t *testing.T) {
		prio, status, parsedDate, errs := ValidateCreateTask(CreateTaskRequest{
			Title:  "Catat ide makalah",
			Status: "inbox",
		})
		if len(errs) != 0 {
			t.Fatalf("expected 0 errors, got %+v", errs)
		}
		if prio != "medium" || status != "inbox" || parsedDate.Valid {
			t.Fatalf("unexpected defaults: prio=%s status=%s dateValid=%v", prio, status, parsedDate.Valid)
		}
	})

	t.Run("rejects empty title", func(t *testing.T) {
		_, _, _, errs := ValidateCreateTask(CreateTaskRequest{Title: "   "})
		if len(errs) == 0 {
			t.Fatalf("expected validation error for empty title")
		}
	})

	t.Run("rejects due_date and due_at set simultaneously", func(t *testing.T) {
		_, _, _, errs := ValidateCreateTask(CreateTaskRequest{
			Title:   "Tugas bentrok deadline",
			DueDate: &dueDate,
			DueAt:   &dueAt,
		})
		if len(errs) == 0 {
			t.Fatalf("expected error when both due_date and due_at are provided")
		}
	})

	t.Run("rejects course_id and org_id set simultaneously", func(t *testing.T) {
		_, _, _, errs := ValidateCreateTask(CreateTaskRequest{
			Title:    "Tugas ganda",
			CourseID: &courseID,
			OrgID:    &orgID,
		})
		if len(errs) == 0 {
			t.Fatalf("expected error when both course_id and org_id are provided")
		}
	})
}

func TestValidateWorkSessionWindow(t *testing.T) {
	now := time.Now().UTC()

	if _, errs := ValidateWorkSessionWindow(now, now.Add(time.Hour), ""); len(errs) != 0 {
		t.Fatalf("expected valid work session window, got %+v", errs)
	}
	if _, errs := ValidateWorkSessionWindow(now, now, "planned"); len(errs) == 0 {
		t.Fatalf("expected error when end_at == start_at")
	}
	if _, errs := ValidateWorkSessionWindow(now.Add(time.Hour), now, "planned"); len(errs) == 0 {
		t.Fatalf("expected error when end_at < start_at")
	}
}

func TestOptionalUnmarshalDistinguishesNullAndOmitted(t *testing.T) {
	var req UpdateTaskRequest
	raw := []byte(`{"notes":"catatan baru","due_date":null}`)
	if err := json.Unmarshal(raw, &req); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}

	if req.Title.Set {
		t.Fatalf("expected Title.Set to be false when omitted")
	}
	if !req.Notes.Set || req.Notes.Value == nil || *req.Notes.Value != "catatan baru" {
		t.Fatalf("expected Notes to be set to 'catatan baru'")
	}
	if !req.DueDate.Set || req.DueDate.Value != nil {
		t.Fatalf("expected DueDate.Set=true and DueDate.Value=nil for explicit null")
	}
}

type stubCompleteQuerier struct {
	sqlc.Querier
	taskID               uuid.UUID
	userID               uuid.UUID
	cancelSessionsCalled bool
}

func (s *stubCompleteQuerier) CompleteTask(_ context.Context, arg sqlc.CompleteTaskParams) (sqlc.Task, error) {
	now := time.Now().UTC()
	return sqlc.Task{
		ID:          arg.ID,
		UserID:      arg.UserID,
		Title:       "Makalah",
		Priority:    "medium",
		Status:      "completed",
		CompletedAt: &now,
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil
}

func (s *stubCompleteQuerier) CancelFuturePlannedWorkSessionsByTask(_ context.Context, arg sqlc.CancelFuturePlannedWorkSessionsByTaskParams) (int64, error) {
	if arg.TaskID == s.taskID && arg.UserID == s.userID {
		s.cancelSessionsCalled = true
		return 2, nil
	}
	return 0, nil
}

func (s *stubCompleteQuerier) SyncMonthlyChecklistsByTaskStatus(_ context.Context, _ sqlc.SyncMonthlyChecklistsByTaskStatusParams) error {
	return nil
}

func (s *stubCompleteQuerier) GetTaskByID(_ context.Context, arg sqlc.GetTaskByIDParams) (sqlc.GetTaskByIDRow, error) {
	now := time.Now().UTC()
	return sqlc.GetTaskByIDRow{
		ID:          arg.ID,
		UserID:      arg.UserID,
		Title:       "Makalah",
		Priority:    "medium",
		Status:      "completed",
		CompletedAt: &now,
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil
}

func TestCompleteTaskCancelsFutureWorkSessions(t *testing.T) {
	taskID := uuid.New()
	userID := uuid.New()
	stub := &stubCompleteQuerier{taskID: taskID, userID: userID}
	svc := NewService(nil, stub)

	res, err := svc.completeWithQuerier(context.Background(), stub, userID, taskID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !stub.cancelSessionsCalled {
		t.Fatalf("expected CancelFuturePlannedWorkSessionsByTask to be invoked")
	}
	if res.Task.Status != "completed" || res.CancelledFutureSessions != 2 {
		t.Fatalf("unexpected result: status=%s cancelled=%d", res.Task.Status, res.CancelledFutureSessions)
	}
}

type stubCourseTaskQuerier struct {
	sqlc.Querier
	courseID      uuid.UUID
	kuliahCatID   uuid.UUID
	capturedCatID uuid.NullUUID
}

func (s *stubCourseTaskQuerier) GetCourseByID(_ context.Context, arg sqlc.GetCourseByIDParams) (sqlc.GetCourseByIDRow, error) {
	return sqlc.GetCourseByIDRow{ID: arg.ID, UserID: arg.UserID, Title: "Algoritma"}, nil
}

func (s *stubCourseTaskQuerier) GetCategoryBySlugOrNameForUser(_ context.Context, arg sqlc.GetCategoryBySlugOrNameForUserParams) (sqlc.Category, error) {
	return sqlc.Category{ID: s.kuliahCatID, UserID: arg.UserID, Name: "Kuliah"}, nil
}

func (s *stubCourseTaskQuerier) CreateTask(_ context.Context, arg sqlc.CreateTaskParams) (sqlc.Task, error) {
	s.capturedCatID = arg.CategoryID
	now := time.Now().UTC()
	return sqlc.Task{
		ID:         arg.ID,
		UserID:     arg.UserID,
		CategoryID: arg.CategoryID,
		CourseID:   arg.CourseID,
		Title:      arg.Title,
		Priority:   arg.Priority,
		Status:     arg.Status,
		CreatedAt:  now,
		UpdatedAt:  now,
	}, nil
}

func (s *stubCourseTaskQuerier) GetTaskByID(_ context.Context, arg sqlc.GetTaskByIDParams) (sqlc.GetTaskByIDRow, error) {
	now := time.Now().UTC()
	return sqlc.GetTaskByIDRow{
		ID:         arg.ID,
		UserID:     arg.UserID,
		CategoryID: s.capturedCatID,
		CourseID:   uuid.NullUUID{UUID: s.courseID, Valid: true},
		Title:      "Tugas 1",
		Priority:   "medium",
		Status:     "todo",
		CreatedAt:  now,
		UpdatedAt:  now,
	}, nil
}

func TestCreateCourseTaskAutoAssignsKuliahCategory(t *testing.T) {
	courseID := uuid.New()
	kuliahCatID := uuid.New()
	stub := &stubCourseTaskQuerier{courseID: courseID, kuliahCatID: kuliahCatID}
	svc := NewService(nil, stub)

	dto, err := svc.Create(context.Background(), uuid.New(), CreateTaskRequest{
		Title:    "Tugas 1",
		CourseID: &courseID,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !stub.capturedCatID.Valid || stub.capturedCatID.UUID != kuliahCatID {
		t.Fatalf("expected Kuliah category %s to be auto-assigned, got %+v", kuliahCatID, stub.capturedCatID)
	}
	if dto.CategoryID == nil || *dto.CategoryID != kuliahCatID {
		t.Fatalf("expected returned DTO to include auto-assigned CategoryID")
	}
}

type stubConvertGoalQuerier struct {
	sqlc.Querier
	taskID         uuid.UUID
	goalCreated    bool
	archivedCalled bool
	deletedCalled  bool
}

func (s *stubConvertGoalQuerier) GetTaskByID(_ context.Context, arg sqlc.GetTaskByIDParams) (sqlc.GetTaskByIDRow, error) {
	return sqlc.GetTaskByIDRow{
		ID:     arg.ID,
		UserID: arg.UserID,
		Title:  "Riset Beasiswa LPDP",
		Status: "inbox",
	}, nil
}

func (s *stubConvertGoalQuerier) CreateGoal(_ context.Context, arg sqlc.CreateGoalParams) (sqlc.Goal, error) {
	s.goalCreated = true
	return sqlc.Goal{
		ID:           arg.ID,
		UserID:       arg.UserID,
		Title:        arg.Title,
		GoalType:     arg.GoalType,
		ProgressMode: arg.ProgressMode,
		Status:       arg.Status,
	}, nil
}

func (s *stubConvertGoalQuerier) ArchiveTask(_ context.Context, arg sqlc.ArchiveTaskParams) (sqlc.Task, error) {
	s.archivedCalled = arg.Archived
	return sqlc.Task{ID: arg.ID, UserID: arg.UserID}, nil
}

func (s *stubConvertGoalQuerier) SoftDeleteTask(_ context.Context, _ sqlc.SoftDeleteTaskParams) (int64, error) {
	s.deletedCalled = true
	return 1, nil
}

func (s *stubConvertGoalQuerier) AutoUnlinkMonthlyChecklistsByTask(_ context.Context, _ sqlc.AutoUnlinkMonthlyChecklistsByTaskParams) error {
	return nil
}

func TestConvertInboxTaskToGoal(t *testing.T) {
	taskID := uuid.New()
	stub := &stubConvertGoalQuerier{taskID: taskID}
	svc := NewService(nil, stub)

	res, err := svc.ConvertToGoal(context.Background(), uuid.New(), taskID, ConvertToGoalRequest{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !stub.goalCreated || !stub.archivedCalled || !stub.deletedCalled {
		t.Fatalf("expected goal created (%v) and inbox archived (%v) + deleted (%v)", stub.goalCreated, stub.archivedCalled, stub.deletedCalled)
	}
	if res.Title != "Riset Beasiswa LPDP" || res.ProgressMode != "milestone" {
		t.Fatalf("unexpected convert result: %+v", res)
	}
}

type stubHabitSyncHook struct {
	lastStatus string
	lastDate   string
}

func (h *stubHabitSyncHook) SyncFromTask(_ context.Context, _ uuid.UUID, _ uuid.UUID, dateStr, taskStatus string) error {
	h.lastDate = dateStr
	h.lastStatus = taskStatus
	return nil
}

type stubSyncFromHabitQuerier struct {
	sqlc.Querier
	linked      []sqlc.LinkedHabitTaskRow
	completedID uuid.UUID
	reopenedSt  string
}

func (s *stubSyncFromHabitQuerier) GetUserPreferences(_ context.Context, userID uuid.UUID) (sqlc.UserPreference, error) {
	return sqlc.UserPreference{UserID: userID, Timezone: "Asia/Jakarta"}, nil
}

func (s *stubSyncFromHabitQuerier) ListLinkedTasksByHabit(_ context.Context, _ sqlc.ListLinkedTasksByHabitParams) ([]sqlc.LinkedHabitTaskRow, error) {
	return s.linked, nil
}

func (s *stubSyncFromHabitQuerier) GetRecurrenceRuleByTaskID(_ context.Context, _ sqlc.GetRecurrenceRuleByTaskIDParams) (sqlc.RecurrenceRule, error) {
	return sqlc.RecurrenceRule{}, context.Canceled
}

func (s *stubSyncFromHabitQuerier) CompleteTask(_ context.Context, arg sqlc.CompleteTaskParams) (sqlc.Task, error) {
	s.completedID = arg.ID
	return sqlc.Task{ID: arg.ID, UserID: arg.UserID, Status: "completed"}, nil
}

func (s *stubSyncFromHabitQuerier) CancelFuturePlannedWorkSessionsByTask(_ context.Context, _ sqlc.CancelFuturePlannedWorkSessionsByTaskParams) (int64, error) {
	return 0, nil
}

func (s *stubSyncFromHabitQuerier) SyncMonthlyChecklistsByTaskStatus(_ context.Context, _ sqlc.SyncMonthlyChecklistsByTaskStatusParams) error {
	return nil
}

func (s *stubSyncFromHabitQuerier) ReopenTask(_ context.Context, arg sqlc.ReopenTaskParams) (sqlc.Task, error) {
	s.reopenedSt = arg.Status
	return sqlc.Task{ID: arg.ID, UserID: arg.UserID, Status: arg.Status}, nil
}

func TestSyncFromHabitUpdatesLinkedTasks(t *testing.T) {
	userID := uuid.New()
	habitID := uuid.New()
	taskID := uuid.New()
	loc, _ := time.LoadLocation("Asia/Jakarta")
	nowLocal := time.Now().In(loc)
	todayStr := nowLocal.Format("2006-01-02")

	q := &stubSyncFromHabitQuerier{
		linked: []sqlc.LinkedHabitTaskRow{
			{ID: taskID, Title: "Latihan Soal", Status: "todo"},
		},
	}
	svc := NewService(nil, q)

	if err := svc.SyncFromHabit(context.Background(), userID, habitID, todayStr, "in_progress"); err != nil {
		t.Fatalf("unexpected error syncing in_progress: %v", err)
	}
	if q.reopenedSt != "in_progress" {
		t.Fatalf("expected task reopened to in_progress, got %q", q.reopenedSt)
	}

	if err := svc.SyncFromHabit(context.Background(), userID, habitID, todayStr, "completed"); err != nil {
		t.Fatalf("unexpected error syncing completed: %v", err)
	}
	if q.completedID != taskID {
		t.Fatalf("expected task %s to be completed, got %s", taskID, q.completedID)
	}
}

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

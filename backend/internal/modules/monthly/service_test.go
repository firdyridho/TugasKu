package monthly

import (
	"context"
	"testing"

	"github.com/firdyridho/pleriva/backend/internal/db/sqlc"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func TestComputeChecklistProgress(t *testing.T) {
	t.Run("returns nil (N/A) when all items cancelled or archived or empty", func(t *testing.T) {
		active, comp, pct := ComputeChecklistProgress([]MonthlyChecklistItemDTO{
			{ID: uuid.New(), Status: "cancelled"},
			{ID: uuid.New(), Status: "archived"},
		})
		if active != 0 || comp != 0 || pct != nil {
			t.Fatalf("expected 0/0/nil, got %d/%d/%v", active, comp, pct)
		}
	})

	t.Run("excludes cancelled/archived and computes Completed Active / Total Active * 100", func(t *testing.T) {
		active, comp, pct := ComputeChecklistProgress([]MonthlyChecklistItemDTO{
			{ID: uuid.New(), Status: "completed"},
			{ID: uuid.New(), Status: "completed"},
			{ID: uuid.New(), Status: "pending"},
			{ID: uuid.New(), Status: "cancelled"},
		})
		if active != 3 || comp != 2 || pct == nil || *pct != 67 {
			t.Fatalf("expected 3/2/67%%, got %d/%d/%v", active, comp, pct)
		}
	})
}

type stubCarryForwardQuerier struct {
	sqlc.Querier
	srcPlanID     uuid.UUID
	srcGoalID     uuid.UUID
	srcItemKeep   uuid.UUID
	srcItemSkip   uuid.UUID
	createdLinks  []uuid.NullUUID
	createdOrigin uuid.NullUUID
}

func (s *stubCarryForwardQuerier) GetMonthlyGoalByID(_ context.Context, arg sqlc.GetMonthlyGoalByIDParams) (sqlc.GetMonthlyGoalByIDRow, error) {
	return sqlc.GetMonthlyGoalByIDRow{
		ID:            arg.ID,
		MonthlyPlanID: s.srcPlanID,
		UserID:        arg.UserID,
		Title:         "Skripsi Bab 1",
		Status:        "active",
	}, nil
}

func (s *stubCarryForwardQuerier) GetMonthlyPlanByYearMonth(_ context.Context, arg sqlc.GetMonthlyPlanByYearMonthParams) (sqlc.MonthlyPlan, error) {
	return sqlc.MonthlyPlan{}, pgx.ErrNoRows
}

func (s *stubCarryForwardQuerier) UpsertMonthlyPlan(_ context.Context, arg sqlc.UpsertMonthlyPlanParams) (sqlc.MonthlyPlan, error) {
	return sqlc.MonthlyPlan{ID: arg.ID, UserID: arg.UserID, Year: arg.Year, Month: arg.Month}, nil
}

func (s *stubCarryForwardQuerier) CreateMonthlyGoal(_ context.Context, arg sqlc.CreateMonthlyGoalParams) (sqlc.MonthlyGoal, error) {
	s.createdOrigin = arg.OriginMonthlyGoalID
	return sqlc.MonthlyGoal{ID: arg.ID, MonthlyPlanID: arg.MonthlyPlanID, UserID: arg.UserID, OriginMonthlyGoalID: arg.OriginMonthlyGoalID, Title: arg.Title, Status: arg.Status}, nil
}

func (s *stubCarryForwardQuerier) ListMonthlyChecklistItemsByGoal(_ context.Context, _ sqlc.ListMonthlyChecklistItemsByGoalParams) ([]sqlc.GetMonthlyChecklistItemByIDRow, error) {
	return []sqlc.GetMonthlyChecklistItemByIDRow{
		{ID: s.srcItemKeep, MonthlyGoalID: s.srcGoalID, LinkedTaskID: uuid.NullUUID{UUID: uuid.New(), Valid: true}, Title: "Baca 5 jurnal", Status: "in_progress"},
		{ID: s.srcItemSkip, MonthlyGoalID: s.srcGoalID, LinkedTaskID: uuid.NullUUID{Valid: false}, Title: "Revisi minor", Status: "completed"},
	}, nil
}

func (s *stubCarryForwardQuerier) CreateMonthlyChecklistItem(_ context.Context, arg sqlc.CreateMonthlyChecklistItemParams) (sqlc.MonthlyChecklistItem, error) {
	s.createdLinks = append(s.createdLinks, arg.LinkedTaskID)
	return sqlc.MonthlyChecklistItem{ID: arg.ID, MonthlyGoalID: arg.MonthlyGoalID, LinkedTaskID: arg.LinkedTaskID, Title: arg.Title, Status: arg.Status}, nil
}

func (s *stubCarryForwardQuerier) GetMonthlyChecklistItemByID(_ context.Context, arg sqlc.GetMonthlyChecklistItemByIDParams) (sqlc.GetMonthlyChecklistItemByIDRow, error) {
	return sqlc.GetMonthlyChecklistItemByIDRow{ID: arg.ID, Title: "Baca 5 jurnal", Status: "pending"}, nil
}

func TestCarryForwardClonesOnlySelectedItemsWithoutTaskLink(t *testing.T) {
	srcPlanID := uuid.New()
	srcGoalID := uuid.New()
	keepID := uuid.New()
	skipID := uuid.New()
	stub := &stubCarryForwardQuerier{
		srcPlanID:   srcPlanID,
		srcGoalID:   srcGoalID,
		srcItemKeep: keepID,
		srcItemSkip: skipID,
	}
	svc := NewService(nil, stub)

	res, err := svc.CarryForward(context.Background(), uuid.New(), srcGoalID, CarryForwardRequest{
		TargetYear:       2027,
		TargetMonth:      1,
		ChecklistItemIDs: []uuid.UUID{keepID},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !stub.createdOrigin.Valid || stub.createdOrigin.UUID != srcGoalID {
		t.Fatalf("expected origin_monthly_goal_id=%s, got %+v", srcGoalID, stub.createdOrigin)
	}
	if len(stub.createdLinks) != 1 || stub.createdLinks[0].Valid {
		t.Fatalf("expected exactly 1 cloned item with NULL linked_task_id, got %+v", stub.createdLinks)
	}
	if res.Title != "Skripsi Bab 1" {
		t.Fatalf("unexpected carried goal title: %q", res.Title)
	}
}

package goals

import (
	"context"
	"testing"

	"github.com/firdyridho/pleriva/backend/internal/db/sqlc"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

func TestComputeProgressPercentAllModes(t *testing.T) {
	target := 100.0
	if got := ComputeProgressPercent("milestone", 4, 3, 0, nil, 0); got != 75 {
		t.Fatalf("expected 75%% for 3/4 milestones, got %d", got)
	}
	if got := ComputeProgressPercent("milestone", 0, 0, 0, nil, 0); got != 0 {
		t.Fatalf("expected 0%% when 0 active milestones, got %d", got)
	}
	if got := ComputeProgressPercent("numeric", 0, 0, 42.5, &target, 0); got != 43 {
		t.Fatalf("expected 43%% for 42.5/100 numeric, got %d", got)
	}
	if got := ComputeProgressPercent("manual", 0, 0, 0, nil, 80); got != 80 {
		t.Fatalf("expected 80%% for manual, got %d", got)
	}
}

type stubParentHierarchyQuerier struct {
	sqlc.Querier
	grandParentID uuid.UUID
	childGoalID   uuid.UUID
}

func (s *stubParentHierarchyQuerier) GetGoalByID(_ context.Context, arg sqlc.GetGoalByIDParams) (sqlc.GetGoalByIDRow, error) {
	if arg.ID == s.childGoalID {
		return sqlc.GetGoalByIDRow{
			ID:           s.childGoalID,
			UserID:       arg.UserID,
			ParentGoalID: uuid.NullUUID{UUID: s.grandParentID, Valid: true},
		}, nil
	}
	return sqlc.GetGoalByIDRow{
		ID:     arg.ID,
		UserID: arg.UserID,
	}, nil
}

func TestGoalMaxTwoLevelsHierarchy(t *testing.T) {
	userID := uuid.New()
	grand := uuid.New()
	child := uuid.New()
	svc := NewService(&stubParentHierarchyQuerier{grandParentID: grand, childGoalID: child})

	// Reject 3rd level (parent already has a parent)
	_, err := svc.Create(context.Background(), userID, CreateGoalRequest{
		Title:        "Cucu Goal",
		ParentGoalID: &child,
		ProgressMode: "milestone",
	})
	if err == nil {
		t.Fatalf("expected validation error for 3rd level goal nesting")
	}

	// Reject missing target_value in numeric mode and manual > 100
	errs := ValidateGoalSpec("Goal Numerik", "custom", "not_started", "numeric", pgtype.Date{}, pgtype.Date{}, 10, nil, 105)
	if len(errs) < 2 {
		t.Fatalf("expected >=2 errors, got %+v", errs)
	}
}

package recurrence

import (
	"context"
	"testing"
	"time"

	"github.com/firdyridho/pleriva/backend/internal/db/sqlc"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

func jakartaLoc() *time.Location {
	return time.FixedZone("WIB", 7*3600)
}

func datePG(iso string) pgtype.Date {
	t, _ := time.Parse("2006-01-02", iso)
	return pgtype.Date{Time: t, Valid: true}
}

func TestProjectOccurrencesDailyAndCount(t *testing.T) {
	loc := jakartaLoc()
	anchor := time.Date(2026, 12, 1, 0, 0, 0, 0, loc)
	wStart := time.Date(2026, 12, 1, 0, 0, 0, 0, loc)
	wEnd := time.Date(2026, 12, 20, 0, 0, 0, 0, loc)
	maxOcc := int64(4)

	res := ProjectOccurrences(anchor, wStart, wEnd, RuleSpec{
		ID:             uuid.New(),
		Frequency:      "daily",
		IntervalCount:  2,
		EndType:        "count",
		MaxOccurrences: &maxOcc,
	}, nil, loc)

	want := []string{"2026-12-01", "2026-12-03", "2026-12-05", "2026-12-07"}
	if len(res) != len(want) {
		t.Fatalf("expected %d occurrences, got %d (%+v)", len(want), len(res), res)
	}
	for i, w := range want {
		if res[i].EffectiveDate != w {
			t.Fatalf("idx %d: expected %s, got %s", i, w, res[i].EffectiveDate)
		}
	}
}

func TestProjectOccurrencesWeeklyMultiDayAndUntilDate(t *testing.T) {
	loc := jakartaLoc()
	// Anchor Wednesday Dec 2, 2026
	anchor := time.Date(2026, 12, 2, 0, 0, 0, 0, loc)
	wStart := time.Date(2026, 12, 1, 0, 0, 0, 0, loc)
	wEnd := time.Date(2026, 12, 31, 0, 0, 0, 0, loc)
	until := time.Date(2026, 12, 20, 0, 0, 0, 0, loc)

	res := ProjectOccurrences(anchor, wStart, wEnd, RuleSpec{
		ID:            uuid.New(),
		Frequency:     "weekly",
		IntervalCount: 2,
		Weekdays:      []string{"monday", "wednesday"},
		EndType:       "until_date",
		UntilDate:     &until,
	}, nil, loc)

	// Week 0 (Mon Nov 30 - Sun Dec 6): Mon Nov 30 < anchor skipped; Wed Dec 2 included
	// Week 2 (Mon Dec 14 - Sun Dec 20): Mon Dec 14 & Wed Dec 16 included
	want := []string{"2026-12-02", "2026-12-14", "2026-12-16"}
	if len(res) != len(want) {
		t.Fatalf("expected %v, got %+v", want, res)
	}
	for i, w := range want {
		if res[i].EffectiveDate != w {
			t.Fatalf("idx %d: expected %s, got %s", i, w, res[i].EffectiveDate)
		}
	}
}

func TestProjectOccurrencesMonthlyEndOfMonthClamping(t *testing.T) {
	loc := jakartaLoc()
	anchor := time.Date(2026, 1, 31, 0, 0, 0, 0, loc)
	wStart := time.Date(2026, 1, 1, 0, 0, 0, 0, loc)
	wEnd := time.Date(2026, 5, 31, 0, 0, 0, 0, loc)
	dom := int16(31)

	res := ProjectOccurrences(anchor, wStart, wEnd, RuleSpec{
		ID:            uuid.New(),
		Frequency:     "monthly",
		IntervalCount: 1,
		DayOfMonth:    &dom,
		EndType:       "never",
	}, nil, loc)

	want := []string{"2026-01-31", "2026-02-28", "2026-03-31", "2026-04-30", "2026-05-31"}
	if len(res) != len(want) {
		t.Fatalf("expected %v, got %+v", want, res)
	}
	for i, w := range want {
		if res[i].EffectiveDate != w {
			t.Fatalf("idx %d: expected %s, got %s", i, w, res[i].EffectiveDate)
		}
	}
}

func TestProjectOccurrencesAppliesSkippedAndModifiedExceptions(t *testing.T) {
	loc := jakartaLoc()
	ruleID := uuid.New()
	anchor := time.Date(2026, 12, 1, 0, 0, 0, 0, loc)
	wStart := time.Date(2026, 12, 1, 0, 0, 0, 0, loc)
	wEnd := time.Date(2026, 12, 4, 0, 0, 0, 0, loc)
	ovTitle := "Digeser ke tgl 5"

	excs := []sqlc.RecurrenceException{
		{
			RuleID:         ruleID,
			OccurrenceDate: datePG("2026-12-02"),
			ExceptionType:  "skipped",
		},
		{
			RuleID:         ruleID,
			OccurrenceDate: datePG("2026-12-03"),
			ExceptionType:  "modified",
			OverrideTitle:  &ovTitle,
			OverrideDate:   datePG("2026-12-04"),
		},
	}

	res := ProjectOccurrences(anchor, wStart, wEnd, RuleSpec{
		ID:            ruleID,
		Frequency:     "daily",
		IntervalCount: 1,
		EndType:       "never",
	}, excs, loc)

	if len(res) != 3 {
		t.Fatalf("expected 3 visible items (Dec 2 skipped), got %+v", res)
	}
	if res[1].OccurrenceDate != "2026-12-03" || res[1].EffectiveDate != "2026-12-04" || res[1].OverrideTitle == nil || *res[1].OverrideTitle != ovTitle {
		t.Fatalf("expected modified occurrence Dec 3 moved to Dec 4, got %+v", res[1])
	}
}

type stubRecurrenceQuerier struct {
	sqlc.Querier
	rules      map[uuid.UUID]sqlc.RecurrenceRule
	tasks      map[uuid.UUID]sqlc.Task
	exceptions map[string]sqlc.RecurrenceException
}

func (s *stubRecurrenceQuerier) GetUserPreferences(_ context.Context, userID uuid.UUID) (sqlc.UserPreference, error) {
	return sqlc.UserPreference{UserID: userID, Timezone: "Asia/Jakarta"}, nil
}

func (s *stubRecurrenceQuerier) GetRecurrenceRuleByID(_ context.Context, arg sqlc.GetRecurrenceRuleByIDParams) (sqlc.RecurrenceRule, error) {
	r := s.rules[arg.ID]
	return r, nil
}

func (s *stubRecurrenceQuerier) GetTaskByID(_ context.Context, arg sqlc.GetTaskByIDParams) (sqlc.GetTaskByIDRow, error) {
	tsk := s.tasks[arg.ID]
	return sqlc.GetTaskByIDRow{
		ID:       tsk.ID,
		UserID:   tsk.UserID,
		Title:    tsk.Title,
		Priority: tsk.Priority,
		Status:   tsk.Status,
		DueDate:  tsk.DueDate,
	}, nil
}

func (s *stubRecurrenceQuerier) DeleteRecurrenceExceptionsFromDate(_ context.Context, _ sqlc.DeleteRecurrenceExceptionsFromDateParams) error {
	return nil
}

func (s *stubRecurrenceQuerier) UpdateRecurrenceRule(_ context.Context, arg sqlc.UpdateRecurrenceRuleParams) (sqlc.RecurrenceRule, error) {
	r := s.rules[arg.ID]
	r.EndType = arg.EndType
	r.UntilDate = arg.UntilDate
	r.MaxOccurrences = arg.MaxOccurrences
	s.rules[arg.ID] = r
	return r, nil
}

func (s *stubRecurrenceQuerier) CreateTask(_ context.Context, arg sqlc.CreateTaskParams) (sqlc.Task, error) {
	tsk := sqlc.Task{
		ID:       arg.ID,
		UserID:   arg.UserID,
		Title:    arg.Title,
		Priority: arg.Priority,
		Status:   arg.Status,
		DueDate:  arg.DueDate,
	}
	s.tasks[tsk.ID] = tsk
	return tsk, nil
}

func (s *stubRecurrenceQuerier) CreateRecurrenceRule(_ context.Context, arg sqlc.CreateRecurrenceRuleParams) (sqlc.RecurrenceRule, error) {
	r := sqlc.RecurrenceRule{
		ID:             arg.ID,
		UserID:         arg.UserID,
		TaskID:         arg.TaskID,
		Frequency:      arg.Frequency,
		IntervalCount:  arg.IntervalCount,
		Weekdays:       arg.Weekdays,
		EndType:        arg.EndType,
		UntilDate:      arg.UntilDate,
		MaxOccurrences: arg.MaxOccurrences,
	}
	s.rules[r.ID] = r
	return r, nil
}

func (s *stubRecurrenceQuerier) UpsertRecurrenceException(_ context.Context, arg sqlc.UpsertRecurrenceExceptionParams) (sqlc.RecurrenceException, error) {
	ex := sqlc.RecurrenceException{
		ID:             arg.ID,
		RuleID:         arg.RuleID,
		UserID:         arg.UserID,
		OccurrenceDate: arg.OccurrenceDate,
		ExceptionType:  arg.ExceptionType,
		OverrideTitle:  arg.OverrideTitle,
		OverrideStatus: arg.OverrideStatus,
	}
	s.exceptions[arg.OccurrenceDate.Time.Format("2006-01-02")] = ex
	return ex, nil
}

func TestHandleOccurrenceActionThisOnlyAndThisAndFollowing(t *testing.T) {
	userID := uuid.New()
	taskID := uuid.New()
	ruleID := uuid.New()

	q := &stubRecurrenceQuerier{
		rules: map[uuid.UUID]sqlc.RecurrenceRule{
			ruleID: {
				ID:            ruleID,
				UserID:        userID,
				TaskID:        uuid.NullUUID{UUID: taskID, Valid: true},
				Frequency:     "weekly",
				IntervalCount: 1,
				Weekdays:      []byte(`["monday"]`),
				EndType:       "never",
			},
		},
		tasks: map[uuid.UUID]sqlc.Task{
			taskID: {
				ID:       taskID,
				UserID:   userID,
				Title:    "Review Mingguan",
				Priority: "medium",
				Status:   "todo",
				DueDate:  datePG("2026-12-07"),
			},
		},
		exceptions: map[string]sqlc.RecurrenceException{},
	}

	svc := NewService(nil, q)

	// 1. this_only skip
	resOnly, err := svc.HandleOccurrenceAction(context.Background(), userID, ruleID, "2026-12-14", OccurrenceActionRequest{
		Scope:  "this_only",
		Action: "skip",
	})
	if err != nil {
		t.Fatalf("this_only failed: %v", err)
	}
	if resOnly.Exception == nil || resOnly.Exception.ExceptionType != "skipped" {
		t.Fatalf("expected skipped exception, got %+v", resOnly)
	}

	// 2. this_and_following modify from 2026-12-21
	newTitle := "Review Akhir Tahun"
	resSplit, err := svc.HandleOccurrenceAction(context.Background(), userID, ruleID, "2026-12-21", OccurrenceActionRequest{
		Scope:  "this_and_following",
		Action: "modify",
		Override: &OccurrenceOverride{
			Title: &newTitle,
		},
	})
	if err != nil {
		t.Fatalf("this_and_following modify failed: %v", err)
	}
	oldRule := q.rules[ruleID]
	if oldRule.EndType != "until_date" || !oldRule.UntilDate.Valid || oldRule.UntilDate.Time.Format("2006-01-02") != "2026-12-20" {
		t.Fatalf("expected old rule truncated to 2026-12-20, got %+v", oldRule)
	}
	if resSplit.NewEntityID == nil || resSplit.NewRuleID == nil {
		t.Fatalf("expected split task & rule IDs, got %+v", resSplit)
	}
	if q.tasks[*resSplit.NewEntityID].Title != newTitle {
		t.Fatalf("expected split task title %q, got %q", newTitle, q.tasks[*resSplit.NewEntityID].Title)
	}
}

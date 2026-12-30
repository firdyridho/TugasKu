package habits

import (
	"context"
	"testing"
	"time"

	"github.com/firdyridho/pleriva/backend/internal/db/sqlc"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

func pgDate(d time.Time) pgtype.Date {
	return pgtype.Date{Time: d, Valid: true}
}

func TestValidateHabitSpecAndWindow(t *testing.T) {
	today := time.Date(2026, 12, 29, 0, 0, 0, 0, time.UTC)

	t.Run("requires target_value > 0 for measurable", func(t *testing.T) {
		_, errs := ValidateHabitSpec("Baca Buku", "measurable", "daily", nil, nil, nil)
		if len(errs) == 0 {
			t.Fatalf("expected error for missing target_value")
		}
	})

	t.Run("rejects >30 days back and future date for logs", func(t *testing.T) {
		tooOld := today.AddDate(0, 0, -31).Format("2006-01-02")
		if _, err := ValidateHabitDateWindow(&tooOld, today, false); err == nil {
			t.Fatalf("expected error for 31 days ago")
		}
		future := today.AddDate(0, 0, 1).Format("2006-01-02")
		if _, err := ValidateHabitDateWindow(&future, today, false); err == nil {
			t.Fatalf("expected error for future date")
		}
		edge30 := today.AddDate(0, 0, -30).Format("2006-01-02")
		if _, err := ValidateHabitDateWindow(&edge30, today, false); err != nil {
			t.Fatalf("expected 30 days ago to be allowed, got %+v", err)
		}
	})
}

func TestComputeHabitMetricsBusinessRules(t *testing.T) {
	// Tuesday 2026-12-29
	today := time.Date(2026, 12, 29, 0, 0, 0, 0, time.UTC)
	target := 30.0
	quota := int32(2)

	t.Run("measurable multi-log aggregation preserves >100% and rest_day keeps daily_streak while skip_day breaks it", func(t *testing.T) {
		logs := []sqlc.HabitLog{
			{ID: uuid.New(), LogDate: pgDate(today), Value: 20},
			{ID: uuid.New(), LogDate: pgDate(today), Value: 25},                    // 45/30 = 150%
			{ID: uuid.New(), LogDate: pgDate(today.AddDate(0, 0, -2)), Value: 30}, // Dec 27 (Dec 28 is rest_day)
		}
		exceptions := []sqlc.HabitScheduleException{
			{ID: uuid.New(), ExceptionDate: pgDate(today.AddDate(0, 0, -1)), ExceptionType: "rest_day"},
			{ID: uuid.New(), ExceptionDate: pgDate(today.AddDate(0, 0, -3)), ExceptionType: "skip_day"},
		}
		m := ComputeHabitMetrics("measurable", "daily", &target, nil, nil, exceptions, logs, today, "monday")
		if m.TodayValue != 45 || m.TodayPercent != 150 || !m.TodayCompleted {
			t.Fatalf("expected aggregated 45 (150%% completed), got val=%.1f pct=%d done=%v", m.TodayValue, m.TodayPercent, m.TodayCompleted)
		}
		if m.DailyStreak != 2 {
			t.Fatalf("expected daily_streak=2 (Dec 29 + Dec 27 across Dec 28 rest_day, broken by Dec 26 skip_day), got %d", m.DailyStreak)
		}
	})

	t.Run("weekly_quota counts unique days and skip_day does NOT break weekly_streak when quota met", func(t *testing.T) {
		// Current week starting Monday Dec 28: Dec 28 + Dec 29 met (2 unique days == quota 2)
		// Previous week starting Monday Dec 21: Dec 21 skip_day, Dec 22 & Dec 24 met (2 unique days == quota 2)
		logs := []sqlc.HabitLog{
			{ID: uuid.New(), LogDate: pgDate(today), Value: 1},
			{ID: uuid.New(), LogDate: pgDate(today), Value: 1}, // duplicate same day still 1 unique day
			{ID: uuid.New(), LogDate: pgDate(today.AddDate(0, 0, -1)), Value: 1},
			{ID: uuid.New(), LogDate: pgDate(today.AddDate(0, 0, -5)), Value: 1}, // Dec 24
			{ID: uuid.New(), LogDate: pgDate(today.AddDate(0, 0, -7)), Value: 1}, // Dec 22
		}
		exceptions := []sqlc.HabitScheduleException{
			{ID: uuid.New(), ExceptionDate: pgDate(today.AddDate(0, 0, -8)), ExceptionType: "skip_day"}, // Dec 21 skipped
		}
		m := ComputeHabitMetrics("binary", "weekly_quota", nil, &quota, nil, exceptions, logs, today, "monday")
		if m.WeekUniqueDays != 2 {
			t.Fatalf("expected 2 unique days this week, got %d", m.WeekUniqueDays)
		}
		if m.WeeklyStreak != 2 {
			t.Fatalf("expected weekly_streak=2 despite skip_day last week, got %d", m.WeeklyStreak)
		}
	})
}

type stubTaskSyncHook struct {
	calls []string
}

func (h *stubTaskSyncHook) SyncFromHabit(_ context.Context, _ uuid.UUID, _ uuid.UUID, dateStr, habitStatus string) error {
	h.calls = append(h.calls, dateStr+":"+habitStatus)
	return nil
}

type stubHabitStatusQuerier struct {
	sqlc.Querier
	habit       sqlc.GetHabitByIDRow
	logs        []sqlc.HabitLog
	upserted    string
	deletedLogs bool
	deletedSt   bool
}

func (s *stubHabitStatusQuerier) GetUserPreferences(_ context.Context, userID uuid.UUID) (sqlc.UserPreference, error) {
	return sqlc.UserPreference{UserID: userID, Timezone: "Asia/Jakarta", WeekStart: "monday"}, nil
}

func (s *stubHabitStatusQuerier) GetHabitByID(_ context.Context, arg sqlc.GetHabitByIDParams) (sqlc.GetHabitByIDRow, error) {
	return s.habit, nil
}

func (s *stubHabitStatusQuerier) ListHabitLogsByHabit(_ context.Context, _ sqlc.ListHabitLogsByHabitParams) ([]sqlc.HabitLog, error) {
	return s.logs, nil
}

func (s *stubHabitStatusQuerier) CreateHabitLog(_ context.Context, arg sqlc.CreateHabitLogParams) (sqlc.HabitLog, error) {
	l := sqlc.HabitLog{ID: arg.ID, HabitID: arg.HabitID, UserID: arg.UserID, LogDate: arg.LogDate, Value: arg.Value}
	s.logs = append(s.logs, l)
	return l, nil
}

func (s *stubHabitStatusQuerier) DeleteHabitLogsByHabitAndDate(_ context.Context, _ sqlc.DeleteHabitLogsByHabitAndDateParams) error {
	s.deletedLogs = true
	s.logs = nil
	return nil
}

func (s *stubHabitStatusQuerier) UpsertHabitDailyState(_ context.Context, arg sqlc.UpsertHabitDailyStateParams) (sqlc.HabitDailyState, error) {
	s.upserted = arg.Status
	return sqlc.HabitDailyState{HabitID: arg.HabitID, UserID: arg.UserID, StateDate: arg.StateDate, Status: arg.Status}, nil
}

func (s *stubHabitStatusQuerier) DeleteHabitDailyState(_ context.Context, _ sqlc.DeleteHabitDailyStateParams) error {
	s.deletedSt = true
	s.upserted = ""
	return nil
}

func TestHabitTimeWindowAndDailyStateSync(t *testing.T) {
	sStart := "08:00"
	sEnd := "07:00"
	if _, _, errs := validateOptionalTimeWindow(&sStart, &sEnd); len(errs) == 0 {
		t.Fatalf("expected error when end_time <= start_time")
	}
	if _, _, errs := validateOptionalTimeWindow(&sStart, nil); len(errs) == 0 {
		t.Fatalf("expected error when only start_time provided")
	}
	goodEnd := "09:00"
	st, et, errs := validateOptionalTimeWindow(&sStart, &goodEnd)
	if len(errs) != 0 || !st.Valid || !et.Valid {
		t.Fatalf("expected valid time window, got errs=%+v", errs)
	}

	userID := uuid.New()
	habitID := uuid.New()
	q := &stubHabitStatusQuerier{
		habit: sqlc.GetHabitByIDRow{
			ID:           habitID,
			UserID:       userID,
			Title:        "Deep Work",
			HabitType:    "binary",
			ScheduleType: "daily",
		},
	}
	hook := &stubTaskSyncHook{}
	svc := NewService(nil, q)
	svc.SetTaskSyncHook(hook)

	if _, err := svc.SetDailyStatus(context.Background(), userID, habitID, SetHabitDailyStatusRequest{Status: "in_progress"}); err != nil {
		t.Fatalf("unexpected error setting in_progress: %v", err)
	}
	if q.upserted != "in_progress" {
		t.Fatalf("expected upserted=in_progress, got %q", q.upserted)
	}
	if _, err := svc.SetDailyStatus(context.Background(), userID, habitID, SetHabitDailyStatusRequest{Status: "completed"}); err != nil {
		t.Fatalf("unexpected error setting completed: %v", err)
	}
	if len(q.logs) != 1 || q.upserted != "completed" {
		t.Fatalf("expected binary log created & completed state, logs=%d state=%q", len(q.logs), q.upserted)
	}
	if len(hook.calls) != 2 {
		t.Fatalf("expected 2 TaskSyncHook calls, got %+v", hook.calls)
	}
}

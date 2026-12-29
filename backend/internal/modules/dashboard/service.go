package dashboard

import (
	"context"
	"math"
	"time"

	"github.com/firdyridho/pleriva/backend/internal/db/sqlc"
	"github.com/firdyridho/pleriva/backend/internal/modules/calendar"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type Service struct {
	queries     sqlc.Querier
	calendarSvc *calendar.Service
}

func NewService(queries sqlc.Querier, calendarSvc *calendar.Service) *Service {
	return &Service{
		queries:     queries,
		calendarSvc: calendarSvc,
	}
}

func shortDayLabelID(wd time.Weekday) string {
	switch wd {
	case time.Monday:
		return "Sen"
	case time.Tuesday:
		return "Sel"
	case time.Wednesday:
		return "Rab"
	case time.Thursday:
		return "Kam"
	case time.Friday:
		return "Jum"
	case time.Saturday:
		return "Sab"
	default:
		return "Min"
	}
}

func ComputeTaskCompletionPercent(completed, totalTracked int64) int {
	if totalTracked <= 0 {
		return 0
	}
	return int(math.Round(float64(completed) * 100.0 / float64(totalTracked)))
}

func (s *Service) GetSummary(ctx context.Context, userID uuid.UUID) (*DashboardSummaryDTO, error) {
	loc, tzName := s.calendarSvc.LoadUserLocation(ctx, userID)
	nowLocal := time.Now().In(loc)
	today := time.Date(nowLocal.Year(), nowLocal.Month(), nowLocal.Day(), 0, 0, 0, 0, loc)
	todayStr := today.Format("2006-01-02")

	// 1. Real-time counters
	counts, err := s.queries.GetDashboardCounts(ctx, userID)
	if err != nil {
		return nil, err
	}
	stats := DashboardStatsDTO{
		ActiveOrgsCount:       counts.ActiveOrgsCount,
		IncompleteTasksCount:  counts.IncompleteTasksCount,
		ActiveCoursesCount:    counts.ActiveCoursesCount,
		CompletedTasksCount:   counts.CompletedTasksCount,
		TotalTrackedTasks:     counts.TotalTrackedTasksCount,
		TaskCompletionPercent: ComputeTaskCompletionPercent(counts.CompletedTasksCount, counts.TotalTrackedTasksCount),
	}

	// 2. Last 7 days Bar Chart data (today-6d .. today)
	start7 := today.AddDate(0, 0, -6)
	end7Local := time.Date(today.Year(), today.Month(), today.Day(), 23, 59, 59, 0, loc)

	completedTimestamps, err := s.queries.ListCompletedTaskTimestampsInRange(ctx, sqlc.ListCompletedTaskTimestampsInRangeParams{
		UserID:  userID,
		StartAt: start7.UTC(),
		EndAt:   end7Local.UTC(),
	})
	if err != nil {
		return nil, err
	}
	taskDoneByDay := make(map[string]int, 7)
	for _, ts := range completedTimestamps {
		if ts == nil {
			continue
		}
		dayKey := ts.In(loc).Format("2006-01-02")
		taskDoneByDay[dayKey]++
	}

	includeArchivedHabits := false
	habits, err := s.queries.ListHabitsByUser(ctx, sqlc.ListHabitsByUserParams{
		UserID:          userID,
		IncludeArchived: &includeArchivedHabits,
	})
	if err != nil {
		return nil, err
	}
	habitLogs, err := s.queries.ListHabitLogsByUser(ctx, sqlc.ListHabitLogsByUserParams{
		UserID:   userID,
		FromDate: pgtype.Date{Time: start7, Valid: true},
	})
	if err != nil {
		return nil, err
	}
	logSumByHabitDate := make(map[uuid.UUID]map[string]float64)
	for _, l := range habitLogs {
		if !l.LogDate.Valid {
			continue
		}
		dk := l.LogDate.Time.Format("2006-01-02")
		if _, ok := logSumByHabitDate[l.HabitID]; !ok {
			logSumByHabitDate[l.HabitID] = make(map[string]float64)
		}
		logSumByHabitDate[l.HabitID][dk] += l.Value
	}

	weeklyRhythm := make([]WeeklyRhythmDayDTO, 0, 7)
	for i := 0; i < 7; i++ {
		d := start7.AddDate(0, 0, i)
		dk := d.Format("2006-01-02")
		habitsCompleted := 0
		for _, h := range habits {
			val := logSumByHabitDate[h.ID][dk]
			if h.HabitType == "binary" {
				if val >= 1 {
					habitsCompleted++
				}
			} else if h.HabitType == "measurable" && h.TargetValue != nil && *h.TargetValue > 0 && val >= *h.TargetValue {
				habitsCompleted++
			}
		}
		weeklyRhythm = append(weeklyRhythm, WeeklyRhythmDayDTO{
			Date:            dk,
			Label:           shortDayLabelID(d.Weekday()),
			TasksCompleted:  taskDoneByDay[dk],
			HabitsCompleted: habitsCompleted,
		})
	}

	// 3. Active Tasks Category Distribution (Donut Chart)
	catRows, err := s.queries.ListActiveTasksCategoryDistribution(ctx, userID)
	if err != nil {
		return nil, err
	}
	var totalCatTasks int64
	for _, r := range catRows {
		totalCatTasks += r.TaskCount
	}
	catDist := make([]CategoryDistributionDTO, 0, len(catRows))
	for _, r := range catRows {
		var catID *uuid.UUID
		if r.CategoryID.Valid {
			id := r.CategoryID.UUID
			catID = &id
		}
		pct := 0
		if totalCatTasks > 0 {
			pct = int(math.Round(float64(r.TaskCount) * 100.0 / float64(totalCatTasks)))
		}
		catDist = append(catDist, CategoryDistributionDTO{
			CategoryID:   catID,
			CategoryName: r.CategoryName,
			ColorHex:     r.ColorHex,
			Count:        r.TaskCount,
			Percent:      pct,
		})
	}

	// 4. Today Schedule (reusing calendar aggregator across class, session, routine, org agenda, personal event, exam)
	todaySchedule, err := s.calendarSvc.Aggregate(ctx, userID, todayStr, todayStr, calendar.CalendarFilters{
		ActivityTypes: []string{
			"class_session",
			"work_session",
			"weekly_routine",
			"org_agenda",
			"personal_event",
			"exam",
		},
	})
	if err != nil {
		return nil, err
	}

	// 5. Top 5 Upcoming Deadlines
	deadlineRows, err := s.queries.ListUpcomingTaskDeadlines(ctx, sqlc.ListUpcomingTaskDeadlinesParams{
		UserID: userID,
		Tz:     tzName,
	})
	if err != nil {
		return nil, err
	}
	deadlines := make([]UpcomingDeadlineDTO, 0, len(deadlineRows))
	for _, r := range deadlineRows {
		var catID *uuid.UUID
		if r.CategoryID.Valid {
			id := r.CategoryID.UUID
			catID = &id
		}
		var dueDateStr *string
		if r.DueDate.Valid {
			s := r.DueDate.Time.Format("2006-01-02")
			dueDateStr = &s
		}
		deadlines = append(deadlines, UpcomingDeadlineDTO{
			ID:               r.ID,
			Title:            r.Title,
			Status:           r.Status,
			Priority:         r.Priority,
			DueDate:          dueDateStr,
			DueAt:            r.DueAt,
			CategoryID:       catID,
			CategoryName:     r.CategoryName,
			CategoryColorHex: r.CategoryColorHex,
			CourseTitle:      r.CourseTitle,
			OrgName:          r.OrgName,
		})
	}

	return &DashboardSummaryDTO{
		TodayDate:            todayStr,
		Timezone:             tzName,
		Stats:                stats,
		WeeklyRhythm:         weeklyRhythm,
		CategoryDistribution: catDist,
		TodaySchedule:        todaySchedule,
		UpcomingDeadlines:    deadlines,
	}, nil
}

package dashboard

import (
	"time"

	"github.com/firdyridho/pleriva/backend/internal/modules/calendar"
	"github.com/google/uuid"
)

type DashboardStatsDTO struct {
	ActiveOrgsCount       int64 `json:"active_orgs_count"`
	IncompleteTasksCount  int64 `json:"incomplete_tasks_count"`
	ActiveCoursesCount    int64 `json:"active_courses_count"`
	CompletedTasksCount   int64 `json:"completed_tasks_count"`
	TotalTrackedTasks     int64 `json:"total_tracked_tasks"`
	TaskCompletionPercent int   `json:"task_completion_percent"`
}

type WeeklyRhythmDayDTO struct {
	Date            string `json:"date"`
	Label           string `json:"label"`
	TasksCompleted  int    `json:"tasks_completed"`
	HabitsCompleted int    `json:"habits_completed"`
}

type CategoryDistributionDTO struct {
	CategoryID   *uuid.UUID `json:"category_id"`
	CategoryName string     `json:"category_name"`
	ColorHex     string     `json:"color_hex"`
	Count        int64      `json:"count"`
	Percent      int        `json:"percent"`
}

type UpcomingDeadlineDTO struct {
	ID               uuid.UUID  `json:"id"`
	Title            string     `json:"title"`
	Status           string     `json:"status"`
	Priority         string     `json:"priority"`
	DueDate          *string    `json:"due_date"`
	DueAt            *time.Time `json:"due_at"`
	CategoryID       *uuid.UUID `json:"category_id"`
	CategoryName     *string    `json:"category_name"`
	CategoryColorHex *string    `json:"category_color_hex"`
	CourseTitle      *string    `json:"course_title"`
	OrgName          *string    `json:"org_name"`
}

type DashboardSummaryDTO struct {
	TodayDate            string                     `json:"today_date"`
	Timezone             string                     `json:"timezone"`
	Stats                DashboardStatsDTO          `json:"stats"`
	WeeklyRhythm         []WeeklyRhythmDayDTO       `json:"weekly_rhythm"`
	CategoryDistribution []CategoryDistributionDTO  `json:"category_distribution"`
	TodaySchedule        []calendar.CalendarItemDTO `json:"today_schedule"`
	UpcomingDeadlines    []UpcomingDeadlineDTO      `json:"upcoming_deadlines"`
}

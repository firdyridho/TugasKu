package habits

import (
	"bytes"
	"encoding/json"
	"time"

	"github.com/firdyridho/pleriva/backend/internal/db/sqlc"
	"github.com/google/uuid"
)

type Optional[T any] struct {
	Set   bool
	Value *T
}

func (o *Optional[T]) UnmarshalJSON(data []byte) error {
	o.Set = true
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		o.Value = nil
		return nil
	}
	var v T
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	o.Value = &v
	return nil
}

type ScheduleDayDTO struct {
	DayOfWeek string `json:"day_of_week"`
	IsRestDay bool   `json:"is_rest_day"`
}

type HabitExceptionDTO struct {
	ID            uuid.UUID `json:"id"`
	HabitID       uuid.UUID `json:"habit_id"`
	ExceptionDate string    `json:"exception_date"`
	ExceptionType string    `json:"exception_type"`
	Notes         *string   `json:"notes"`
}

type HabitLogDTO struct {
	ID        uuid.UUID `json:"id"`
	HabitID   uuid.UUID `json:"habit_id"`
	LogDate   string    `json:"log_date"`
	Value     float64   `json:"value"`
	Notes     *string   `json:"notes"`
	CreatedAt time.Time `json:"created_at"`
}

type DailySummaryDTO struct {
	Date          string  `json:"date"`
	TotalValue    float64 `json:"total_value"`
	Percent       int     `json:"percent"`
	IsCompleted   bool    `json:"is_completed"`
	Status        string  `json:"status"`
	IsScheduled   bool    `json:"is_scheduled"`
	ExceptionID   *string `json:"exception_id,omitempty"`
	ExceptionType *string `json:"exception_type,omitempty"`
}

type LinkedHabitTaskDTO struct {
	ID      uuid.UUID `json:"id"`
	Title   string    `json:"title"`
	Status  string    `json:"status"`
	DueDate *string   `json:"due_date"`
}

type HabitDTO struct {
	ID               uuid.UUID            `json:"id"`
	CategoryID       *uuid.UUID           `json:"category_id"`
	CategoryName     *string              `json:"category_name"`
	CategoryColorHex *string              `json:"category_color_hex"`
	Title            string               `json:"title"`
	HabitType        string               `json:"habit_type"`
	ScheduleType     string               `json:"schedule_type"`
	TargetValue      *float64             `json:"target_value"`
	Unit             *string              `json:"unit"`
	WeeklyQuota      *int32               `json:"weekly_quota"`
	StartTime        *string              `json:"start_time"`
	EndTime          *string              `json:"end_time"`
	Notes            *string              `json:"notes"`
	ArchivedAt       *time.Time           `json:"archived_at"`
	CreatedAt        time.Time            `json:"created_at"`
	UpdatedAt        time.Time            `json:"updated_at"`
	ScheduleDays     []ScheduleDayDTO     `json:"schedule_days"`
	LinkedTasks      []LinkedHabitTaskDTO `json:"linked_tasks"`
	DailyStreak      int                  `json:"daily_streak"`
	WeeklyStreak     int                  `json:"weekly_streak"`
	WeekUniqueDays   int                  `json:"week_unique_days"`
	TodayValue       float64              `json:"today_value"`
	TodayPercent     int                  `json:"today_percent"`
	TodayCompleted   bool                 `json:"today_completed"`
	TodayStatus      string               `json:"today_status"`
	TodayScheduled   bool                 `json:"today_scheduled"`
	TodayException   *HabitExceptionDTO   `json:"today_exception"`
}

type HabitDetailDTO struct {
	HabitDTO
	RecentDays []DailySummaryDTO   `json:"recent_days"`
	Logs       []HabitLogDTO       `json:"logs"`
	Exceptions []HabitExceptionDTO `json:"exceptions"`
}

type CreateHabitRequest struct {
	Title        string           `json:"title"`
	CategoryID   *uuid.UUID       `json:"category_id"`
	HabitType    string           `json:"habit_type"`
	ScheduleType string           `json:"schedule_type"`
	TargetValue  *float64         `json:"target_value"`
	Unit         *string          `json:"unit"`
	WeeklyQuota  *int32           `json:"weekly_quota"`
	StartTime    *string          `json:"start_time"`
	EndTime      *string          `json:"end_time"`
	LinkedTaskID *uuid.UUID       `json:"linked_task_id"`
	Notes        *string          `json:"notes"`
	ScheduleDays []ScheduleDayDTO `json:"schedule_days"`
}

type UpdateHabitRequest struct {
	Title        Optional[string]           `json:"title"`
	CategoryID   Optional[uuid.UUID]        `json:"category_id"`
	HabitType    Optional[string]           `json:"habit_type"`
	ScheduleType Optional[string]           `json:"schedule_type"`
	TargetValue  Optional[float64]          `json:"target_value"`
	Unit         Optional[string]           `json:"unit"`
	WeeklyQuota  Optional[int32]            `json:"weekly_quota"`
	StartTime    Optional[string]           `json:"start_time"`
	EndTime      Optional[string]           `json:"end_time"`
	LinkedTaskID Optional[uuid.UUID]        `json:"linked_task_id"`
	Notes        Optional[string]           `json:"notes"`
	ScheduleDays *[]ScheduleDayDTO          `json:"schedule_days"`
}

type SetHabitDailyStatusRequest struct {
	Date   *string `json:"date"`
	Status string  `json:"status"`
}

type HabitDailyStatusDTO struct {
	HabitID uuid.UUID `json:"habit_id"`
	Date    string    `json:"date"`
	Status  string    `json:"status"`
}

type ArchiveHabitRequest struct {
	Archived bool `json:"archived"`
}

type CreateHabitLogRequest struct {
	LogDate *string  `json:"log_date"`
	Value   *float64 `json:"value"`
	Notes   *string  `json:"notes"`
}

type CreateHabitExceptionRequest struct {
	ExceptionDate string  `json:"exception_date"`
	ExceptionType string  `json:"exception_type"`
	Notes         *string `json:"notes"`
}

func nullUUIDPtr(n uuid.NullUUID) *uuid.UUID {
	if !n.Valid {
		return nil
	}
	v := n.UUID
	return &v
}

func LogFromModel(l sqlc.HabitLog) HabitLogDTO {
	dateStr := ""
	if l.LogDate.Valid {
		dateStr = l.LogDate.Time.Format("2006-01-02")
	}
	return HabitLogDTO{
		ID:        l.ID,
		HabitID:   l.HabitID,
		LogDate:   dateStr,
		Value:     l.Value,
		Notes:     l.Notes,
		CreatedAt: l.CreatedAt,
	}
}

func ExceptionFromModel(e sqlc.HabitScheduleException) HabitExceptionDTO {
	dateStr := ""
	if e.ExceptionDate.Valid {
		dateStr = e.ExceptionDate.Time.Format("2006-01-02")
	}
	return HabitExceptionDTO{
		ID:            e.ID,
		HabitID:       e.HabitID,
		ExceptionDate: dateStr,
		ExceptionType: e.ExceptionType,
		Notes:         e.Notes,
	}
}

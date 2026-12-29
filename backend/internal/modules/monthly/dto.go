package monthly

import (
	"bytes"
	"encoding/json"
	"math"
	"time"

	"github.com/firdyridho/pleriva/backend/internal/db/sqlc"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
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

type MonthlyChecklistItemDTO struct {
	ID               uuid.UUID  `json:"id"`
	MonthlyGoalID    uuid.UUID  `json:"monthly_goal_id"`
	LinkedTaskID     *uuid.UUID `json:"linked_task_id"`
	LinkedTaskTitle  *string    `json:"linked_task_title"`
	LinkedTaskStatus *string    `json:"linked_task_status"`
	Title            string     `json:"title"`
	Status           string     `json:"status"`
	UnlinkedReason   *string    `json:"unlinked_reason"`
	Position         int32      `json:"position"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

type MonthlyGoalDTO struct {
	ID                  uuid.UUID                 `json:"id"`
	MonthlyPlanID       uuid.UUID                 `json:"monthly_plan_id"`
	SectionID           *uuid.UUID                `json:"section_id"`
	GlobalGoalID        *uuid.UUID                `json:"global_goal_id"`
	GlobalGoalTitle     *string                   `json:"global_goal_title"`
	OriginMonthlyGoalID *uuid.UUID                `json:"origin_monthly_goal_id"`
	Title               string                    `json:"title"`
	Notes               *string                   `json:"notes"`
	TargetDate          *string                   `json:"target_date"`
	Status              string                    `json:"status"`
	ActiveTotal         int                       `json:"active_total"`
	CompletedActive     int                       `json:"completed_active"`
	ProgressPercent     *int                      `json:"progress_percent"`
	ChecklistItems      []MonthlyChecklistItemDTO `json:"checklist_items"`
	CreatedAt           time.Time                 `json:"created_at"`
	UpdatedAt           time.Time                 `json:"updated_at"`
}

type MonthlySectionDTO struct {
	ID            uuid.UUID `json:"id"`
	MonthlyPlanID uuid.UUID `json:"monthly_plan_id"`
	Title         string    `json:"title"`
	Position      int32     `json:"position"`
}

type MonthlyPlanDTO struct {
	ID        uuid.UUID           `json:"id"`
	Year      int16               `json:"year"`
	Month     int16               `json:"month"`
	MainFocus *string             `json:"main_focus"`
	Exists    bool                `json:"exists"`
	Sections  []MonthlySectionDTO `json:"sections"`
	Goals     []MonthlyGoalDTO    `json:"goals"`
	CreatedAt *time.Time          `json:"created_at"`
	UpdatedAt *time.Time          `json:"updated_at"`
}

type UpdateMonthlyPlanRequest struct {
	MainFocus Optional[string] `json:"main_focus"`
}

type CreateSectionRequest struct {
	Title    string `json:"title"`
	Position *int32 `json:"position"`
}

type UpdateSectionRequest struct {
	Title    Optional[string] `json:"title"`
	Position Optional[int32]  `json:"position"`
}

type CreateMonthlyGoalRequest struct {
	SectionID    *uuid.UUID `json:"section_id"`
	GlobalGoalID *uuid.UUID `json:"global_goal_id"`
	Title        string     `json:"title"`
	Notes        *string    `json:"notes"`
	TargetDate   *string    `json:"target_date"`
	Status       string     `json:"status"`
}

type UpdateMonthlyGoalRequest struct {
	SectionID    Optional[uuid.UUID] `json:"section_id"`
	GlobalGoalID Optional[uuid.UUID] `json:"global_goal_id"`
	Title        Optional[string]    `json:"title"`
	Notes        Optional[string]    `json:"notes"`
	TargetDate   Optional[string]    `json:"target_date"`
	Status       Optional[string]    `json:"status"`
}

type CarryForwardRequest struct {
	TargetYear       int16       `json:"target_year"`
	TargetMonth      int16       `json:"target_month"`
	Title            *string     `json:"title"`
	ChecklistItemIDs []uuid.UUID `json:"checklist_item_ids"`
}

type CreateChecklistRequest struct {
	Title    string `json:"title"`
	Status   string `json:"status"`
	Position *int32 `json:"position"`
}

type UpdateChecklistRequest struct {
	Title    Optional[string] `json:"title"`
	Status   Optional[string] `json:"status"`
	Position Optional[int32]  `json:"position"`
}

type LinkTaskRequest struct {
	TaskID *uuid.UUID `json:"task_id"`
}

type ConvertChecklistResultDTO struct {
	ChecklistItem MonthlyChecklistItemDTO `json:"checklist_item"`
	TaskID        uuid.UUID               `json:"task_id"`
	TaskTitle     string                  `json:"task_title"`
	TaskStatus    string                  `json:"task_status"`
}

func nullUUIDPtr(n uuid.NullUUID) *uuid.UUID {
	if !n.Valid {
		return nil
	}
	v := n.UUID
	return &v
}

func pgDatePtr(d pgtype.Date) *string {
	if !d.Valid {
		return nil
	}
	s := d.Time.Format("2006-01-02")
	return &s
}

// ComputeChecklistProgress implements PRD §7.4:
// Completed Active / Total Active * 100 (cancelled & archived excluded; nil -> "N/A" if 0 active).
func ComputeChecklistProgress(items []MonthlyChecklistItemDTO) (activeTotal, completedActive int, pct *int) {
	for _, item := range items {
		if item.Status == "cancelled" || item.Status == "archived" {
			continue
		}
		activeTotal++
		if item.Status == "completed" {
			completedActive++
		}
	}
	if activeTotal == 0 {
		return 0, 0, nil
	}
	val := int(math.Round((float64(completedActive) / float64(activeTotal)) * 100))
	return activeTotal, completedActive, &val
}

func MapTaskStatusToChecklist(taskStatus string) string {
	switch taskStatus {
	case "completed":
		return "completed"
	case "in_progress":
		return "in_progress"
	default:
		return "pending"
	}
}

func MapChecklistStatusToTask(checkStatus string) string {
	switch checkStatus {
	case "completed":
		return "completed"
	case "in_progress":
		return "in_progress"
	default:
		return "todo"
	}
}

func ChecklistFromRow(c sqlc.GetMonthlyChecklistItemByIDRow) MonthlyChecklistItemDTO {
	return MonthlyChecklistItemDTO{
		ID:               c.ID,
		MonthlyGoalID:    c.MonthlyGoalID,
		LinkedTaskID:     nullUUIDPtr(c.LinkedTaskID),
		LinkedTaskTitle:  c.LinkedTaskTitle,
		LinkedTaskStatus: c.LinkedTaskStatus,
		Title:            c.Title,
		Status:           c.Status,
		UnlinkedReason:   c.UnlinkedReason,
		Position:         c.Position,
		CreatedAt:        c.CreatedAt,
		UpdatedAt:        c.UpdatedAt,
	}
}

func GoalFromRow(g sqlc.GetMonthlyGoalByIDRow, items []MonthlyChecklistItemDTO) MonthlyGoalDTO {
	if items == nil {
		items = []MonthlyChecklistItemDTO{}
	}
	active, comp, pct := ComputeChecklistProgress(items)
	return MonthlyGoalDTO{
		ID:                  g.ID,
		MonthlyPlanID:       g.MonthlyPlanID,
		SectionID:           nullUUIDPtr(g.SectionID),
		GlobalGoalID:        nullUUIDPtr(g.GlobalGoalID),
		GlobalGoalTitle:     g.GlobalGoalTitle,
		OriginMonthlyGoalID: nullUUIDPtr(g.OriginMonthlyGoalID),
		Title:               g.Title,
		Notes:               g.Notes,
		TargetDate:          pgDatePtr(g.TargetDate),
		Status:              g.Status,
		ActiveTotal:         active,
		CompletedActive:     comp,
		ProgressPercent:     pct,
		ChecklistItems:      items,
		CreatedAt:           g.CreatedAt,
		UpdatedAt:           g.UpdatedAt,
	}
}

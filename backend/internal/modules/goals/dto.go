package goals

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

type MilestoneDTO struct {
	ID         uuid.UUID `json:"id"`
	GoalID     uuid.UUID `json:"goal_id"`
	Title      string    `json:"title"`
	TargetDate *string   `json:"target_date"`
	Status     string    `json:"status"`
	Position   int32     `json:"position"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type LinkedTaskSummaryDTO struct {
	ID             uuid.UUID `json:"id"`
	Title          string    `json:"title"`
	Status         string    `json:"status"`
	Priority       string    `json:"priority"`
	MilestoneID    *uuid.UUID `json:"milestone_id"`
	MilestoneTitle *string   `json:"milestone_title"`
	DueDate        *string   `json:"due_date"`
	DueAt          *time.Time `json:"due_at"`
}

type GoalDTO struct {
	ID                      uuid.UUID  `json:"id"`
	ParentGoalID            *uuid.UUID `json:"parent_goal_id"`
	ParentGoalTitle         *string    `json:"parent_goal_title"`
	CategoryID              *uuid.UUID `json:"category_id"`
	CategoryName            *string    `json:"category_name"`
	CategoryColorHex        *string    `json:"category_color_hex"`
	Title                   string     `json:"title"`
	Description             *string    `json:"description"`
	GoalType                string     `json:"goal_type"`
	StartDate               *string    `json:"start_date"`
	TargetDate              *string    `json:"target_date"`
	Status                  string     `json:"status"`
	ProgressMode            string     `json:"progress_mode"`
	CurrentValue            float64    `json:"current_value"`
	TargetValue             *float64   `json:"target_value"`
	ManualProgress          int16      `json:"manual_progress"`
	ProgressPercent         int        `json:"progress_percent"`
	ChildCount              int64      `json:"child_count"`
	MilestoneActiveTotal    int64      `json:"milestone_active_total"`
	MilestoneCompletedTotal int64      `json:"milestone_completed_total"`
	LinkedTasksCount        int64      `json:"linked_tasks_count"`
	ArchivedAt              *time.Time `json:"archived_at"`
	CreatedAt               time.Time  `json:"created_at"`
	UpdatedAt               time.Time  `json:"updated_at"`
}

type GoalDetailDTO struct {
	GoalDTO
	Milestones  []MilestoneDTO         `json:"milestones"`
	ChildGoals  []GoalDTO              `json:"child_goals"`
	LinkedTasks []LinkedTaskSummaryDTO `json:"linked_tasks"`
}

type CreateGoalRequest struct {
	Title          string     `json:"title"`
	ParentGoalID   *uuid.UUID `json:"parent_goal_id"`
	CategoryID     *uuid.UUID `json:"category_id"`
	Description    *string    `json:"description"`
	GoalType       string     `json:"goal_type"`
	StartDate      *string    `json:"start_date"`
	TargetDate     *string    `json:"target_date"`
	Status         string     `json:"status"`
	ProgressMode   string     `json:"progress_mode"`
	CurrentValue   *float64   `json:"current_value"`
	TargetValue    *float64   `json:"target_value"`
	ManualProgress *int16     `json:"manual_progress"`
}

type UpdateGoalRequest struct {
	Title          Optional[string]    `json:"title"`
	ParentGoalID   Optional[uuid.UUID] `json:"parent_goal_id"`
	CategoryID     Optional[uuid.UUID] `json:"category_id"`
	Description    Optional[string]    `json:"description"`
	GoalType       Optional[string]    `json:"goal_type"`
	StartDate      Optional[string]    `json:"start_date"`
	TargetDate     Optional[string]    `json:"target_date"`
	Status         Optional[string]    `json:"status"`
	ProgressMode   Optional[string]    `json:"progress_mode"`
	CurrentValue   Optional[float64]   `json:"current_value"`
	TargetValue    Optional[float64]   `json:"target_value"`
	ManualProgress Optional[int16]     `json:"manual_progress"`
}

type ArchiveGoalRequest struct {
	Archived bool `json:"archived"`
}

type CreateMilestoneRequest struct {
	Title      string  `json:"title"`
	TargetDate *string `json:"target_date"`
	Status     string  `json:"status"`
	Position   *int32  `json:"position"`
}

type UpdateMilestoneRequest struct {
	Title      Optional[string] `json:"title"`
	TargetDate Optional[string] `json:"target_date"`
	Status     Optional[string] `json:"status"`
	Position   Optional[int32]  `json:"position"`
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

func ComputeProgressPercent(mode string, activeMilestones, completedMilestones int64, current float64, target *float64, manual int16) int {
	switch mode {
	case "milestone":
		if activeMilestones <= 0 {
			return 0
		}
		pct := int(math.Round((float64(completedMilestones) / float64(activeMilestones)) * 100))
		if pct > 100 {
			return 100
		}
		if pct < 0 {
			return 0
		}
		return pct
	case "numeric":
		if target == nil || *target <= 0 {
			return 0
		}
		pct := int(math.Round((current / *target) * 100))
		if pct > 100 {
			return 100
		}
		if pct < 0 {
			return 0
		}
		return pct
	case "manual":
		if manual < 0 {
			return 0
		}
		if manual > 100 {
			return 100
		}
		return int(manual)
	default:
		return 0
	}
}

func GoalFromRow(g sqlc.GetGoalByIDRow) GoalDTO {
	return GoalDTO{
		ID:                      g.ID,
		ParentGoalID:            nullUUIDPtr(g.ParentGoalID),
		ParentGoalTitle:         g.ParentGoalTitle,
		CategoryID:              nullUUIDPtr(g.CategoryID),
		CategoryName:            g.CategoryName,
		CategoryColorHex:        g.CategoryColorHex,
		Title:                   g.Title,
		Description:             g.Description,
		GoalType:                g.GoalType,
		StartDate:               pgDatePtr(g.StartDate),
		TargetDate:              pgDatePtr(g.TargetDate),
		Status:                  g.Status,
		ProgressMode:            g.ProgressMode,
		CurrentValue:            g.CurrentValue,
		TargetValue:             g.TargetValue,
		ManualProgress:          g.ManualProgress,
		ProgressPercent:         ComputeProgressPercent(g.ProgressMode, g.MilestoneActiveTotal, g.MilestoneCompletedTotal, g.CurrentValue, g.TargetValue, g.ManualProgress),
		ChildCount:              g.ChildCount,
		MilestoneActiveTotal:    g.MilestoneActiveTotal,
		MilestoneCompletedTotal: g.MilestoneCompletedTotal,
		LinkedTasksCount:        g.LinkedTasksCount,
		ArchivedAt:              g.ArchivedAt,
		CreatedAt:               g.CreatedAt,
		UpdatedAt:               g.UpdatedAt,
	}
}

func MilestoneFromModel(m sqlc.GoalMilestone) MilestoneDTO {
	return MilestoneDTO{
		ID:         m.ID,
		GoalID:     m.GoalID,
		Title:      m.Title,
		TargetDate: pgDatePtr(m.TargetDate),
		Status:     m.Status,
		Position:   m.Position,
		CreatedAt:  m.CreatedAt,
		UpdatedAt:  m.UpdatedAt,
	}
}

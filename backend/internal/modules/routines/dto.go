package routines

import (
	"bytes"
	"encoding/json"
	"fmt"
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

type WeeklyRoutineDTO struct {
	ID               uuid.UUID  `json:"id"`
	CategoryID       *uuid.UUID `json:"category_id"`
	CategoryName     *string    `json:"category_name"`
	CategoryColorHex *string    `json:"category_color_hex"`
	Title            string     `json:"title"`
	Description      *string    `json:"description"`
	DayOfWeek        string     `json:"day_of_week"`
	StartTime        string     `json:"start_time"`
	EndTime          string     `json:"end_time"`
	Location         *string    `json:"location"`
	RoutineType      string     `json:"routine_type"`
	ColorHex         string     `json:"color_hex"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

type CreateRoutineRequest struct {
	Title       string     `json:"title"`
	CategoryID  *uuid.UUID `json:"category_id"`
	Description *string    `json:"description"`
	DayOfWeek   string     `json:"day_of_week"`
	StartTime   string     `json:"start_time"`
	EndTime     string     `json:"end_time"`
	Location    *string    `json:"location"`
	RoutineType string     `json:"routine_type"`
	ColorHex    string     `json:"color_hex"`
}

type UpdateRoutineRequest struct {
	Title       Optional[string]    `json:"title"`
	CategoryID  Optional[uuid.UUID] `json:"category_id"`
	Description Optional[string]    `json:"description"`
	DayOfWeek   Optional[string]    `json:"day_of_week"`
	StartTime   Optional[string]    `json:"start_time"`
	EndTime     Optional[string]    `json:"end_time"`
	Location    Optional[string]    `json:"location"`
	RoutineType Optional[string]    `json:"routine_type"`
	ColorHex    Optional[string]    `json:"color_hex"`
}

type CopyToTaskRequest struct {
	DueDate *string `json:"due_date"`
}

type CopiedTaskSummaryDTO struct {
	ID         uuid.UUID  `json:"id"`
	Title      string     `json:"title"`
	Status     string     `json:"status"`
	DueDate    *string    `json:"due_date"`
	CategoryID *uuid.UUID `json:"category_id"`
}

func FormatPGTime(t pgtype.Time) string {
	if !t.Valid {
		return ""
	}
	secs := t.Microseconds / 1_000_000
	return fmt.Sprintf("%02d:%02d", secs/3600, (secs%3600)/60)
}

func nullUUIDPtr(n uuid.NullUUID) *uuid.UUID {
	if !n.Valid {
		return nil
	}
	v := n.UUID
	return &v
}

func RoutineFromRow(r sqlc.GetWeeklyRoutineByIDRow) WeeklyRoutineDTO {
	return WeeklyRoutineDTO{
		ID:               r.ID,
		CategoryID:       nullUUIDPtr(r.CategoryID),
		CategoryName:     r.CategoryName,
		CategoryColorHex: r.CategoryColorHex,
		Title:            r.Title,
		Description:      r.Description,
		DayOfWeek:        r.DayOfWeek,
		StartTime:        FormatPGTime(r.StartTime),
		EndTime:          FormatPGTime(r.EndTime),
		Location:         r.Location,
		RoutineType:      r.RoutineType,
		ColorHex:         r.ColorHex,
		CreatedAt:        r.CreatedAt,
		UpdatedAt:        r.UpdatedAt,
	}
}

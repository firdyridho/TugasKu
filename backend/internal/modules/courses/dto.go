package courses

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

type CourseDTO struct {
	ID               uuid.UUID  `json:"id"`
	Title            string     `json:"title"`
	Lecturer         *string    `json:"lecturer"`
	DayOfWeek        string     `json:"day_of_week"`
	StartTime        string     `json:"start_time"`
	EndTime          string     `json:"end_time"`
	Room             *string    `json:"room"`
	ClassCode        *string    `json:"class_code"`
	Notes            *string    `json:"notes"`
	ColorHex         *string    `json:"color_hex"`
	ArchivedAt       *time.Time `json:"archived_at"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
	ActiveTasksCount int64      `json:"active_tasks_count"`
	UploadCount      int64      `json:"upload_count"`
	QuestionCount    int64      `json:"question_count"`
	UtsExamAt        *time.Time `json:"uts_exam_at"`
	UasExamAt        *time.Time `json:"uas_exam_at"`
}

type CourseExamDTO struct {
	ID          uuid.UUID  `json:"id"`
	CourseID    uuid.UUID  `json:"course_id"`
	ExamType    string     `json:"exam_type"`
	Title       string     `json:"title"`
	ExamAt      *time.Time `json:"exam_at"`
	Description *string    `json:"description"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type CourseDetailDTO struct {
	CourseDTO
	Exams []CourseExamDTO `json:"exams"`
}

type CreateCourseRequest struct {
	Title     string  `json:"title"`
	Lecturer  *string `json:"lecturer"`
	DayOfWeek string  `json:"day_of_week"`
	StartTime string  `json:"start_time"`
	EndTime   string  `json:"end_time"`
	Room      *string `json:"room"`
	ClassCode *string `json:"class_code"`
	Notes     *string `json:"notes"`
	ColorHex  *string `json:"color_hex"`
}

type UpdateCourseRequest struct {
	Title     Optional[string] `json:"title"`
	Lecturer  Optional[string] `json:"lecturer"`
	DayOfWeek Optional[string] `json:"day_of_week"`
	StartTime Optional[string] `json:"start_time"`
	EndTime   Optional[string] `json:"end_time"`
	Room      Optional[string] `json:"room"`
	ClassCode Optional[string] `json:"class_code"`
	Notes     Optional[string] `json:"notes"`
	ColorHex  Optional[string] `json:"color_hex"`
}

type ArchiveCourseRequest struct {
	Archived bool `json:"archived"`
}

type UpsertExamRequest struct {
	Title       string     `json:"title"`
	ExamAt      *time.Time `json:"exam_at"`
	Description *string    `json:"description"`
}

type ExamLinksRequest struct {
	UploadIDs   []uuid.UUID `json:"upload_ids"`
	QuestionIDs []uuid.UUID `json:"question_ids"`
}

type ExamLinksResultDTO struct {
	ExamID               uuid.UUID `json:"exam_id"`
	UpdatedUploadsCount  int       `json:"updated_uploads_count"`
	UpdatedQuestionsCount int      `json:"updated_questions_count"`
}

func FormatPGTime(t pgtype.Time) string {
	if !t.Valid {
		return ""
	}
	totalSecs := t.Microseconds / 1_000_000
	hours := totalSecs / 3600
	mins := (totalSecs % 3600) / 60
	return fmt.Sprintf("%02d:%02d", hours, mins)
}

func CourseFromModel(c sqlc.Course) CourseDTO {
	return CourseDTO{
		ID:         c.ID,
		Title:      c.Title,
		Lecturer:   c.Lecturer,
		DayOfWeek:  c.DayOfWeek,
		StartTime:  FormatPGTime(c.StartTime),
		EndTime:    FormatPGTime(c.EndTime),
		Room:       c.Room,
		ClassCode:  c.ClassCode,
		Notes:      c.Notes,
		ColorHex:   c.ColorHex,
		ArchivedAt: c.ArchivedAt,
		CreatedAt:  c.CreatedAt,
		UpdatedAt:  c.UpdatedAt,
	}
}

func CourseFromListRow(c sqlc.ListCoursesByUserRow) CourseDTO {
	return CourseDTO{
		ID:               c.ID,
		Title:            c.Title,
		Lecturer:         c.Lecturer,
		DayOfWeek:        c.DayOfWeek,
		StartTime:        FormatPGTime(c.StartTime),
		EndTime:          FormatPGTime(c.EndTime),
		Room:             c.Room,
		ClassCode:        c.ClassCode,
		Notes:            c.Notes,
		ColorHex:         c.ColorHex,
		ArchivedAt:       c.ArchivedAt,
		CreatedAt:        c.CreatedAt,
		UpdatedAt:        c.UpdatedAt,
		ActiveTasksCount: c.ActiveTasksCount,
		UtsExamAt:        c.UtsExamAt,
		UasExamAt:        c.UasExamAt,
	}
}

func CourseFromGetRow(c sqlc.GetCourseByIDRow) CourseDTO {
	return CourseDTO{
		ID:               c.ID,
		Title:            c.Title,
		Lecturer:         c.Lecturer,
		DayOfWeek:        c.DayOfWeek,
		StartTime:        FormatPGTime(c.StartTime),
		EndTime:          FormatPGTime(c.EndTime),
		Room:             c.Room,
		ClassCode:        c.ClassCode,
		Notes:            c.Notes,
		ColorHex:         c.ColorHex,
		ArchivedAt:       c.ArchivedAt,
		CreatedAt:        c.CreatedAt,
		UpdatedAt:        c.UpdatedAt,
		ActiveTasksCount: c.ActiveTasksCount,
		UploadCount:      c.UploadCount,
		QuestionCount:    c.QuestionCount,
	}
}

func ExamFromModel(e sqlc.CourseExam) CourseExamDTO {
	return CourseExamDTO{
		ID:          e.ID,
		CourseID:    e.CourseID,
		ExamType:    e.ExamType,
		Title:       e.Title,
		ExamAt:      e.ExamAt,
		Description: e.Description,
		CreatedAt:   e.CreatedAt,
		UpdatedAt:   e.UpdatedAt,
	}
}

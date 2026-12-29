package questions

import (
	"bytes"
	"encoding/json"
	"time"

	"github.com/firdyridho/pleriva/backend/internal/db/sqlc"
	"github.com/firdyridho/pleriva/backend/internal/shared/storage"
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

type StudyQuestionDTO struct {
	ID               uuid.UUID  `json:"id"`
	CourseID         *uuid.UUID `json:"course_id"`
	CourseTitle      *string    `json:"course_title"`
	OrgID            *uuid.UUID `json:"org_id"`
	OrgName          *string    `json:"org_name"`
	TaskID           *uuid.UUID `json:"task_id"`
	TaskTitle        *string    `json:"task_title"`
	ExamID           *uuid.UUID `json:"exam_id"`
	ExamType         *string    `json:"exam_type"`
	ExamTitle        *string    `json:"exam_title"`
	Title            string     `json:"title"`
	QuestionText     *string    `json:"question_text"`
	HasQuestionFile  bool       `json:"has_question_file"`
	QuestionFileName *string    `json:"question_file_name"`
	QuestionLink     *string    `json:"question_link"`
	QuestionLinkHost *string    `json:"question_link_label"`
	AnswerText       *string    `json:"answer_text"`
	HasAnswerFile    bool       `json:"has_answer_file"`
	AnswerFileName   *string    `json:"answer_file_name"`
	AnswerLink       *string    `json:"answer_link"`
	AnswerLinkHost   *string    `json:"answer_link_label"`
	Notes            *string    `json:"notes"`
	SourceRef        *string    `json:"source_ref"`
	Difficulty       string     `json:"difficulty"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

type ListQuestionsFilter struct {
	Page       int
	PerPage    int
	CourseID   string
	OrgID      string
	TaskID     string
	ExamID     string
	Scope      string
	Difficulty string
	Search     string
}

type CreateQuestionInput struct {
	CourseID     *uuid.UUID `json:"course_id"`
	OrgID        *uuid.UUID `json:"org_id"`
	TaskID       *uuid.UUID `json:"task_id"`
	ExamID       *uuid.UUID `json:"exam_id"`
	Title        string     `json:"title"`
	QuestionText *string    `json:"question_text"`
	QuestionLink *string    `json:"question_link"`
	AnswerText   *string    `json:"answer_text"`
	AnswerLink   *string    `json:"answer_link"`
	Notes        *string    `json:"notes"`
	SourceRef    *string    `json:"source_ref"`
	Difficulty   string     `json:"difficulty"`
	QuestionFile *storage.SavedFile
	AnswerFile   *storage.SavedFile
}

type UpdateQuestionRequest struct {
	Title              Optional[string]    `json:"title"`
	QuestionText       Optional[string]    `json:"question_text"`
	QuestionLink       Optional[string]    `json:"question_link"`
	AnswerText         Optional[string]    `json:"answer_text"`
	AnswerLink         Optional[string]    `json:"answer_link"`
	Notes              Optional[string]    `json:"notes"`
	SourceRef          Optional[string]    `json:"source_ref"`
	Difficulty         Optional[string]    `json:"difficulty"`
	TaskID             Optional[uuid.UUID] `json:"task_id"`
	ExamID             Optional[uuid.UUID] `json:"exam_id"`
	RemoveQuestionFile bool                `json:"remove_question_file"`
	RemoveAnswerFile   bool                `json:"remove_answer_file"`
	NewQuestionFile    *storage.SavedFile  `json:"-"`
	NewAnswerFile      *storage.SavedFile  `json:"-"`
}

type LinkTaskRequest struct {
	TaskID *uuid.UUID `json:"task_id"`
}

func nullUUIDPtr(n uuid.NullUUID) *uuid.UUID {
	if !n.Valid {
		return nil
	}
	v := n.UUID
	return &v
}

func labelPtr(raw *string) *string {
	if raw == nil || *raw == "" {
		return nil
	}
	lbl := storage.DetectPlatformLabel(*raw)
	if lbl == "" {
		return nil
	}
	return &lbl
}

func QuestionFromRow(q sqlc.GetStudyQuestionByIDRow) StudyQuestionDTO {
	return StudyQuestionDTO{
		ID:               q.ID,
		CourseID:         nullUUIDPtr(q.CourseID),
		CourseTitle:      q.CourseTitle,
		OrgID:            nullUUIDPtr(q.OrgID),
		OrgName:          q.OrgName,
		TaskID:           nullUUIDPtr(q.TaskID),
		TaskTitle:        q.TaskTitle,
		ExamID:           nullUUIDPtr(q.ExamID),
		ExamType:         q.ExamType,
		ExamTitle:        q.ExamTitle,
		Title:            q.Title,
		QuestionText:     q.QuestionText,
		HasQuestionFile:  q.QuestionFilePath != nil && *q.QuestionFilePath != "",
		QuestionFileName: q.QuestionFileName,
		QuestionLink:     q.QuestionLink,
		QuestionLinkHost: labelPtr(q.QuestionLink),
		AnswerText:       q.AnswerText,
		HasAnswerFile:    q.AnswerFilePath != nil && *q.AnswerFilePath != "",
		AnswerFileName:   q.AnswerFileName,
		AnswerLink:       q.AnswerLink,
		AnswerLinkHost:   labelPtr(q.AnswerLink),
		Notes:            q.Notes,
		SourceRef:        q.SourceRef,
		Difficulty:       q.Difficulty,
		CreatedAt:        q.CreatedAt,
		UpdatedAt:        q.UpdatedAt,
	}
}

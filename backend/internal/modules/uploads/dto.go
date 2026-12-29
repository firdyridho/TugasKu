package uploads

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

type ExtraLinkDTO struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

type UploadDTO struct {
	ID               uuid.UUID      `json:"id"`
	CourseID         *uuid.UUID     `json:"course_id"`
	CourseTitle      *string        `json:"course_title"`
	OrgID            *uuid.UUID     `json:"org_id"`
	OrgName          *string        `json:"org_name"`
	TaskID           *uuid.UUID     `json:"task_id"`
	TaskTitle        *string        `json:"task_title"`
	ExamID           *uuid.UUID     `json:"exam_id"`
	ExamType         *string        `json:"exam_type"`
	ExamTitle        *string        `json:"exam_title"`
	UploadType       string         `json:"upload_type"`
	Title            string         `json:"title"`
	OriginalFilename *string        `json:"original_filename"`
	HasFile          bool           `json:"has_file"`
	LinkURL          *string        `json:"link_url"`
	PlatformLabel    *string        `json:"platform_label"`
	Notes            *string        `json:"notes"`
	ExtraLinks       []ExtraLinkDTO `json:"extra_links"`
	FileSize         int64          `json:"file_size"`
	MimeType         *string        `json:"mime_type"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
}

type ListUploadsFilter struct {
	Page     int
	PerPage  int
	CourseID string
	OrgID    string
	TaskID   string
	ExamID   string
	Scope    string
	Search   string
}

type CreateUploadInput struct {
	CourseID   *uuid.UUID     `json:"course_id"`
	OrgID      *uuid.UUID     `json:"org_id"`
	TaskID     *uuid.UUID     `json:"task_id"`
	ExamID     *uuid.UUID     `json:"exam_id"`
	UploadType string         `json:"upload_type"`
	Title      string         `json:"title"`
	LinkURL    *string        `json:"link_url"`
	Notes      *string        `json:"notes"`
	ExtraLinks []ExtraLinkDTO `json:"extra_links"`
	SavedFile  *storage.SavedFile
}

type UpdateUploadRequest struct {
	Title      Optional[string]         `json:"title"`
	UploadType Optional[string]         `json:"upload_type"`
	LinkURL    Optional[string]         `json:"link_url"`
	Notes      Optional[string]         `json:"notes"`
	ExtraLinks Optional[[]ExtraLinkDTO] `json:"extra_links"`
	TaskID     Optional[uuid.UUID]      `json:"task_id"`
	ExamID     Optional[uuid.UUID]      `json:"exam_id"`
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

func decodeExtraLinks(raw []byte) []ExtraLinkDTO {
	if len(raw) == 0 {
		return []ExtraLinkDTO{}
	}
	var links []ExtraLinkDTO
	if err := json.Unmarshal(raw, &links); err != nil || links == nil {
		return []ExtraLinkDTO{}
	}
	return links
}

func platformLabelPtr(linkURL *string) *string {
	if linkURL == nil || *linkURL == "" {
		return nil
	}
	lbl := storage.DetectPlatformLabel(*linkURL)
	if lbl == "" {
		return nil
	}
	return &lbl
}

func UploadFromModel(u sqlc.Upload) UploadDTO {
	return UploadDTO{
		ID:               u.ID,
		CourseID:         nullUUIDPtr(u.CourseID),
		OrgID:            nullUUIDPtr(u.OrgID),
		TaskID:           nullUUIDPtr(u.TaskID),
		ExamID:           nullUUIDPtr(u.ExamID),
		UploadType:       u.UploadType,
		Title:            u.Title,
		OriginalFilename: u.OriginalFilename,
		HasFile:          u.StoragePath != nil && *u.StoragePath != "",
		LinkURL:          u.LinkUrl,
		PlatformLabel:    platformLabelPtr(u.LinkUrl),
		Notes:            u.Notes,
		ExtraLinks:       decodeExtraLinks(u.ExtraLinks),
		FileSize:         u.FileSize,
		MimeType:         u.MimeType,
		CreatedAt:        u.CreatedAt,
		UpdatedAt:        u.UpdatedAt,
	}
}

func UploadFromRow(u sqlc.GetUploadByIDRow) UploadDTO {
	return UploadDTO{
		ID:               u.ID,
		CourseID:         nullUUIDPtr(u.CourseID),
		CourseTitle:      u.CourseTitle,
		OrgID:            nullUUIDPtr(u.OrgID),
		OrgName:          u.OrgName,
		TaskID:           nullUUIDPtr(u.TaskID),
		TaskTitle:        u.TaskTitle,
		ExamID:           nullUUIDPtr(u.ExamID),
		ExamType:         u.ExamType,
		ExamTitle:        u.ExamTitle,
		UploadType:       u.UploadType,
		Title:            u.Title,
		OriginalFilename: u.OriginalFilename,
		HasFile:          u.StoragePath != nil && *u.StoragePath != "",
		LinkURL:          u.LinkUrl,
		PlatformLabel:    platformLabelPtr(u.LinkUrl),
		Notes:            u.Notes,
		ExtraLinks:       decodeExtraLinks(u.ExtraLinks),
		FileSize:         u.FileSize,
		MimeType:         u.MimeType,
		CreatedAt:        u.CreatedAt,
		UpdatedAt:        u.UpdatedAt,
	}
}

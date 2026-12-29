package organisations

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

type OrganisationDTO struct {
	ID                   uuid.UUID  `json:"id"`
	Name                 string     `json:"name"`
	Description          *string    `json:"description"`
	OrgType              string     `json:"org_type"`
	ArchivedAt           *time.Time `json:"archived_at"`
	CreatedAt            time.Time  `json:"created_at"`
	UpdatedAt            time.Time  `json:"updated_at"`
	ActiveTasksCount     int64      `json:"active_tasks_count"`
	UpcomingAgendasCount int64      `json:"upcoming_agendas_count"`
	PlannedAgendasCount  int64      `json:"planned_agendas_count"`
	MaterialsCount       int64      `json:"materials_count"`
	NextAgendaTitle      *string    `json:"next_agenda_title"`
	NextAgendaDate       *string    `json:"next_agenda_date"`
}

type OrgAgendaDTO struct {
	ID          uuid.UUID `json:"id"`
	OrgID       uuid.UUID `json:"org_id"`
	Title       string    `json:"title"`
	Description *string   `json:"description"`
	AgendaDate  string    `json:"agenda_date"`
	StartTime   *string   `json:"start_time"`
	EndTime     *string   `json:"end_time"`
	Location    *string   `json:"location"`
	AgendaType  string    `json:"agenda_type"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type OrgMaterialDTO struct {
	ID             uuid.UUID  `json:"id"`
	OrgID          uuid.UUID  `json:"org_id"`
	TaskID         *uuid.UUID `json:"task_id"`
	TaskTitle      *string    `json:"task_title"`
	UploadID       *uuid.UUID `json:"upload_id"`
	UploadFilename *string    `json:"upload_filename"`
	UploadMimeType *string    `json:"upload_mime_type"`
	UploadFileSize *int64     `json:"upload_file_size"`
	Title          string     `json:"title"`
	MaterialType   string     `json:"material_type"`
	MaterialDate   *string    `json:"material_date"`
	Content        *string    `json:"content"`
	LinkURL        *string    `json:"link_url"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

type CreateOrganisationRequest struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
	OrgType     string  `json:"org_type"`
}

type UpdateOrganisationRequest struct {
	Name        Optional[string] `json:"name"`
	Description Optional[string] `json:"description"`
	OrgType     Optional[string] `json:"org_type"`
}

type ArchiveOrganisationRequest struct {
	Archived bool `json:"archived"`
}

type CreateOrgAgendaRequest struct {
	Title       string  `json:"title"`
	Description *string `json:"description"`
	AgendaDate  string  `json:"agenda_date"`
	StartTime   *string `json:"start_time"`
	EndTime     *string `json:"end_time"`
	Location    *string `json:"location"`
	AgendaType  string  `json:"agenda_type"`
	Status      string  `json:"status"`
}

type UpdateOrgAgendaRequest struct {
	Title       Optional[string] `json:"title"`
	Description Optional[string] `json:"description"`
	AgendaDate  Optional[string] `json:"agenda_date"`
	StartTime   Optional[string] `json:"start_time"`
	EndTime     Optional[string] `json:"end_time"`
	Location    Optional[string] `json:"location"`
	AgendaType  Optional[string] `json:"agenda_type"`
	Status      Optional[string] `json:"status"`
}

type CreateOrgMaterialRequest struct {
	TaskID       *uuid.UUID `json:"task_id"`
	UploadID     *uuid.UUID `json:"upload_id"`
	Title        string     `json:"title"`
	MaterialType string     `json:"material_type"`
	MaterialDate *string    `json:"material_date"`
	Content      *string    `json:"content"`
	LinkURL      *string    `json:"link_url"`
}

type UpdateOrgMaterialRequest struct {
	TaskID       Optional[uuid.UUID] `json:"task_id"`
	UploadID     Optional[uuid.UUID] `json:"upload_id"`
	Title        Optional[string]    `json:"title"`
	MaterialType Optional[string]    `json:"material_type"`
	MaterialDate Optional[string]    `json:"material_date"`
	Content      Optional[string]    `json:"content"`
	LinkURL      Optional[string]    `json:"link_url"`
}

func pgDatePtr(d pgtype.Date) *string {
	if !d.Valid {
		return nil
	}
	s := d.Time.Format("2006-01-02")
	return &s
}

func pgTimePtr(t pgtype.Time) *string {
	if !t.Valid {
		return nil
	}
	totalSecs := t.Microseconds / 1_000_000
	s := fmt.Sprintf("%02d:%02d", totalSecs/3600, (totalSecs%3600)/60)
	return &s
}

func nullUUIDPtr(n uuid.NullUUID) *uuid.UUID {
	if !n.Valid {
		return nil
	}
	v := n.UUID
	return &v
}

func OrgFromModel(o sqlc.Organisation) OrganisationDTO {
	return OrganisationDTO{
		ID:          o.ID,
		Name:        o.Name,
		Description: o.Description,
		OrgType:     o.OrgType,
		ArchivedAt:  o.ArchivedAt,
		CreatedAt:   o.CreatedAt,
		UpdatedAt:   o.UpdatedAt,
	}
}

func OrgFromListRow(o sqlc.ListOrganisationsByUserRow) OrganisationDTO {
	return OrganisationDTO{
		ID:                   o.ID,
		Name:                 o.Name,
		Description:          o.Description,
		OrgType:              o.OrgType,
		ArchivedAt:           o.ArchivedAt,
		CreatedAt:            o.CreatedAt,
		UpdatedAt:            o.UpdatedAt,
		ActiveTasksCount:     o.ActiveTasksCount,
		UpcomingAgendasCount: o.UpcomingAgendasCount,
		NextAgendaTitle:      o.NextAgendaTitle,
		NextAgendaDate:       pgDatePtr(o.NextAgendaDate),
	}
}

func OrgFromGetRow(o sqlc.GetOrganisationByIDRow) OrganisationDTO {
	return OrganisationDTO{
		ID:                  o.ID,
		Name:                o.Name,
		Description:         o.Description,
		OrgType:             o.OrgType,
		ArchivedAt:          o.ArchivedAt,
		CreatedAt:           o.CreatedAt,
		UpdatedAt:           o.UpdatedAt,
		ActiveTasksCount:    o.ActiveTasksCount,
		PlannedAgendasCount: o.PlannedAgendasCount,
		MaterialsCount:      o.MaterialsCount,
	}
}

func AgendaFromModel(a sqlc.OrgAgenda) OrgAgendaDTO {
	dateStr := ""
	if a.AgendaDate.Valid {
		dateStr = a.AgendaDate.Time.Format("2006-01-02")
	}
	return OrgAgendaDTO{
		ID:          a.ID,
		OrgID:       a.OrgID,
		Title:       a.Title,
		Description: a.Description,
		AgendaDate:  dateStr,
		StartTime:   pgTimePtr(a.StartTime),
		EndTime:     pgTimePtr(a.EndTime),
		Location:    a.Location,
		AgendaType:  a.AgendaType,
		Status:      a.Status,
		CreatedAt:   a.CreatedAt,
		UpdatedAt:   a.UpdatedAt,
	}
}

func MaterialFromModel(m sqlc.OrgMaterial) OrgMaterialDTO {
	return OrgMaterialDTO{
		ID:           m.ID,
		OrgID:        m.OrgID,
		TaskID:       nullUUIDPtr(m.TaskID),
		UploadID:     nullUUIDPtr(m.UploadID),
		Title:        m.Title,
		MaterialType: m.MaterialType,
		MaterialDate: pgDatePtr(m.MaterialDate),
		Content:      m.Content,
		LinkURL:      m.LinkUrl,
		CreatedAt:    m.CreatedAt,
		UpdatedAt:    m.UpdatedAt,
	}
}

func MaterialFromListRow(m sqlc.ListOrgMaterialsByOrgRow) OrgMaterialDTO {
	return OrgMaterialDTO{
		ID:             m.ID,
		OrgID:          m.OrgID,
		TaskID:         nullUUIDPtr(m.TaskID),
		TaskTitle:      m.TaskTitle,
		UploadID:       nullUUIDPtr(m.UploadID),
		UploadFilename: m.UploadFilename,
		UploadMimeType: m.UploadMimeType,
		UploadFileSize: m.UploadFileSize,
		Title:          m.Title,
		MaterialType:   m.MaterialType,
		MaterialDate:   pgDatePtr(m.MaterialDate),
		Content:        m.Content,
		LinkURL:        m.LinkUrl,
		CreatedAt:      m.CreatedAt,
		UpdatedAt:      m.UpdatedAt,
	}
}

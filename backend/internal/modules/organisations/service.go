package organisations

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"time"

	"github.com/firdyridho/pleriva/backend/internal/db/sqlc"
	"github.com/firdyridho/pleriva/backend/internal/shared/response"
	uuidutil "github.com/firdyridho/pleriva/backend/internal/shared/uuid"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

var (
	ErrOrgNotFound      = errors.New("organisation not found")
	ErrAgendaNotFound   = errors.New("org agenda not found")
	ErrMaterialNotFound = errors.New("org material not found")
)

type ValidationError struct {
	Fields []response.FieldError
}

func (v *ValidationError) Error() string {
	return "validation failed"
}

type ReminderCanceller interface {
	CancelForOrg(ctx context.Context, userID, orgID uuid.UUID)
	CancelForOrgAgenda(ctx context.Context, userID, agendaID uuid.UUID)
}

type Service struct {
	queries           sqlc.Querier
	reminderCanceller ReminderCanceller
}

func NewService(queries sqlc.Querier) *Service {
	return &Service{queries: queries}
}

func (s *Service) SetReminderCanceller(rc ReminderCanceller) {
	s.reminderCanceller = rc
}

func sanitizeOptText(v *string) *string {
	if v == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*v)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func isValidOrgType(t string) bool {
	return t == "ukm" || t == "ormawa" || t == "community" || t == "other"
}

func isValidAgendaType(t string) bool {
	return t == "meeting" || t == "event" || t == "deadline" || t == "other"
}

func isValidAgendaStatus(s string) bool {
	return s == "planned" || s == "completed" || s == "cancelled"
}

func isValidMaterialType(t string) bool {
	return t == "notulensi" || t == "ad_art" || t == "guide" || t == "proposal" || t == "other"
}

func parsePGDate(raw *string) (pgtype.Date, error) {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return pgtype.Date{Valid: false}, nil
	}
	parsed, err := time.Parse("2006-01-02", strings.TrimSpace(*raw))
	if err != nil {
		return pgtype.Date{}, err
	}
	return pgtype.Date{Time: parsed, Valid: true}, nil
}

func parseOptPGTime(raw *string) (pgtype.Time, error) {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return pgtype.Time{Valid: false}, nil
	}
	trimmed := strings.TrimSpace(*raw)
	for _, layout := range []string{"15:04", "15:04:05"} {
		if parsed, err := time.Parse(layout, trimmed); err == nil {
			micro := int64(parsed.Hour())*3600_000_000 + int64(parsed.Minute())*60_000_000 + int64(parsed.Second())*1_000_000
			return pgtype.Time{Microseconds: micro, Valid: true}, nil
		}
	}
	return pgtype.Time{}, errors.New("invalid time")
}

func isValidHTTPURL(raw string) bool {
	u, err := url.ParseRequestURI(strings.TrimSpace(raw))
	if err != nil {
		return false
	}
	return (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

// ValidateCreateOrganisation enforces Hard Required rules (PRD §3.4 & §7.6).
func ValidateCreateOrganisation(req CreateOrganisationRequest) (orgType string, errs []response.FieldError) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		errs = append(errs, response.FieldError{Field: "name", Message: "Nama organisasi wajib diisi."})
	} else if len([]rune(name)) > 160 {
		errs = append(errs, response.FieldError{Field: "name", Message: "Nama organisasi maksimal 160 karakter."})
	}

	orgType = strings.ToLower(strings.TrimSpace(req.OrgType))
	if orgType == "" {
		orgType = "community"
	} else if !isValidOrgType(orgType) {
		errs = append(errs, response.FieldError{Field: "org_type", Message: "Jenis organisasi harus ukm, ormawa, community, atau other."})
	}
	return orgType, errs
}

func (s *Service) List(ctx context.Context, userID uuid.UUID, includeArchived bool, search string) ([]OrganisationDTO, error) {
	var searchPtr *string
	if trimmed := strings.TrimSpace(search); trimmed != "" {
		searchPtr = &trimmed
	}
	rows, err := s.queries.ListOrganisationsByUser(ctx, sqlc.ListOrganisationsByUserParams{
		UserID:          userID,
		IncludeArchived: &includeArchived,
		SearchQuery:     searchPtr,
	})
	if err != nil {
		return nil, err
	}
	out := make([]OrganisationDTO, 0, len(rows))
	for _, r := range rows {
		out = append(out, OrgFromListRow(r))
	}
	return out, nil
}

func (s *Service) Create(ctx context.Context, userID uuid.UUID, req CreateOrganisationRequest) (*OrganisationDTO, error) {
	orgType, errs := ValidateCreateOrganisation(req)
	if len(errs) > 0 {
		return nil, &ValidationError{Fields: errs}
	}

	id, err := uuidutil.NewV7()
	if err != nil {
		return nil, err
	}
	created, err := s.queries.CreateOrganisation(ctx, sqlc.CreateOrganisationParams{
		ID:          id,
		UserID:      userID,
		Name:        strings.TrimSpace(req.Name),
		Description: sanitizeOptText(req.Description),
		OrgType:     orgType,
	})
	if err != nil {
		return nil, err
	}
	dto := OrgFromModel(created)
	return &dto, nil
}

func (s *Service) Get(ctx context.Context, userID, orgID uuid.UUID) (*OrganisationDTO, error) {
	row, err := s.queries.GetOrganisationByID(ctx, sqlc.GetOrganisationByIDParams{
		ID:     orgID,
		UserID: userID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrOrgNotFound
		}
		return nil, err
	}
	dto := OrgFromGetRow(row)
	return &dto, nil
}

func (s *Service) Update(ctx context.Context, userID, orgID uuid.UUID, req UpdateOrganisationRequest) (*OrganisationDTO, error) {
	existing, err := s.queries.GetOrganisationByID(ctx, sqlc.GetOrganisationByIDParams{
		ID:     orgID,
		UserID: userID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrOrgNotFound
		}
		return nil, err
	}

	var errs []response.FieldError
	name := existing.Name
	if req.Name.Set {
		if req.Name.Value == nil || strings.TrimSpace(*req.Name.Value) == "" {
			errs = append(errs, response.FieldError{Field: "name", Message: "Nama organisasi wajib diisi."})
		} else if len([]rune(strings.TrimSpace(*req.Name.Value))) > 160 {
			errs = append(errs, response.FieldError{Field: "name", Message: "Nama organisasi maksimal 160 karakter."})
		} else {
			name = strings.TrimSpace(*req.Name.Value)
		}
	}

	desc := existing.Description
	if req.Description.Set {
		desc = sanitizeOptText(req.Description.Value)
	}

	orgType := existing.OrgType
	if req.OrgType.Set {
		if req.OrgType.Value == nil || !isValidOrgType(strings.ToLower(strings.TrimSpace(*req.OrgType.Value))) {
			errs = append(errs, response.FieldError{Field: "org_type", Message: "Jenis organisasi harus ukm, ormawa, community, atau other."})
		} else {
			orgType = strings.ToLower(strings.TrimSpace(*req.OrgType.Value))
		}
	}

	if len(errs) > 0 {
		return nil, &ValidationError{Fields: errs}
	}

	updated, err := s.queries.UpdateOrganisation(ctx, sqlc.UpdateOrganisationParams{
		ID:          orgID,
		UserID:      userID,
		Name:        name,
		Description: desc,
		OrgType:     orgType,
	})
	if err != nil {
		return nil, err
	}
	dto := OrgFromModel(updated)
	dto.ActiveTasksCount = existing.ActiveTasksCount
	dto.PlannedAgendasCount = existing.PlannedAgendasCount
	dto.MaterialsCount = existing.MaterialsCount
	return &dto, nil
}

func (s *Service) Archive(ctx context.Context, userID, orgID uuid.UUID, archived bool) (*OrganisationDTO, error) {
	updated, err := s.queries.ArchiveOrganisation(ctx, sqlc.ArchiveOrganisationParams{
		ID:       orgID,
		UserID:   userID,
		Archived: archived,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrOrgNotFound
		}
		return nil, err
	}
	dto := OrgFromModel(updated)
	return &dto, nil
}

func (s *Service) Delete(ctx context.Context, userID, orgID uuid.UUID) error {
	rows, err := s.queries.SoftDeleteOrganisation(ctx, sqlc.SoftDeleteOrganisationParams{
		ID:     orgID,
		UserID: userID,
	})
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrOrgNotFound
	}
	if s.reminderCanceller != nil {
		s.reminderCanceller.CancelForOrg(ctx, userID, orgID)
	}
	return nil
}

// Agendas

func (s *Service) ListAgendas(ctx context.Context, userID, orgID uuid.UUID, agendaType, status string) ([]OrgAgendaDTO, error) {
	if _, err := s.queries.GetOrganisationByID(ctx, sqlc.GetOrganisationByIDParams{ID: orgID, UserID: userID}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrOrgNotFound
		}
		return nil, err
	}

	var typePtr, statusPtr *string
	if v := strings.TrimSpace(agendaType); v != "" {
		typePtr = &v
	}
	if v := strings.TrimSpace(status); v != "" {
		statusPtr = &v
	}

	rows, err := s.queries.ListOrgAgendasByOrg(ctx, sqlc.ListOrgAgendasByOrgParams{
		OrgID:        orgID,
		UserID:       userID,
		AgendaType:   typePtr,
		StatusFilter: statusPtr,
	})
	if err != nil {
		return nil, err
	}
	out := make([]OrgAgendaDTO, 0, len(rows))
	for _, r := range rows {
		out = append(out, AgendaFromModel(r))
	}
	return out, nil
}

func (s *Service) CreateAgenda(ctx context.Context, userID, orgID uuid.UUID, req CreateOrgAgendaRequest) (*OrgAgendaDTO, error) {
	if _, err := s.queries.GetOrganisationByID(ctx, sqlc.GetOrganisationByIDParams{ID: orgID, UserID: userID}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrOrgNotFound
		}
		return nil, err
	}

	var errs []response.FieldError
	title := strings.TrimSpace(req.Title)
	if title == "" {
		errs = append(errs, response.FieldError{Field: "title", Message: "Judul agenda wajib diisi."})
	} else if len([]rune(title)) > 160 {
		errs = append(errs, response.FieldError{Field: "title", Message: "Judul agenda maksimal 160 karakter."})
	}

	agendaDate, errDate := parsePGDate(&req.AgendaDate)
	if errDate != nil || !agendaDate.Valid {
		errs = append(errs, response.FieldError{Field: "agenda_date", Message: "Tanggal agenda (YYYY-MM-DD) wajib diisi."})
	}

	startTime, errStart := parseOptPGTime(req.StartTime)
	if errStart != nil {
		errs = append(errs, response.FieldError{Field: "start_time", Message: "Jam mulai harus berformat JJ:MM."})
	}
	endTime, errEnd := parseOptPGTime(req.EndTime)
	if errEnd != nil {
		errs = append(errs, response.FieldError{Field: "end_time", Message: "Jam selesai harus berformat JJ:MM."})
	}
	if startTime.Valid && endTime.Valid && endTime.Microseconds <= startTime.Microseconds {
		errs = append(errs, response.FieldError{Field: "end_time", Message: "Jam selesai harus lebih akhir dari jam mulai."})
	}

	agendaType := strings.ToLower(strings.TrimSpace(req.AgendaType))
	if agendaType == "" {
		agendaType = "meeting"
	} else if !isValidAgendaType(agendaType) {
		errs = append(errs, response.FieldError{Field: "agenda_type", Message: "Jenis agenda tidak valid."})
	}

	status := strings.ToLower(strings.TrimSpace(req.Status))
	if status == "" {
		status = "planned"
	} else if !isValidAgendaStatus(status) {
		errs = append(errs, response.FieldError{Field: "status", Message: "Status agenda tidak valid."})
	}

	if len(errs) > 0 {
		return nil, &ValidationError{Fields: errs}
	}

	id, err := uuidutil.NewV7()
	if err != nil {
		return nil, err
	}

	created, err := s.queries.CreateOrgAgenda(ctx, sqlc.CreateOrgAgendaParams{
		ID:          id,
		OrgID:       orgID,
		UserID:      userID,
		Title:       title,
		Description: sanitizeOptText(req.Description),
		AgendaDate:  agendaDate,
		StartTime:   startTime,
		EndTime:     endTime,
		Location:    sanitizeOptText(req.Location),
		AgendaType:  agendaType,
		Status:      status,
	})
	if err != nil {
		return nil, err
	}
	dto := AgendaFromModel(created)
	return &dto, nil
}

func (s *Service) UpdateAgenda(ctx context.Context, userID, agendaID uuid.UUID, req UpdateOrgAgendaRequest) (*OrgAgendaDTO, error) {
	existing, err := s.queries.GetOrgAgendaByID(ctx, sqlc.GetOrgAgendaByIDParams{ID: agendaID, UserID: userID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrAgendaNotFound
		}
		return nil, err
	}

	var errs []response.FieldError
	title := existing.Title
	if req.Title.Set {
		if req.Title.Value == nil || strings.TrimSpace(*req.Title.Value) == "" {
			errs = append(errs, response.FieldError{Field: "title", Message: "Judul agenda wajib diisi."})
		} else if len([]rune(strings.TrimSpace(*req.Title.Value))) > 160 {
			errs = append(errs, response.FieldError{Field: "title", Message: "Judul agenda maksimal 160 karakter."})
		} else {
			title = strings.TrimSpace(*req.Title.Value)
		}
	}

	desc := existing.Description
	if req.Description.Set {
		desc = sanitizeOptText(req.Description.Value)
	}

	agendaDate := existing.AgendaDate
	if req.AgendaDate.Set {
		parsed, errD := parsePGDate(req.AgendaDate.Value)
		if errD != nil || !parsed.Valid {
			errs = append(errs, response.FieldError{Field: "agenda_date", Message: "Tanggal agenda harus YYYY-MM-DD."})
		} else {
			agendaDate = parsed
		}
	}

	startTime := existing.StartTime
	if req.StartTime.Set {
		parsed, errS := parseOptPGTime(req.StartTime.Value)
		if errS != nil {
			errs = append(errs, response.FieldError{Field: "start_time", Message: "Jam mulai harus JJ:MM."})
		} else {
			startTime = parsed
		}
	}

	endTime := existing.EndTime
	if req.EndTime.Set {
		parsed, errE := parseOptPGTime(req.EndTime.Value)
		if errE != nil {
			errs = append(errs, response.FieldError{Field: "end_time", Message: "Jam selesai harus JJ:MM."})
		} else {
			endTime = parsed
		}
	}
	if startTime.Valid && endTime.Valid && endTime.Microseconds <= startTime.Microseconds {
		errs = append(errs, response.FieldError{Field: "end_time", Message: "Jam selesai harus lebih akhir dari jam mulai."})
	}

	location := existing.Location
	if req.Location.Set {
		location = sanitizeOptText(req.Location.Value)
	}

	agendaType := existing.AgendaType
	if req.AgendaType.Set {
		if req.AgendaType.Value == nil || !isValidAgendaType(strings.ToLower(strings.TrimSpace(*req.AgendaType.Value))) {
			errs = append(errs, response.FieldError{Field: "agenda_type", Message: "Jenis agenda tidak valid."})
		} else {
			agendaType = strings.ToLower(strings.TrimSpace(*req.AgendaType.Value))
		}
	}

	status := existing.Status
	if req.Status.Set {
		if req.Status.Value == nil || !isValidAgendaStatus(strings.ToLower(strings.TrimSpace(*req.Status.Value))) {
			errs = append(errs, response.FieldError{Field: "status", Message: "Status agenda tidak valid."})
		} else {
			status = strings.ToLower(strings.TrimSpace(*req.Status.Value))
		}
	}

	if len(errs) > 0 {
		return nil, &ValidationError{Fields: errs}
	}

	updated, err := s.queries.UpdateOrgAgenda(ctx, sqlc.UpdateOrgAgendaParams{
		ID:          agendaID,
		UserID:      userID,
		Title:       title,
		Description: desc,
		AgendaDate:  agendaDate,
		StartTime:   startTime,
		EndTime:     endTime,
		Location:    location,
		AgendaType:  agendaType,
		Status:      status,
	})
	if err != nil {
		return nil, err
	}
	if s.reminderCanceller != nil && (updated.Status == "completed" || updated.Status == "cancelled") {
		s.reminderCanceller.CancelForOrgAgenda(ctx, userID, agendaID)
	}
	dto := AgendaFromModel(updated)
	return &dto, nil
}

func (s *Service) DeleteAgenda(ctx context.Context, userID, agendaID uuid.UUID) error {
	rows, err := s.queries.SoftDeleteOrgAgenda(ctx, sqlc.SoftDeleteOrgAgendaParams{
		ID:     agendaID,
		UserID: userID,
	})
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrAgendaNotFound
	}
	if s.reminderCanceller != nil {
		s.reminderCanceller.CancelForOrgAgenda(ctx, userID, agendaID)
	}
	return nil
}

// Materials & Notulensi

func (s *Service) ListMaterials(ctx context.Context, userID, orgID uuid.UUID, materialType, search string) ([]OrgMaterialDTO, error) {
	if _, err := s.queries.GetOrganisationByID(ctx, sqlc.GetOrganisationByIDParams{ID: orgID, UserID: userID}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrOrgNotFound
		}
		return nil, err
	}

	var typePtr, searchPtr *string
	if v := strings.TrimSpace(materialType); v != "" {
		typePtr = &v
	}
	if v := strings.TrimSpace(search); v != "" {
		searchPtr = &v
	}

	rows, err := s.queries.ListOrgMaterialsByOrg(ctx, sqlc.ListOrgMaterialsByOrgParams{
		OrgID:        orgID,
		UserID:       userID,
		MaterialType: typePtr,
		SearchQuery:  searchPtr,
	})
	if err != nil {
		return nil, err
	}
	out := make([]OrgMaterialDTO, 0, len(rows))
	for _, r := range rows {
		out = append(out, MaterialFromListRow(r))
	}
	return out, nil
}

func (s *Service) verifyTaskAndUpload(ctx context.Context, userID uuid.UUID, taskID, uploadID *uuid.UUID) (uuid.NullUUID, uuid.NullUUID, []response.FieldError, error) {
	var errs []response.FieldError
	var taskNull, uploadNull uuid.NullUUID

	if taskID != nil {
		if _, err := s.queries.GetTaskByID(ctx, sqlc.GetTaskByIDParams{ID: *taskID, UserID: userID}); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				errs = append(errs, response.FieldError{Field: "task_id", Message: "Tugas tidak ditemukan."})
			} else {
				return taskNull, uploadNull, nil, err
			}
		} else {
			taskNull = uuid.NullUUID{UUID: *taskID, Valid: true}
		}
	}

	if uploadID != nil {
		if _, err := s.queries.GetUploadByID(ctx, sqlc.GetUploadByIDParams{ID: *uploadID, UserID: userID}); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				errs = append(errs, response.FieldError{Field: "upload_id", Message: "Berkas unggahan tidak ditemukan."})
			} else {
				return taskNull, uploadNull, nil, err
			}
		} else {
			uploadNull = uuid.NullUUID{UUID: *uploadID, Valid: true}
		}
	}

	return taskNull, uploadNull, errs, nil
}

func (s *Service) CreateMaterial(ctx context.Context, userID, orgID uuid.UUID, req CreateOrgMaterialRequest) (*OrgMaterialDTO, error) {
	if _, err := s.queries.GetOrganisationByID(ctx, sqlc.GetOrganisationByIDParams{ID: orgID, UserID: userID}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrOrgNotFound
		}
		return nil, err
	}

	var errs []response.FieldError
	title := strings.TrimSpace(req.Title)
	if title == "" {
		errs = append(errs, response.FieldError{Field: "title", Message: "Judul catatan/materi wajib diisi."})
	} else if len([]rune(title)) > 180 {
		errs = append(errs, response.FieldError{Field: "title", Message: "Judul catatan/materi maksimal 180 karakter."})
	}

	matType := strings.ToLower(strings.TrimSpace(req.MaterialType))
	if matType == "" {
		matType = "notulensi"
	} else if !isValidMaterialType(matType) {
		errs = append(errs, response.FieldError{Field: "material_type", Message: "Jenis materi harus notulensi, ad_art, guide, proposal, atau other."})
	}

	matDate, errDate := parsePGDate(req.MaterialDate)
	if errDate != nil {
		errs = append(errs, response.FieldError{Field: "material_date", Message: "Format tanggal harus YYYY-MM-DD."})
	}

	linkURL := sanitizeOptText(req.LinkURL)
	if linkURL != nil && !isValidHTTPURL(*linkURL) {
		errs = append(errs, response.FieldError{Field: "link_url", Message: "Tautan harus berupa URL http:// atau https:// yang valid."})
	}

	taskNull, uploadNull, refErrs, err := s.verifyTaskAndUpload(ctx, userID, req.TaskID, req.UploadID)
	if err != nil {
		return nil, err
	}
	errs = append(errs, refErrs...)

	if len(errs) > 0 {
		return nil, &ValidationError{Fields: errs}
	}

	id, err := uuidutil.NewV7()
	if err != nil {
		return nil, err
	}
	created, err := s.queries.CreateOrgMaterial(ctx, sqlc.CreateOrgMaterialParams{
		ID:           id,
		OrgID:        orgID,
		UserID:       userID,
		TaskID:       taskNull,
		UploadID:     uploadNull,
		Title:        title,
		MaterialType: matType,
		MaterialDate: matDate,
		Content:      sanitizeOptText(req.Content),
		LinkUrl:      linkURL,
	})
	if err != nil {
		return nil, err
	}

	dto := MaterialFromModel(created)
	return &dto, nil
}

func (s *Service) UpdateMaterial(ctx context.Context, userID, materialID uuid.UUID, req UpdateOrgMaterialRequest) (*OrgMaterialDTO, error) {
	existing, err := s.queries.GetOrgMaterialByID(ctx, sqlc.GetOrgMaterialByIDParams{ID: materialID, UserID: userID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrMaterialNotFound
		}
		return nil, err
	}

	var errs []response.FieldError
	title := existing.Title
	if req.Title.Set {
		if req.Title.Value == nil || strings.TrimSpace(*req.Title.Value) == "" {
			errs = append(errs, response.FieldError{Field: "title", Message: "Judul catatan/materi wajib diisi."})
		} else if len([]rune(strings.TrimSpace(*req.Title.Value))) > 180 {
			errs = append(errs, response.FieldError{Field: "title", Message: "Judul catatan/materi maksimal 180 karakter."})
		} else {
			title = strings.TrimSpace(*req.Title.Value)
		}
	}

	matType := existing.MaterialType
	if req.MaterialType.Set {
		if req.MaterialType.Value == nil || !isValidMaterialType(strings.ToLower(strings.TrimSpace(*req.MaterialType.Value))) {
			errs = append(errs, response.FieldError{Field: "material_type", Message: "Jenis materi tidak valid."})
		} else {
			matType = strings.ToLower(strings.TrimSpace(*req.MaterialType.Value))
		}
	}

	matDate := existing.MaterialDate
	if req.MaterialDate.Set {
		parsed, errD := parsePGDate(req.MaterialDate.Value)
		if errD != nil {
			errs = append(errs, response.FieldError{Field: "material_date", Message: "Format tanggal harus YYYY-MM-DD."})
		} else {
			matDate = parsed
		}
	}

	content := existing.Content
	if req.Content.Set {
		content = sanitizeOptText(req.Content.Value)
	}

	linkURL := existing.LinkUrl
	if req.LinkURL.Set {
		linkURL = sanitizeOptText(req.LinkURL.Value)
		if linkURL != nil && !isValidHTTPURL(*linkURL) {
			errs = append(errs, response.FieldError{Field: "link_url", Message: "Tautan harus berupa URL http:// atau https:// yang valid."})
		}
	}

	taskNull := existing.TaskID
	if req.TaskID.Set {
		if req.TaskID.Value == nil {
			taskNull = uuid.NullUUID{Valid: false}
		} else {
			tNull, _, refErrs, errV := s.verifyTaskAndUpload(ctx, userID, req.TaskID.Value, nil)
			if errV != nil {
				return nil, errV
			}
			errs = append(errs, refErrs...)
			taskNull = tNull
		}
	}

	uploadNull := existing.UploadID
	if req.UploadID.Set {
		if req.UploadID.Value == nil {
			uploadNull = uuid.NullUUID{Valid: false}
		} else {
			_, uNull, refErrs, errV := s.verifyTaskAndUpload(ctx, userID, nil, req.UploadID.Value)
			if errV != nil {
				return nil, errV
			}
			errs = append(errs, refErrs...)
			uploadNull = uNull
		}
	}

	if len(errs) > 0 {
		return nil, &ValidationError{Fields: errs}
	}

	updated, err := s.queries.UpdateOrgMaterial(ctx, sqlc.UpdateOrgMaterialParams{
		ID:           materialID,
		UserID:       userID,
		TaskID:       taskNull,
		UploadID:     uploadNull,
		Title:        title,
		MaterialType: matType,
		MaterialDate: matDate,
		Content:      content,
		LinkUrl:      linkURL,
	})
	if err != nil {
		return nil, err
	}
	dto := MaterialFromModel(updated)
	return &dto, nil
}

func (s *Service) DeleteMaterial(ctx context.Context, userID, materialID uuid.UUID) error {
	rows, err := s.queries.SoftDeleteOrgMaterial(ctx, sqlc.SoftDeleteOrgMaterialParams{
		ID:     materialID,
		UserID: userID,
	})
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrMaterialNotFound
	}
	return nil
}

package reflections

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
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
	ErrTemplateNotFound        = errors.New("reflection template not found")
	ErrSystemTemplateImmutable = errors.New("system reflection template is read-only")
	ErrEntryNotFound           = errors.New("reflection entry not found")
)

var slugCleanRe = regexp.MustCompile(`[^a-z0-9]+`)

type ValidationError struct {
	Fields []response.FieldError
}

func (v *ValidationError) Error() string {
	return "validation failed"
}

type Optional[T any] struct {
	Set   bool
	Value *T
}

func (o *Optional[T]) UnmarshalJSON(data []byte) error {
	o.Set = true
	if string(data) == "null" {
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

type Service struct {
	queries sqlc.Querier
}

func NewService(queries sqlc.Querier) *Service {
	return &Service{queries: queries}
}

type PromptItem struct {
	Key         string `json:"key"`
	Label       string `json:"label"`
	Placeholder string `json:"placeholder"`
}

type ReflectionTemplateDTO struct {
	ID          uuid.UUID    `json:"id"`
	UserID      *uuid.UUID   `json:"user_id"`
	Title       string       `json:"title"`
	Slug        *string      `json:"slug"`
	Description *string      `json:"description"`
	Prompts     []PromptItem `json:"prompts"`
	IsSystem    bool         `json:"is_system"`
	ArchivedAt  *time.Time   `json:"archived_at"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

type ReflectionEntryDTO struct {
	ID               uuid.UUID         `json:"id"`
	TemplateID       *uuid.UUID        `json:"template_id"`
	TemplateTitle    *string           `json:"template_title"`
	TemplateSlug     *string           `json:"template_slug"`
	TemplatePrompts  []PromptItem      `json:"template_prompts"`
	TemplateIsSystem *bool             `json:"template_is_system"`
	Title            string            `json:"title"`
	EntryDate        string            `json:"entry_date"`
	PeriodType       string            `json:"period_type"`
	Responses        map[string]string `json:"responses"`
	IsDraft          bool              `json:"is_draft"`
	ArchivedAt       *time.Time        `json:"archived_at"`
	CreatedAt        time.Time         `json:"created_at"`
	UpdatedAt        time.Time         `json:"updated_at"`
}

type CreateTemplateRequest struct {
	Title       string       `json:"title"`
	Description *string      `json:"description"`
	Prompts     []PromptItem `json:"prompts"`
}

type UpdateTemplateRequest struct {
	Title       Optional[string]       `json:"title"`
	Description Optional[string]       `json:"description"`
	Prompts     Optional[[]PromptItem] `json:"prompts"`
}

type ArchiveRequest struct {
	Archived bool `json:"archived"`
}

type ListEntriesFilter struct {
	Page         int64
	PerPage      int64
	ArchivedMode string
	TemplateID   string
	PeriodType   string
	StartDate    string
	EndDate      string
	Query        string
}

type CreateEntryRequest struct {
	TemplateID *uuid.UUID        `json:"template_id"`
	Title      string            `json:"title"`
	EntryDate  string            `json:"entry_date"`
	PeriodType string            `json:"period_type"`
	Responses  map[string]string `json:"responses"`
	IsDraft    *bool             `json:"is_draft"`
}

type UpdateEntryRequest struct {
	Title      Optional[string]            `json:"title"`
	EntryDate  Optional[string]            `json:"entry_date"`
	PeriodType Optional[string]            `json:"period_type"`
	Responses  Optional[map[string]string] `json:"responses"`
	IsDraft    Optional[bool]              `json:"is_draft"`
}

func isValidPeriodType(p string) bool {
	return p == "daily" || p == "weekly" || p == "monthly" || p == "freeform"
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

func buildSlug(raw string) string {
	lower := strings.ToLower(strings.TrimSpace(raw))
	slug := strings.Trim(slugCleanRe.ReplaceAllString(lower, "_"), "_")
	if len(slug) > 72 {
		slug = strings.Trim(slug[:72], "_")
	}
	return slug
}

func normalizePrompts(items []PromptItem) ([]PromptItem, []response.FieldError) {
	if len(items) == 0 {
		return nil, []response.FieldError{{Field: "prompts", Message: "Template refleksi membutuhkan minimal 1 pertanyaan."}}
	}
	if len(items) > 12 {
		return nil, []response.FieldError{{Field: "prompts", Message: "Maksimal 12 pertanyaan per template."}}
	}

	out := make([]PromptItem, 0, len(items))
	usedKeys := make(map[string]int64, len(items))
	var errs []response.FieldError

	for idx, item := range items {
		label := strings.TrimSpace(item.Label)
		if label == "" {
			errs = append(errs, response.FieldError{
				Field:   fmt.Sprintf("prompts.%d.label", idx),
				Message: "Label pertanyaan tidak boleh kosong.",
			})
			continue
		}
		if len([]rune(label)) > 120 {
			errs = append(errs, response.FieldError{
				Field:   fmt.Sprintf("prompts.%d.label", idx),
				Message: "Label pertanyaan maksimal 120 karakter.",
			})
			continue
		}

		key := buildSlug(item.Key)
		if key == "" {
			key = buildSlug(label)
		}
		if key == "" {
			key = fmt.Sprintf("prompt_%d", idx+1)
		}
		if count, exists := usedKeys[key]; exists {
			usedKeys[key] = count + 1
			key = fmt.Sprintf("%s_%d", key, count+1)
		} else {
			usedKeys[key] = 1
		}

		out = append(out, PromptItem{
			Key:         key,
			Label:       label,
			Placeholder: strings.TrimSpace(item.Placeholder),
		})
	}

	if len(errs) > 0 {
		return nil, errs
	}
	if len(out) == 0 {
		return nil, []response.FieldError{{Field: "prompts", Message: "Template refleksi membutuhkan minimal 1 pertanyaan."}}
	}
	return out, nil
}

func decodePrompts(raw []byte) []PromptItem {
	if len(raw) == 0 {
		return []PromptItem{}
	}
	var items []PromptItem
	if err := json.Unmarshal(raw, &items); err != nil || items == nil {
		return []PromptItem{}
	}
	return items
}

func decodeResponses(raw []byte) map[string]string {
	if len(raw) == 0 {
		return map[string]string{}
	}
	var m map[string]string
	if err := json.Unmarshal(raw, &m); err != nil || m == nil {
		return map[string]string{}
	}
	return m
}

func normalizeResponses(m map[string]string) map[string]string {
	if m == nil {
		return map[string]string{}
	}
	out := make(map[string]string, len(m))
	for k, v := range m {
		key := strings.TrimSpace(k)
		if key == "" {
			continue
		}
		out[key] = v
	}
	return out
}

func parseDateStrict(raw string) (pgtype.Date, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return pgtype.Date{}, errors.New("empty date")
	}
	t, err := time.Parse("2006-01-02", trimmed)
	if err != nil {
		return pgtype.Date{}, err
	}
	return pgtype.Date{Time: t, Valid: true}, nil
}

func toTemplateDTO(t sqlc.ReflectionTemplate) ReflectionTemplateDTO {
	var uid *uuid.UUID
	if t.UserID.Valid {
		v := t.UserID.UUID
		uid = &v
	}
	return ReflectionTemplateDTO{
		ID:          t.ID,
		UserID:      uid,
		Title:       t.Title,
		Slug:        t.Slug,
		Description: t.Description,
		Prompts:     decodePrompts(t.Prompts),
		IsSystem:    t.IsSystem,
		ArchivedAt:  t.ArchivedAt,
		CreatedAt:   t.CreatedAt,
		UpdatedAt:   t.UpdatedAt,
	}
}

func toEntryDTOFromRow(r sqlc.GetReflectionEntryByIDRow) ReflectionEntryDTO {
	var templateID *uuid.UUID
	if r.TemplateID.Valid {
		v := r.TemplateID.UUID
		templateID = &v
	}
	entryDate := ""
	if r.EntryDate.Valid {
		entryDate = r.EntryDate.Time.Format("2006-01-02")
	}
	return ReflectionEntryDTO{
		ID:               r.ID,
		TemplateID:       templateID,
		TemplateTitle:    r.TemplateTitle,
		TemplateSlug:     r.TemplateSlug,
		TemplatePrompts:  decodePrompts(r.TemplatePrompts),
		TemplateIsSystem: r.TemplateIsSystem,
		Title:            r.Title,
		EntryDate:        entryDate,
		PeriodType:       r.PeriodType,
		Responses:        decodeResponses(r.Responses),
		IsDraft:          r.IsDraft,
		ArchivedAt:       r.ArchivedAt,
		CreatedAt:        r.CreatedAt,
		UpdatedAt:        r.UpdatedAt,
	}
}

func toEntryDTOFromListRow(r sqlc.ListReflectionEntriesByUserRow) ReflectionEntryDTO {
	return toEntryDTOFromRow(sqlc.GetReflectionEntryByIDRow(r))
}

func (s *Service) ListTemplates(ctx context.Context, userID uuid.UUID, includeArchived bool) ([]ReflectionTemplateDTO, error) {
	rows, err := s.queries.ListReflectionTemplatesByUser(ctx, sqlc.ListReflectionTemplatesByUserParams{
		UserID:          userID,
		IncludeArchived: includeArchived,
	})
	if err != nil {
		return nil, err
	}
	out := make([]ReflectionTemplateDTO, 0, len(rows))
	for _, r := range rows {
		out = append(out, toTemplateDTO(r))
	}
	return out, nil
}

func ValidateCreateTemplate(req CreateTemplateRequest) (string, *string, []PromptItem, []response.FieldError) {
	var errs []response.FieldError
	title := strings.TrimSpace(req.Title)
	if title == "" {
		errs = append(errs, response.FieldError{Field: "title", Message: "Judul template refleksi wajib diisi."})
	} else if len([]rune(title)) > 150 {
		errs = append(errs, response.FieldError{Field: "title", Message: "Judul template maksimal 150 karakter."})
	}

	prompts, pErrs := normalizePrompts(req.Prompts)
	errs = append(errs, pErrs...)
	return title, sanitizeOptText(req.Description), prompts, errs
}

func (s *Service) CreateTemplate(ctx context.Context, userID uuid.UUID, req CreateTemplateRequest) (ReflectionTemplateDTO, error) {
	title, desc, prompts, errs := ValidateCreateTemplate(req)
	if len(errs) > 0 {
		return ReflectionTemplateDTO{}, &ValidationError{Fields: errs}
	}

	promptsJSON, err := json.Marshal(prompts)
	if err != nil {
		return ReflectionTemplateDTO{}, err
	}

	var slugPtr *string
	if sl := buildSlug(title); sl != "" {
		slugPtr = &sl
	}

	newID, err := uuidutil.NewV7()
	if err != nil {
		return ReflectionTemplateDTO{}, err
	}

	created, err := s.queries.CreateReflectionTemplate(ctx, sqlc.CreateReflectionTemplateParams{
		ID:          newID,
		UserID:      uuid.NullUUID{UUID: userID, Valid: true},
		Title:       title,
		Slug:        slugPtr,
		Description: desc,
		Prompts:     promptsJSON,
	})
	if err != nil {
		return ReflectionTemplateDTO{}, err
	}
	return toTemplateDTO(created), nil
}

func (s *Service) UpdateTemplate(ctx context.Context, userID, templateID uuid.UUID, req UpdateTemplateRequest) (ReflectionTemplateDTO, error) {
	existing, err := s.queries.GetReflectionTemplateByID(ctx, sqlc.GetReflectionTemplateByIDParams{
		ID:     templateID,
		UserID: userID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ReflectionTemplateDTO{}, ErrTemplateNotFound
		}
		return ReflectionTemplateDTO{}, err
	}
	if existing.IsSystem {
		return ReflectionTemplateDTO{}, ErrSystemTemplateImmutable
	}

	title := existing.Title
	desc := existing.Description
	prompts := decodePrompts(existing.Prompts)
	var errs []response.FieldError

	if req.Title.Set {
		if req.Title.Value == nil || strings.TrimSpace(*req.Title.Value) == "" {
			errs = append(errs, response.FieldError{Field: "title", Message: "Judul template wajib diisi."})
		} else if len([]rune(strings.TrimSpace(*req.Title.Value))) > 150 {
			errs = append(errs, response.FieldError{Field: "title", Message: "Judul template maksimal 150 karakter."})
		} else {
			title = strings.TrimSpace(*req.Title.Value)
		}
	}

	if req.Description.Set {
		desc = sanitizeOptText(req.Description.Value)
	}

	if req.Prompts.Set {
		if req.Prompts.Value == nil {
			errs = append(errs, response.FieldError{Field: "prompts", Message: "Template refleksi membutuhkan minimal 1 pertanyaan."})
		} else {
			normalized, pErrs := normalizePrompts(*req.Prompts.Value)
			if len(pErrs) > 0 {
				errs = append(errs, pErrs...)
			} else {
				prompts = normalized
			}
		}
	}

	if len(errs) > 0 {
		return ReflectionTemplateDTO{}, &ValidationError{Fields: errs}
	}

	promptsJSON, err := json.Marshal(prompts)
	if err != nil {
		return ReflectionTemplateDTO{}, err
	}

	updated, err := s.queries.UpdateReflectionTemplate(ctx, sqlc.UpdateReflectionTemplateParams{
		ID:          templateID,
		UserID:      userID,
		Title:       title,
		Description: desc,
		Prompts:     promptsJSON,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ReflectionTemplateDTO{}, ErrTemplateNotFound
		}
		return ReflectionTemplateDTO{}, err
	}
	return toTemplateDTO(updated), nil
}

func (s *Service) ArchiveTemplate(ctx context.Context, userID, templateID uuid.UUID, archived bool) (ReflectionTemplateDTO, error) {
	existing, err := s.queries.GetReflectionTemplateByID(ctx, sqlc.GetReflectionTemplateByIDParams{
		ID:     templateID,
		UserID: userID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ReflectionTemplateDTO{}, ErrTemplateNotFound
		}
		return ReflectionTemplateDTO{}, err
	}
	if existing.IsSystem {
		return ReflectionTemplateDTO{}, ErrSystemTemplateImmutable
	}

	updated, err := s.queries.ArchiveReflectionTemplate(ctx, sqlc.ArchiveReflectionTemplateParams{
		ID:       templateID,
		UserID:   userID,
		Archived: archived,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ReflectionTemplateDTO{}, ErrTemplateNotFound
		}
		return ReflectionTemplateDTO{}, err
	}
	return toTemplateDTO(updated), nil
}

func (s *Service) DeleteTemplate(ctx context.Context, userID, templateID uuid.UUID) error {
	existing, err := s.queries.GetReflectionTemplateByID(ctx, sqlc.GetReflectionTemplateByIDParams{
		ID:     templateID,
		UserID: userID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrTemplateNotFound
		}
		return err
	}
	if existing.IsSystem {
		return ErrSystemTemplateImmutable
	}

	rowsAffected, err := s.queries.SoftDeleteReflectionTemplate(ctx, sqlc.SoftDeleteReflectionTemplateParams{
		ID:     templateID,
		UserID: userID,
	})
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrTemplateNotFound
	}
	return nil
}

func ValidateCreateEntry(req CreateEntryRequest) (title string, entryDate pgtype.Date, periodType string, isDraft bool, errs []response.FieldError) {
	title = strings.TrimSpace(req.Title)
	if title == "" {
		errs = append(errs, response.FieldError{Field: "title", Message: "Judul refleksi wajib diisi."})
	} else if len([]rune(title)) > 200 {
		errs = append(errs, response.FieldError{Field: "title", Message: "Judul refleksi maksimal 200 karakter."})
	}

	parsedDate, err := parseDateStrict(req.EntryDate)
	if err != nil {
		errs = append(errs, response.FieldError{Field: "entry_date", Message: "Tanggal refleksi wajib diisi dengan format YYYY-MM-DD."})
	}
	entryDate = parsedDate

	periodType = strings.TrimSpace(req.PeriodType)
	if periodType == "" {
		periodType = "freeform"
	} else if !isValidPeriodType(periodType) {
		errs = append(errs, response.FieldError{Field: "period_type", Message: "Periode harus daily, weekly, monthly, atau freeform."})
	}

	isDraft = true
	if req.IsDraft != nil {
		isDraft = *req.IsDraft
	}
	return title, entryDate, periodType, isDraft, errs
}

func (s *Service) ListEntries(ctx context.Context, userID uuid.UUID, f ListEntriesFilter) ([]ReflectionEntryDTO, response.Meta, error) {
	page := f.Page
	if page < 1 {
		page = 1
	}
	perPage := f.PerPage
	if perPage <= 0 {
		perPage = 20
	} else if perPage > 100 {
		perPage = 100
	}
	offset64 := (page - 1) * perPage
	if offset64 > 2_000_000_000 {
		offset64 = 2_000_000_000
	}

	var errs []response.FieldError

	archivedMode := strings.ToLower(strings.TrimSpace(f.ArchivedMode))
	switch archivedMode {
	case "", "false", "active":
		archivedMode = "active"
	case "true", "archived":
		archivedMode = "archived"
	case "all":
		archivedMode = "all"
	default:
		archivedMode = "active"
	}

	var templateUUID uuid.NullUUID
	if rawTID := strings.TrimSpace(f.TemplateID); rawTID != "" {
		parsed, err := uuid.Parse(rawTID)
		if err != nil {
			errs = append(errs, response.FieldError{Field: "template_id", Message: "Format template_id tidak valid."})
		} else {
			templateUUID = uuid.NullUUID{UUID: parsed, Valid: true}
		}
	}

	var periodPtr *string
	if rawPeriod := strings.TrimSpace(f.PeriodType); rawPeriod != "" && rawPeriod != "all" {
		if !isValidPeriodType(rawPeriod) {
			errs = append(errs, response.FieldError{Field: "period_type", Message: "Filter period_type tidak valid."})
		} else {
			periodPtr = &rawPeriod
		}
	}

	var startDate, endDate pgtype.Date
	if strings.TrimSpace(f.StartDate) != "" {
		d, err := parseDateStrict(f.StartDate)
		if err != nil {
			errs = append(errs, response.FieldError{Field: "start_date", Message: "Format start_date harus YYYY-MM-DD."})
		} else {
			startDate = d
		}
	}
	if strings.TrimSpace(f.EndDate) != "" {
		d, err := parseDateStrict(f.EndDate)
		if err != nil {
			errs = append(errs, response.FieldError{Field: "end_date", Message: "Format end_date harus YYYY-MM-DD."})
		} else {
			endDate = d
		}
	}
	if startDate.Valid && endDate.Valid && endDate.Time.Before(startDate.Time) {
		errs = append(errs, response.FieldError{Field: "end_date", Message: "Tanggal akhir tidak boleh sebelum tanggal mulai."})
	}

	if len(errs) > 0 {
		return nil, response.Meta{}, &ValidationError{Fields: errs}
	}

	var searchPtr *string
	if q := strings.TrimSpace(f.Query); q != "" {
		searchPtr = &q
	}

	total, err := s.queries.CountReflectionEntriesByUser(ctx, sqlc.CountReflectionEntriesByUserParams{
		UserID:       userID,
		ArchivedMode: &archivedMode,
		TemplateID:   templateUUID,
		PeriodType:   periodPtr,
		StartDate:    startDate,
		EndDate:      endDate,
		SearchQuery:  searchPtr,
	})
	if err != nil {
		return nil, response.Meta{}, err
	}

	rows, err := s.queries.ListReflectionEntriesByUser(ctx, sqlc.ListReflectionEntriesByUserParams{
		UserID:       userID,
		ArchivedMode: &archivedMode,
		TemplateID:   templateUUID,
		PeriodType:   periodPtr,
		StartDate:    startDate,
		EndDate:      endDate,
		SearchQuery:  searchPtr,
		Limit:        int32(perPage),
		Offset:       int32(offset64),
	})
	if err != nil {
		return nil, response.Meta{}, err
	}

	items := make([]ReflectionEntryDTO, 0, len(rows))
	for _, r := range rows {
		items = append(items, toEntryDTOFromListRow(r))
	}

	totalPages64 := int64(1)
	if total > 0 {
		totalPages64 = (total + perPage - 1) / perPage
	}

	meta := response.Meta{
		Page:       int(page),
		PerPage:    int(perPage),
		Total:      int(total),
		TotalPages: int(totalPages64),
	}
	return items, meta, nil
}

func (s *Service) CreateEntry(ctx context.Context, userID uuid.UUID, req CreateEntryRequest) (ReflectionEntryDTO, error) {
	title, entryDate, periodType, isDraft, errs := ValidateCreateEntry(req)

	var templateNull uuid.NullUUID
	if req.TemplateID != nil {
		if _, err := s.queries.GetReflectionTemplateByID(ctx, sqlc.GetReflectionTemplateByIDParams{
			ID:     *req.TemplateID,
			UserID: userID,
		}); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				errs = append(errs, response.FieldError{Field: "template_id", Message: "Template refleksi tidak ditemukan."})
			} else {
				return ReflectionEntryDTO{}, err
			}
		} else {
			templateNull = uuid.NullUUID{UUID: *req.TemplateID, Valid: true}
		}
	}

	if len(errs) > 0 {
		return ReflectionEntryDTO{}, &ValidationError{Fields: errs}
	}

	responsesJSON, err := json.Marshal(normalizeResponses(req.Responses))
	if err != nil {
		return ReflectionEntryDTO{}, err
	}

	newID, err := uuidutil.NewV7()
	if err != nil {
		return ReflectionEntryDTO{}, err
	}

	created, err := s.queries.CreateReflectionEntry(ctx, sqlc.CreateReflectionEntryParams{
		ID:         newID,
		UserID:     userID,
		TemplateID: templateNull,
		Title:      title,
		EntryDate:  entryDate,
		PeriodType: periodType,
		Responses:  responsesJSON,
		IsDraft:    isDraft,
	})
	if err != nil {
		return ReflectionEntryDTO{}, err
	}

	row, err := s.queries.GetReflectionEntryByID(ctx, sqlc.GetReflectionEntryByIDParams{
		ID:     created.ID,
		UserID: userID,
	})
	if err != nil {
		return ReflectionEntryDTO{}, err
	}
	return toEntryDTOFromRow(row), nil
}

func (s *Service) GetEntry(ctx context.Context, userID, entryID uuid.UUID) (ReflectionEntryDTO, error) {
	row, err := s.queries.GetReflectionEntryByID(ctx, sqlc.GetReflectionEntryByIDParams{
		ID:     entryID,
		UserID: userID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ReflectionEntryDTO{}, ErrEntryNotFound
		}
		return ReflectionEntryDTO{}, err
	}
	return toEntryDTOFromRow(row), nil
}

func (s *Service) UpdateEntry(ctx context.Context, userID, entryID uuid.UUID, req UpdateEntryRequest) (ReflectionEntryDTO, error) {
	existing, err := s.queries.GetReflectionEntryByID(ctx, sqlc.GetReflectionEntryByIDParams{
		ID:     entryID,
		UserID: userID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ReflectionEntryDTO{}, ErrEntryNotFound
		}
		return ReflectionEntryDTO{}, err
	}

	title := existing.Title
	entryDate := existing.EntryDate
	periodType := existing.PeriodType
	responsesMap := decodeResponses(existing.Responses)
	isDraft := existing.IsDraft
	var errs []response.FieldError

	if req.Title.Set {
		if req.Title.Value == nil || strings.TrimSpace(*req.Title.Value) == "" {
			errs = append(errs, response.FieldError{Field: "title", Message: "Judul refleksi wajib diisi."})
		} else if len([]rune(strings.TrimSpace(*req.Title.Value))) > 200 {
			errs = append(errs, response.FieldError{Field: "title", Message: "Judul refleksi maksimal 200 karakter."})
		} else {
			title = strings.TrimSpace(*req.Title.Value)
		}
	}

	if req.EntryDate.Set {
		if req.EntryDate.Value == nil {
			errs = append(errs, response.FieldError{Field: "entry_date", Message: "Tanggal refleksi wajib diisi."})
		} else {
			parsed, err := parseDateStrict(*req.EntryDate.Value)
			if err != nil {
				errs = append(errs, response.FieldError{Field: "entry_date", Message: "Format tanggal refleksi harus YYYY-MM-DD."})
			} else {
				entryDate = parsed
			}
		}
	}

	if req.PeriodType.Set {
		if req.PeriodType.Value == nil || !isValidPeriodType(strings.TrimSpace(*req.PeriodType.Value)) {
			errs = append(errs, response.FieldError{Field: "period_type", Message: "Periode harus daily, weekly, monthly, atau freeform."})
		} else {
			periodType = strings.TrimSpace(*req.PeriodType.Value)
		}
	}

	if req.Responses.Set {
		if req.Responses.Value == nil {
			responsesMap = map[string]string{}
		} else {
			responsesMap = normalizeResponses(*req.Responses.Value)
		}
	}

	if req.IsDraft.Set && req.IsDraft.Value != nil {
		isDraft = *req.IsDraft.Value
	}

	if len(errs) > 0 {
		return ReflectionEntryDTO{}, &ValidationError{Fields: errs}
	}

	responsesJSON, err := json.Marshal(responsesMap)
	if err != nil {
		return ReflectionEntryDTO{}, err
	}

	if _, err := s.queries.UpdateReflectionEntry(ctx, sqlc.UpdateReflectionEntryParams{
		ID:         entryID,
		UserID:     userID,
		Title:      title,
		EntryDate:  entryDate,
		PeriodType: periodType,
		Responses:  responsesJSON,
		IsDraft:    isDraft,
	}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ReflectionEntryDTO{}, ErrEntryNotFound
		}
		return ReflectionEntryDTO{}, err
	}

	updatedRow, err := s.queries.GetReflectionEntryByID(ctx, sqlc.GetReflectionEntryByIDParams{
		ID:     entryID,
		UserID: userID,
	})
	if err != nil {
		return ReflectionEntryDTO{}, err
	}
	return toEntryDTOFromRow(updatedRow), nil
}

func (s *Service) ArchiveEntry(ctx context.Context, userID, entryID uuid.UUID, archived bool) (ReflectionEntryDTO, error) {
	if _, err := s.queries.ArchiveReflectionEntry(ctx, sqlc.ArchiveReflectionEntryParams{
		ID:       entryID,
		UserID:   userID,
		Archived: archived,
	}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ReflectionEntryDTO{}, ErrEntryNotFound
		}
		return ReflectionEntryDTO{}, err
	}

	row, err := s.queries.GetReflectionEntryByID(ctx, sqlc.GetReflectionEntryByIDParams{
		ID:     entryID,
		UserID: userID,
	})
	if err != nil {
		return ReflectionEntryDTO{}, err
	}
	return toEntryDTOFromRow(row), nil
}

func (s *Service) DeleteEntry(ctx context.Context, userID, entryID uuid.UUID) error {
	rowsAffected, err := s.queries.SoftDeleteReflectionEntry(ctx, sqlc.SoftDeleteReflectionEntryParams{
		ID:     entryID,
		UserID: userID,
	})
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrEntryNotFound
	}
	return nil
}

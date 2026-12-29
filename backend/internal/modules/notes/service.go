package notes

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/firdyridho/pleriva/backend/internal/db/sqlc"
	"github.com/firdyridho/pleriva/backend/internal/shared/response"
	uuidutil "github.com/firdyridho/pleriva/backend/internal/shared/uuid"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var (
	ErrNoteNotFound    = errors.New("personal note not found")
	ErrInvalidCategory = errors.New("category not found")
)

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

type NoteBlock struct {
	ID       string  `json:"id"`
	Type     string  `json:"type"`
	Content  string  `json:"content"`
	Checked  *bool   `json:"checked,omitempty"`
	Language *string `json:"language,omitempty"`
}

type NoteDTO struct {
	ID               uuid.UUID   `json:"id"`
	CategoryID       *uuid.UUID  `json:"category_id"`
	CategoryName     *string     `json:"category_name"`
	CategoryColorHex *string     `json:"category_color_hex"`
	Title            string      `json:"title"`
	ContentBlocks    []NoteBlock `json:"content_blocks"`
	IsPinned         bool        `json:"is_pinned"`
	ArchivedAt       *time.Time  `json:"archived_at"`
	CreatedAt        time.Time   `json:"created_at"`
	UpdatedAt        time.Time   `json:"updated_at"`
}

type ListNotesFilter struct {
	Page         int64
	PerPage      int64
	ArchivedMode string
	CategoryID   string
	Pinned       string
	Query        string
}

type CreateNoteRequest struct {
	Title         string      `json:"title"`
	CategoryID    *uuid.UUID  `json:"category_id"`
	ContentBlocks []NoteBlock `json:"content_blocks"`
	IsPinned      bool        `json:"is_pinned"`
}

type UpdateNoteRequest struct {
	Title         Optional[string]      `json:"title"`
	CategoryID    Optional[uuid.UUID]   `json:"category_id"`
	ContentBlocks Optional[[]NoteBlock] `json:"content_blocks"`
	IsPinned      Optional[bool]        `json:"is_pinned"`
}

type ArchiveNoteRequest struct {
	Archived bool `json:"archived"`
}

func isValidBlockType(t string) bool {
	switch t {
	case "heading", "paragraph", "bullet_list", "numbered_list", "checklist", "quote", "code", "divider":
		return true
	default:
		return false
	}
}

func NormalizeBlocks(blocks []NoteBlock) ([]NoteBlock, []response.FieldError) {
	if len(blocks) == 0 {
		return []NoteBlock{}, nil
	}
	if len(blocks) > 500 {
		return nil, []response.FieldError{{Field: "content_blocks", Message: "Jumlah blok maksimal 500 per catatan."}}
	}

	out := make([]NoteBlock, 0, len(blocks))
	seenIDs := make(map[string]struct{}, len(blocks))
	var errs []response.FieldError

	for idx, raw := range blocks {
		blockType := strings.TrimSpace(raw.Type)
		if !isValidBlockType(blockType) {
			errs = append(errs, response.FieldError{
				Field:   fmt.Sprintf("content_blocks.%d.type", idx),
				Message: "Tipe blok catatan tidak valid.",
			})
			continue
		}

		blockID := strings.TrimSpace(raw.ID)
		if blockID == "" {
			if id, err := uuidutil.NewV7(); err == nil {
				blockID = id.String()
			} else {
				blockID = uuid.NewString()
			}
		}
		if _, dup := seenIDs[blockID]; dup {
			if id, err := uuidutil.NewV7(); err == nil {
				blockID = id.String()
			} else {
				blockID = uuid.NewString()
			}
		}
		seenIDs[blockID] = struct{}{}

		clean := NoteBlock{
			ID:      blockID,
			Type:    blockType,
			Content: raw.Content,
		}

		if blockType == "divider" {
			clean.Content = ""
		}
		if blockType == "checklist" {
			checked := false
			if raw.Checked != nil {
				checked = *raw.Checked
			}
			clean.Checked = &checked
		}
		if blockType == "code" && raw.Language != nil {
			lang := strings.TrimSpace(*raw.Language)
			if lang != "" {
				if len([]rune(lang)) > 40 {
					lang = string([]rune(lang)[:40])
				}
				clean.Language = &lang
			}
		}

		out = append(out, clean)
	}

	if len(errs) > 0 {
		return nil, errs
	}
	return out, nil
}

func decodeBlocks(raw []byte) []NoteBlock {
	if len(raw) == 0 {
		return []NoteBlock{}
	}
	var items []NoteBlock
	if err := json.Unmarshal(raw, &items); err != nil || items == nil {
		return []NoteBlock{}
	}
	return items
}

func toNoteDTOFromRow(r sqlc.GetNoteByIDRow) NoteDTO {
	var catID *uuid.UUID
	if r.CategoryID.Valid {
		v := r.CategoryID.UUID
		catID = &v
	}
	return NoteDTO{
		ID:               r.ID,
		CategoryID:       catID,
		CategoryName:     r.CategoryName,
		CategoryColorHex: r.CategoryColorHex,
		Title:            r.Title,
		ContentBlocks:    decodeBlocks(r.ContentBlocks),
		IsPinned:         r.IsPinned,
		ArchivedAt:       r.ArchivedAt,
		CreatedAt:        r.CreatedAt,
		UpdatedAt:        r.UpdatedAt,
	}
}

func toNoteDTOFromListRow(r sqlc.ListNotesByUserRow) NoteDTO {
	return toNoteDTOFromRow(sqlc.GetNoteByIDRow(r))
}

func (s *Service) verifyCategoryOwnership(ctx context.Context, userID uuid.UUID, categoryID *uuid.UUID) (uuid.NullUUID, error) {
	if categoryID == nil {
		return uuid.NullUUID{Valid: false}, nil
	}
	if _, err := s.queries.GetCategoryByID(ctx, sqlc.GetCategoryByIDParams{
		ID:     *categoryID,
		UserID: userID,
	}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return uuid.NullUUID{}, ErrInvalidCategory
		}
		return uuid.NullUUID{}, err
	}
	return uuid.NullUUID{UUID: *categoryID, Valid: true}, nil
}

func (s *Service) List(ctx context.Context, userID uuid.UUID, f ListNotesFilter) ([]NoteDTO, response.Meta, error) {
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

	var catPtr *string
	rawCat := strings.TrimSpace(f.CategoryID)
	if rawCat != "" && rawCat != "all" {
		if rawCat == "uncategorized" || rawCat == "none" || rawCat == "null" {
			v := "uncategorized"
			catPtr = &v
		} else {
			parsedCat, err := uuid.Parse(rawCat)
			if err != nil {
				errs = append(errs, response.FieldError{Field: "category_id", Message: "Format category_id tidak valid."})
			} else {
				v := parsedCat.String()
				catPtr = &v
			}
		}
	}

	var pinnedPtr *bool
	rawPinned := strings.ToLower(strings.TrimSpace(f.Pinned))
	if rawPinned != "" && rawPinned != "all" {
		switch rawPinned {
		case "true":
			b := true
			pinnedPtr = &b
		case "false":
			b := false
			pinnedPtr = &b
		default:
			errs = append(errs, response.FieldError{Field: "pinned", Message: "Parameter pinned harus true atau false."})
		}
	}

	if len(errs) > 0 {
		return nil, response.Meta{}, &ValidationError{Fields: errs}
	}

	var searchPtr *string
	if q := strings.TrimSpace(f.Query); q != "" {
		searchPtr = &q
	}

	total, err := s.queries.CountNotesByUser(ctx, sqlc.CountNotesByUserParams{
		UserID:         userID,
		ArchivedMode:   &archivedMode,
		CategoryFilter: catPtr,
		PinnedFilter:   pinnedPtr,
		SearchQuery:    searchPtr,
	})
	if err != nil {
		return nil, response.Meta{}, err
	}

	rows, err := s.queries.ListNotesByUser(ctx, sqlc.ListNotesByUserParams{
		UserID:         userID,
		ArchivedMode:   &archivedMode,
		CategoryFilter: catPtr,
		PinnedFilter:   pinnedPtr,
		SearchQuery:    searchPtr,
		Limit:          int32(perPage),
		Offset:         int32(offset64),
	})
	if err != nil {
		return nil, response.Meta{}, err
	}

	items := make([]NoteDTO, 0, len(rows))
	for _, r := range rows {
		items = append(items, toNoteDTOFromListRow(r))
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

func (s *Service) Create(ctx context.Context, userID uuid.UUID, req CreateNoteRequest) (NoteDTO, error) {
	var errs []response.FieldError

	title := strings.TrimSpace(req.Title)
	if title == "" {
		errs = append(errs, response.FieldError{Field: "title", Message: "Judul catatan wajib diisi."})
	} else if len([]rune(title)) > 200 {
		errs = append(errs, response.FieldError{Field: "title", Message: "Judul catatan maksimal 200 karakter."})
	}

	blocks, bErrs := NormalizeBlocks(req.ContentBlocks)
	errs = append(errs, bErrs...)

	catNull, err := s.verifyCategoryOwnership(ctx, userID, req.CategoryID)
	if err != nil {
		if errors.Is(err, ErrInvalidCategory) {
			errs = append(errs, response.FieldError{Field: "category_id", Message: "Kategori tidak ditemukan."})
		} else {
			return NoteDTO{}, err
		}
	}

	if len(errs) > 0 {
		return NoteDTO{}, &ValidationError{Fields: errs}
	}

	blocksJSON, err := json.Marshal(blocks)
	if err != nil {
		return NoteDTO{}, err
	}

	newID, err := uuidutil.NewV7()
	if err != nil {
		return NoteDTO{}, err
	}

	created, err := s.queries.CreateNote(ctx, sqlc.CreateNoteParams{
		ID:            newID,
		UserID:        userID,
		CategoryID:    catNull,
		Title:         title,
		ContentBlocks: blocksJSON,
		IsPinned:      req.IsPinned,
	})
	if err != nil {
		return NoteDTO{}, err
	}

	row, err := s.queries.GetNoteByID(ctx, sqlc.GetNoteByIDParams{
		ID:     created.ID,
		UserID: userID,
	})
	if err != nil {
		return NoteDTO{}, err
	}
	return toNoteDTOFromRow(row), nil
}

func (s *Service) Get(ctx context.Context, userID, noteID uuid.UUID) (NoteDTO, error) {
	row, err := s.queries.GetNoteByID(ctx, sqlc.GetNoteByIDParams{
		ID:     noteID,
		UserID: userID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return NoteDTO{}, ErrNoteNotFound
		}
		return NoteDTO{}, err
	}
	return toNoteDTOFromRow(row), nil
}

func (s *Service) Update(ctx context.Context, userID, noteID uuid.UUID, req UpdateNoteRequest) (NoteDTO, error) {
	existing, err := s.queries.GetNoteByID(ctx, sqlc.GetNoteByIDParams{
		ID:     noteID,
		UserID: userID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return NoteDTO{}, ErrNoteNotFound
		}
		return NoteDTO{}, err
	}

	title := existing.Title
	catNull := existing.CategoryID
	blocks := decodeBlocks(existing.ContentBlocks)
	isPinned := existing.IsPinned
	var errs []response.FieldError

	if req.Title.Set {
		if req.Title.Value == nil || strings.TrimSpace(*req.Title.Value) == "" {
			errs = append(errs, response.FieldError{Field: "title", Message: "Judul catatan wajib diisi."})
		} else if len([]rune(strings.TrimSpace(*req.Title.Value))) > 200 {
			errs = append(errs, response.FieldError{Field: "title", Message: "Judul catatan maksimal 200 karakter."})
		} else {
			title = strings.TrimSpace(*req.Title.Value)
		}
	}

	if req.CategoryID.Set {
		verified, cErr := s.verifyCategoryOwnership(ctx, userID, req.CategoryID.Value)
		if cErr != nil {
			if errors.Is(cErr, ErrInvalidCategory) {
				errs = append(errs, response.FieldError{Field: "category_id", Message: "Kategori tidak ditemukan."})
			} else {
				return NoteDTO{}, cErr
			}
		} else {
			catNull = verified
		}
	}

	if req.ContentBlocks.Set {
		if req.ContentBlocks.Value == nil {
			blocks = []NoteBlock{}
		} else {
			normalized, bErrs := NormalizeBlocks(*req.ContentBlocks.Value)
			if len(bErrs) > 0 {
				errs = append(errs, bErrs...)
			} else {
				blocks = normalized
			}
		}
	}

	if req.IsPinned.Set && req.IsPinned.Value != nil {
		isPinned = *req.IsPinned.Value
	}

	if len(errs) > 0 {
		return NoteDTO{}, &ValidationError{Fields: errs}
	}

	blocksJSON, err := json.Marshal(blocks)
	if err != nil {
		return NoteDTO{}, err
	}

	if _, err := s.queries.UpdateNote(ctx, sqlc.UpdateNoteParams{
		ID:            noteID,
		UserID:        userID,
		CategoryID:    catNull,
		Title:         title,
		ContentBlocks: blocksJSON,
		IsPinned:      isPinned,
	}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return NoteDTO{}, ErrNoteNotFound
		}
		return NoteDTO{}, err
	}

	row, err := s.queries.GetNoteByID(ctx, sqlc.GetNoteByIDParams{
		ID:     noteID,
		UserID: userID,
	})
	if err != nil {
		return NoteDTO{}, err
	}
	return toNoteDTOFromRow(row), nil
}

func (s *Service) Archive(ctx context.Context, userID, noteID uuid.UUID, archived bool) (NoteDTO, error) {
	if _, err := s.queries.ArchiveNote(ctx, sqlc.ArchiveNoteParams{
		ID:       noteID,
		UserID:   userID,
		Archived: archived,
	}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return NoteDTO{}, ErrNoteNotFound
		}
		return NoteDTO{}, err
	}

	row, err := s.queries.GetNoteByID(ctx, sqlc.GetNoteByIDParams{
		ID:     noteID,
		UserID: userID,
	})
	if err != nil {
		return NoteDTO{}, err
	}
	return toNoteDTOFromRow(row), nil
}

func (s *Service) Delete(ctx context.Context, userID, noteID uuid.UUID) error {
	rowsAffected, err := s.queries.SoftDeleteNote(ctx, sqlc.SoftDeleteNoteParams{
		ID:     noteID,
		UserID: userID,
	})
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrNoteNotFound
	}
	return nil
}

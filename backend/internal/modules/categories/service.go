package categories

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"github.com/firdyridho/pleriva/backend/internal/db/sqlc"
	"github.com/firdyridho/pleriva/backend/internal/shared/response"
	uuidutil "github.com/firdyridho/pleriva/backend/internal/shared/uuid"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrCategoryNotFound = errors.New("category not found")
	ErrCategoryExists   = errors.New("category name already exists")
	hexColorPattern     = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)
	nonSlugChars        = regexp.MustCompile(`[^a-z0-9]+`)
)

type ValidationError struct {
	Fields []response.FieldError
}

func (v *ValidationError) Error() string {
	return "validation failed"
}

type StarterCategoryDef struct {
	Name     string
	Slug     string
	ColorHex string
}

// StarterCategories defines the 4 default Life Area categories seeded per user.
var StarterCategories = []StarterCategoryDef{
	{Name: "Kuliah", Slug: "kuliah", ColorHex: "#7773A3"},
	{Name: "Organisasi", Slug: "organisasi", ColorHex: "#51847C"},
	{Name: "Personal", Slug: "personal", ColorHex: "#738C78"},
	{Name: "Self-Dev", Slug: "self-dev", ColorHex: "#A9824C"},
}

// SeedStarterCategoriesTx inserts the 4 default starter categories inside an open DB transaction.
func SeedStarterCategoriesTx(ctx context.Context, qtx *sqlc.Queries, userID uuid.UUID) error {
	for _, item := range StarterCategories {
		id, err := uuidutil.NewV7()
		if err != nil {
			return err
		}
		slug := item.Slug
		if _, err := qtx.CreateCategory(ctx, sqlc.CreateCategoryParams{
			ID:        id,
			UserID:    userID,
			Name:      item.Name,
			Slug:      &slug,
			ColorHex:  item.ColorHex,
			IsDefault: true,
		}); err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				continue
			}
			return err
		}
	}
	return nil
}

func BuildSlug(name string) *string {
	s := strings.ToLower(strings.TrimSpace(name))
	s = nonSlugChars.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if s == "" {
		return nil
	}
	if len(s) > 80 {
		s = s[:80]
	}
	return &s
}

func ValidateCategoryInput(name, colorHex string) []response.FieldError {
	var errs []response.FieldError
	trimmedName := strings.TrimSpace(name)
	if trimmedName == "" {
		errs = append(errs, response.FieldError{Field: "name", Message: "Nama kategori wajib diisi."})
	} else if len([]rune(trimmedName)) > 80 {
		errs = append(errs, response.FieldError{Field: "name", Message: "Nama kategori maksimal 80 karakter."})
	}

	trimmedColor := strings.TrimSpace(colorHex)
	if !hexColorPattern.MatchString(trimmedColor) {
		errs = append(errs, response.FieldError{Field: "color_hex", Message: "Format warna harus hex 6 digit, misalnya #5B2633."})
	}
	return errs
}

type Service struct {
	pool    *pgxpool.Pool
	queries sqlc.Querier
}

func NewService(pool *pgxpool.Pool, queries sqlc.Querier) *Service {
	return &Service{
		pool:    pool,
		queries: queries,
	}
}

// List returns the user's categories and lazily seeds starter categories once for pre-Sprint-2 accounts.
func (s *Service) List(ctx context.Context, userID uuid.UUID, includeArchived bool) ([]CategoryDTO, error) {
	count, err := s.queries.CountAllCategoriesByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	if count == 0 && s.pool != nil {
		if err := s.seedStarterCategories(ctx, userID); err != nil {
			return nil, err
		}
	}

	rows, err := s.queries.ListCategoriesByUser(ctx, sqlc.ListCategoriesByUserParams{
		UserID:          userID,
		IncludeArchived: &includeArchived,
	})
	if err != nil {
		return nil, err
	}

	out := make([]CategoryDTO, 0, len(rows))
	for _, r := range rows {
		out = append(out, ToCategoryDTO(r))
	}
	return out, nil
}

func (s *Service) seedStarterCategories(ctx context.Context, userID uuid.UUID) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	qtx := sqlc.New(tx)
	if err := SeedStarterCategoriesTx(ctx, qtx, userID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *Service) Create(ctx context.Context, userID uuid.UUID, req CreateCategoryRequest) (*CategoryDTO, error) {
	if errs := ValidateCategoryInput(req.Name, req.ColorHex); len(errs) > 0 {
		return nil, &ValidationError{Fields: errs}
	}

	id, err := uuidutil.NewV7()
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(req.Name)
	color := strings.ToUpper(strings.TrimSpace(req.ColorHex))

	row, err := s.queries.CreateCategory(ctx, sqlc.CreateCategoryParams{
		ID:        id,
		UserID:    userID,
		Name:      name,
		Slug:      BuildSlug(name),
		ColorHex:  color,
		IsDefault: false,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrCategoryExists
		}
		return nil, err
	}

	dto := ToCategoryDTO(row)
	return &dto, nil
}

func (s *Service) Update(ctx context.Context, userID, categoryID uuid.UUID, req UpdateCategoryRequest) (*CategoryDTO, error) {
	if errs := ValidateCategoryInput(req.Name, req.ColorHex); len(errs) > 0 {
		return nil, &ValidationError{Fields: errs}
	}

	name := strings.TrimSpace(req.Name)
	color := strings.ToUpper(strings.TrimSpace(req.ColorHex))

	row, err := s.queries.UpdateCategory(ctx, sqlc.UpdateCategoryParams{
		ID:       categoryID,
		UserID:   userID,
		Name:     name,
		Slug:     BuildSlug(name),
		ColorHex: color,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrCategoryNotFound
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrCategoryExists
		}
		return nil, err
	}

	dto := ToCategoryDTO(row)
	return &dto, nil
}

func (s *Service) Archive(ctx context.Context, userID, categoryID uuid.UUID, archived bool) (*CategoryDTO, error) {
	row, err := s.queries.ArchiveCategory(ctx, sqlc.ArchiveCategoryParams{
		ID:       categoryID,
		UserID:   userID,
		Archived: archived,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrCategoryNotFound
		}
		return nil, err
	}

	dto := ToCategoryDTO(row)
	return &dto, nil
}

// Delete clears category_id on active user tasks and soft-deletes the category atomically.
func (s *Service) Delete(ctx context.Context, userID, categoryID uuid.UUID) error {
	if s.pool == nil {
		return s.deleteWithQuerier(ctx, s.queries, userID, categoryID)
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	qtx := sqlc.New(tx)
	if err := s.deleteWithQuerier(ctx, qtx, userID, categoryID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *Service) deleteWithQuerier(ctx context.Context, q sqlc.Querier, userID, categoryID uuid.UUID) error {
	if err := q.ClearTasksCategoryByUser(ctx, sqlc.ClearTasksCategoryByUserParams{
		UserID:     userID,
		CategoryID: uuid.NullUUID{UUID: categoryID, Valid: true},
	}); err != nil {
		return err
	}

	affected, err := q.SoftDeleteCategory(ctx, sqlc.SoftDeleteCategoryParams{
		ID:     categoryID,
		UserID: userID,
	})
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrCategoryNotFound
	}
	return nil
}

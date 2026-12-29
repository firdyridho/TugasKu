package sqlc

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

const archiveReflectionEntry = `-- name: ArchiveReflectionEntry :one
UPDATE reflection_entries
SET archived_at = CASE WHEN $3::BOOLEAN THEN COALESCE(archived_at, NOW()) ELSE NULL END,
    updated_at = NOW()
WHERE id = $1
  AND user_id = $2
  AND deleted_at IS NULL
RETURNING id, user_id, template_id, title, entry_date, period_type, responses, is_draft, archived_at, created_at, updated_at, deleted_at
`

type ArchiveReflectionEntryParams struct {
	ID       uuid.UUID `json:"id"`
	UserID   uuid.UUID `json:"user_id"`
	Archived bool      `json:"archived"`
}

func (q *Queries) ArchiveReflectionEntry(ctx context.Context, arg ArchiveReflectionEntryParams) (ReflectionEntry, error) {
	row := q.db.QueryRow(ctx, archiveReflectionEntry, arg.ID, arg.UserID, arg.Archived)
	var i ReflectionEntry
	err := row.Scan(
		&i.ID,
		&i.UserID,
		&i.TemplateID,
		&i.Title,
		&i.EntryDate,
		&i.PeriodType,
		&i.Responses,
		&i.IsDraft,
		&i.ArchivedAt,
		&i.CreatedAt,
		&i.UpdatedAt,
		&i.DeletedAt,
	)
	return i, err
}

const archiveReflectionTemplate = `-- name: ArchiveReflectionTemplate :one
UPDATE reflection_templates
SET archived_at = CASE WHEN $3::BOOLEAN THEN COALESCE(archived_at, NOW()) ELSE NULL END,
    updated_at = NOW()
WHERE id = $1
  AND user_id = $2
  AND is_system = FALSE
  AND deleted_at IS NULL
RETURNING id, user_id, title, slug, description, prompts, is_system, archived_at, created_at, updated_at, deleted_at
`

type ArchiveReflectionTemplateParams struct {
	ID       uuid.UUID `json:"id"`
	UserID   uuid.UUID `json:"user_id"`
	Archived bool      `json:"archived"`
}

func (q *Queries) ArchiveReflectionTemplate(ctx context.Context, arg ArchiveReflectionTemplateParams) (ReflectionTemplate, error) {
	row := q.db.QueryRow(ctx, archiveReflectionTemplate, arg.ID, arg.UserID, arg.Archived)
	var i ReflectionTemplate
	err := row.Scan(
		&i.ID,
		&i.UserID,
		&i.Title,
		&i.Slug,
		&i.Description,
		&i.Prompts,
		&i.IsSystem,
		&i.ArchivedAt,
		&i.CreatedAt,
		&i.UpdatedAt,
		&i.DeletedAt,
	)
	return i, err
}

const countReflectionEntriesByUser = `-- name: CountReflectionEntriesByUser :one
SELECT COUNT(*)::BIGINT
FROM reflection_entries re
WHERE re.user_id = $1
  AND re.deleted_at IS NULL
  AND (
      $2::TEXT = 'all'
      OR ($2::TEXT = 'archived' AND re.archived_at IS NOT NULL)
      OR (COALESCE($2::TEXT, 'active') = 'active' AND re.archived_at IS NULL)
  )
  AND ($3::UUID IS NULL OR re.template_id = $3::UUID)
  AND ($4::TEXT IS NULL OR re.period_type = $4::TEXT)
  AND ($5::DATE IS NULL OR re.entry_date >= $5::DATE)
  AND ($6::DATE IS NULL OR re.entry_date <= $6::DATE)
  AND (
      $7::TEXT IS NULL
      OR re.title ILIKE '%' || $7::TEXT || '%'
  )
`

type CountReflectionEntriesByUserParams struct {
	UserID       uuid.UUID     `json:"user_id"`
	ArchivedMode *string       `json:"archived_mode"`
	TemplateID   uuid.NullUUID `json:"template_id"`
	PeriodType   *string       `json:"period_type"`
	StartDate    pgtype.Date   `json:"start_date"`
	EndDate      pgtype.Date   `json:"end_date"`
	SearchQuery  *string       `json:"search_query"`
}

func (q *Queries) CountReflectionEntriesByUser(ctx context.Context, arg CountReflectionEntriesByUserParams) (int64, error) {
	row := q.db.QueryRow(ctx, countReflectionEntriesByUser,
		arg.UserID,
		arg.ArchivedMode,
		arg.TemplateID,
		arg.PeriodType,
		arg.StartDate,
		arg.EndDate,
		arg.SearchQuery,
	)
	var count int64
	err := row.Scan(&count)
	return count, err
}

const createReflectionEntry = `-- name: CreateReflectionEntry :one
INSERT INTO reflection_entries (
    id,
    user_id,
    template_id,
    title,
    entry_date,
    period_type,
    responses,
    is_draft
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8
)
RETURNING id, user_id, template_id, title, entry_date, period_type, responses, is_draft, archived_at, created_at, updated_at, deleted_at
`

type CreateReflectionEntryParams struct {
	ID         uuid.UUID     `json:"id"`
	UserID     uuid.UUID     `json:"user_id"`
	TemplateID uuid.NullUUID `json:"template_id"`
	Title      string        `json:"title"`
	EntryDate  pgtype.Date   `json:"entry_date"`
	PeriodType string        `json:"period_type"`
	Responses  []byte        `json:"responses"`
	IsDraft    bool          `json:"is_draft"`
}

func (q *Queries) CreateReflectionEntry(ctx context.Context, arg CreateReflectionEntryParams) (ReflectionEntry, error) {
	row := q.db.QueryRow(ctx, createReflectionEntry,
		arg.ID,
		arg.UserID,
		arg.TemplateID,
		arg.Title,
		arg.EntryDate,
		arg.PeriodType,
		arg.Responses,
		arg.IsDraft,
	)
	var i ReflectionEntry
	err := row.Scan(
		&i.ID,
		&i.UserID,
		&i.TemplateID,
		&i.Title,
		&i.EntryDate,
		&i.PeriodType,
		&i.Responses,
		&i.IsDraft,
		&i.ArchivedAt,
		&i.CreatedAt,
		&i.UpdatedAt,
		&i.DeletedAt,
	)
	return i, err
}

const createReflectionTemplate = `-- name: CreateReflectionTemplate :one
INSERT INTO reflection_templates (
    id,
    user_id,
    title,
    slug,
    description,
    prompts,
    is_system
) VALUES (
    $1, $2, $3, $4, $5, $6, FALSE
)
RETURNING id, user_id, title, slug, description, prompts, is_system, archived_at, created_at, updated_at, deleted_at
`

type CreateReflectionTemplateParams struct {
	ID          uuid.UUID     `json:"id"`
	UserID      uuid.NullUUID `json:"user_id"`
	Title       string        `json:"title"`
	Slug        *string       `json:"slug"`
	Description *string       `json:"description"`
	Prompts     []byte        `json:"prompts"`
}

func (q *Queries) CreateReflectionTemplate(ctx context.Context, arg CreateReflectionTemplateParams) (ReflectionTemplate, error) {
	row := q.db.QueryRow(ctx, createReflectionTemplate,
		arg.ID,
		arg.UserID,
		arg.Title,
		arg.Slug,
		arg.Description,
		arg.Prompts,
	)
	var i ReflectionTemplate
	err := row.Scan(
		&i.ID,
		&i.UserID,
		&i.Title,
		&i.Slug,
		&i.Description,
		&i.Prompts,
		&i.IsSystem,
		&i.ArchivedAt,
		&i.CreatedAt,
		&i.UpdatedAt,
		&i.DeletedAt,
	)
	return i, err
}

const getReflectionEntryByID = `-- name: GetReflectionEntryByID :one
SELECT
    re.id,
    re.user_id,
    re.template_id,
    re.title,
    re.entry_date,
    re.period_type,
    re.responses,
    re.is_draft,
    re.archived_at,
    re.created_at,
    re.updated_at,
    re.deleted_at,
    rt.title AS template_title,
    rt.slug AS template_slug,
    rt.prompts AS template_prompts,
    rt.is_system AS template_is_system
FROM reflection_entries re
LEFT JOIN reflection_templates rt ON rt.id = re.template_id AND rt.deleted_at IS NULL
WHERE re.id = $1
  AND re.user_id = $2
  AND re.deleted_at IS NULL
LIMIT 1
`

type GetReflectionEntryByIDParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

type GetReflectionEntryByIDRow struct {
	ID               uuid.UUID     `json:"id"`
	UserID           uuid.UUID     `json:"user_id"`
	TemplateID       uuid.NullUUID `json:"template_id"`
	Title            string        `json:"title"`
	EntryDate        pgtype.Date   `json:"entry_date"`
	PeriodType       string        `json:"period_type"`
	Responses        []byte        `json:"responses"`
	IsDraft          bool          `json:"is_draft"`
	ArchivedAt       *time.Time    `json:"archived_at"`
	CreatedAt        time.Time     `json:"created_at"`
	UpdatedAt        time.Time     `json:"updated_at"`
	DeletedAt        *time.Time    `json:"deleted_at"`
	TemplateTitle    *string       `json:"template_title"`
	TemplateSlug     *string       `json:"template_slug"`
	TemplatePrompts  []byte        `json:"template_prompts"`
	TemplateIsSystem *bool         `json:"template_is_system"`
}

func (q *Queries) GetReflectionEntryByID(ctx context.Context, arg GetReflectionEntryByIDParams) (GetReflectionEntryByIDRow, error) {
	row := q.db.QueryRow(ctx, getReflectionEntryByID, arg.ID, arg.UserID)
	var i GetReflectionEntryByIDRow
	err := row.Scan(
		&i.ID,
		&i.UserID,
		&i.TemplateID,
		&i.Title,
		&i.EntryDate,
		&i.PeriodType,
		&i.Responses,
		&i.IsDraft,
		&i.ArchivedAt,
		&i.CreatedAt,
		&i.UpdatedAt,
		&i.DeletedAt,
		&i.TemplateTitle,
		&i.TemplateSlug,
		&i.TemplatePrompts,
		&i.TemplateIsSystem,
	)
	return i, err
}

const getReflectionTemplateByID = `-- name: GetReflectionTemplateByID :one
SELECT
    id,
    user_id,
    title,
    slug,
    description,
    prompts,
    is_system,
    archived_at,
    created_at,
    updated_at,
    deleted_at
FROM reflection_templates
WHERE id = $1
  AND deleted_at IS NULL
  AND (is_system = TRUE OR user_id = $2)
LIMIT 1
`

type GetReflectionTemplateByIDParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) GetReflectionTemplateByID(ctx context.Context, arg GetReflectionTemplateByIDParams) (ReflectionTemplate, error) {
	row := q.db.QueryRow(ctx, getReflectionTemplateByID, arg.ID, arg.UserID)
	var i ReflectionTemplate
	err := row.Scan(
		&i.ID,
		&i.UserID,
		&i.Title,
		&i.Slug,
		&i.Description,
		&i.Prompts,
		&i.IsSystem,
		&i.ArchivedAt,
		&i.CreatedAt,
		&i.UpdatedAt,
		&i.DeletedAt,
	)
	return i, err
}

const listReflectionEntriesByUser = `-- name: ListReflectionEntriesByUser :many
SELECT
    re.id,
    re.user_id,
    re.template_id,
    re.title,
    re.entry_date,
    re.period_type,
    re.responses,
    re.is_draft,
    re.archived_at,
    re.created_at,
    re.updated_at,
    re.deleted_at,
    rt.title AS template_title,
    rt.slug AS template_slug,
    rt.prompts AS template_prompts,
    rt.is_system AS template_is_system
FROM reflection_entries re
LEFT JOIN reflection_templates rt ON rt.id = re.template_id AND rt.deleted_at IS NULL
WHERE re.user_id = $1
  AND re.deleted_at IS NULL
  AND (
      $2::TEXT = 'all'
      OR ($2::TEXT = 'archived' AND re.archived_at IS NOT NULL)
      OR (COALESCE($2::TEXT, 'active') = 'active' AND re.archived_at IS NULL)
  )
  AND ($3::UUID IS NULL OR re.template_id = $3::UUID)
  AND ($4::TEXT IS NULL OR re.period_type = $4::TEXT)
  AND ($5::DATE IS NULL OR re.entry_date >= $5::DATE)
  AND ($6::DATE IS NULL OR re.entry_date <= $6::DATE)
  AND (
      $7::TEXT IS NULL
      OR re.title ILIKE '%' || $7::TEXT || '%'
  )
ORDER BY re.entry_date DESC, re.updated_at DESC, re.created_at DESC
LIMIT $8 OFFSET $9
`

type ListReflectionEntriesByUserParams struct {
	UserID       uuid.UUID     `json:"user_id"`
	ArchivedMode *string       `json:"archived_mode"`
	TemplateID   uuid.NullUUID `json:"template_id"`
	PeriodType   *string       `json:"period_type"`
	StartDate    pgtype.Date   `json:"start_date"`
	EndDate      pgtype.Date   `json:"end_date"`
	SearchQuery  *string       `json:"search_query"`
	Limit        int32         `json:"limit"`
	Offset       int32         `json:"offset"`
}

type ListReflectionEntriesByUserRow struct {
	ID               uuid.UUID     `json:"id"`
	UserID           uuid.UUID     `json:"user_id"`
	TemplateID       uuid.NullUUID `json:"template_id"`
	Title            string        `json:"title"`
	EntryDate        pgtype.Date   `json:"entry_date"`
	PeriodType       string        `json:"period_type"`
	Responses        []byte        `json:"responses"`
	IsDraft          bool          `json:"is_draft"`
	ArchivedAt       *time.Time    `json:"archived_at"`
	CreatedAt        time.Time     `json:"created_at"`
	UpdatedAt        time.Time     `json:"updated_at"`
	DeletedAt        *time.Time    `json:"deleted_at"`
	TemplateTitle    *string       `json:"template_title"`
	TemplateSlug     *string       `json:"template_slug"`
	TemplatePrompts  []byte        `json:"template_prompts"`
	TemplateIsSystem *bool         `json:"template_is_system"`
}

func (q *Queries) ListReflectionEntriesByUser(ctx context.Context, arg ListReflectionEntriesByUserParams) ([]ListReflectionEntriesByUserRow, error) {
	rows, err := q.db.Query(ctx, listReflectionEntriesByUser,
		arg.UserID,
		arg.ArchivedMode,
		arg.TemplateID,
		arg.PeriodType,
		arg.StartDate,
		arg.EndDate,
		arg.SearchQuery,
		arg.Limit,
		arg.Offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ListReflectionEntriesByUserRow{}
	for rows.Next() {
		var i ListReflectionEntriesByUserRow
		if err := rows.Scan(
			&i.ID,
			&i.UserID,
			&i.TemplateID,
			&i.Title,
			&i.EntryDate,
			&i.PeriodType,
			&i.Responses,
			&i.IsDraft,
			&i.ArchivedAt,
			&i.CreatedAt,
			&i.UpdatedAt,
			&i.DeletedAt,
			&i.TemplateTitle,
			&i.TemplateSlug,
			&i.TemplatePrompts,
			&i.TemplateIsSystem,
		); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

const listReflectionTemplatesByUser = `-- name: ListReflectionTemplatesByUser :many
SELECT
    id,
    user_id,
    title,
    slug,
    description,
    prompts,
    is_system,
    archived_at,
    created_at,
    updated_at,
    deleted_at
FROM reflection_templates
WHERE deleted_at IS NULL
  AND (is_system = TRUE OR user_id = $1)
  AND ($2::BOOLEAN IS TRUE OR archived_at IS NULL)
ORDER BY is_system DESC, created_at ASC
`

type ListReflectionTemplatesByUserParams struct {
	UserID          uuid.UUID `json:"user_id"`
	IncludeArchived bool      `json:"include_archived"`
}

func (q *Queries) ListReflectionTemplatesByUser(ctx context.Context, arg ListReflectionTemplatesByUserParams) ([]ReflectionTemplate, error) {
	rows, err := q.db.Query(ctx, listReflectionTemplatesByUser, arg.UserID, arg.IncludeArchived)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ReflectionTemplate{}
	for rows.Next() {
		var i ReflectionTemplate
		if err := rows.Scan(
			&i.ID,
			&i.UserID,
			&i.Title,
			&i.Slug,
			&i.Description,
			&i.Prompts,
			&i.IsSystem,
			&i.ArchivedAt,
			&i.CreatedAt,
			&i.UpdatedAt,
			&i.DeletedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

const softDeleteReflectionEntry = `-- name: SoftDeleteReflectionEntry :execrows
UPDATE reflection_entries
SET deleted_at = NOW(),
    updated_at = NOW()
WHERE id = $1
  AND user_id = $2
  AND deleted_at IS NULL
`

type SoftDeleteReflectionEntryParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) SoftDeleteReflectionEntry(ctx context.Context, arg SoftDeleteReflectionEntryParams) (int64, error) {
	result, err := q.db.Exec(ctx, softDeleteReflectionEntry, arg.ID, arg.UserID)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected(), nil
}

const softDeleteReflectionTemplate = `-- name: SoftDeleteReflectionTemplate :execrows
UPDATE reflection_templates
SET deleted_at = NOW(),
    updated_at = NOW()
WHERE id = $1
  AND user_id = $2
  AND is_system = FALSE
  AND deleted_at IS NULL
`

type SoftDeleteReflectionTemplateParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) SoftDeleteReflectionTemplate(ctx context.Context, arg SoftDeleteReflectionTemplateParams) (int64, error) {
	result, err := q.db.Exec(ctx, softDeleteReflectionTemplate, arg.ID, arg.UserID)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected(), nil
}

const updateReflectionEntry = `-- name: UpdateReflectionEntry :one
UPDATE reflection_entries
SET title = $3,
    entry_date = $4,
    period_type = $5,
    responses = $6,
    is_draft = $7,
    updated_at = NOW()
WHERE id = $1
  AND user_id = $2
  AND deleted_at IS NULL
RETURNING id, user_id, template_id, title, entry_date, period_type, responses, is_draft, archived_at, created_at, updated_at, deleted_at
`

type UpdateReflectionEntryParams struct {
	ID         uuid.UUID   `json:"id"`
	UserID     uuid.UUID   `json:"user_id"`
	Title      string      `json:"title"`
	EntryDate  pgtype.Date `json:"entry_date"`
	PeriodType string      `json:"period_type"`
	Responses  []byte      `json:"responses"`
	IsDraft    bool        `json:"is_draft"`
}

func (q *Queries) UpdateReflectionEntry(ctx context.Context, arg UpdateReflectionEntryParams) (ReflectionEntry, error) {
	row := q.db.QueryRow(ctx, updateReflectionEntry,
		arg.ID,
		arg.UserID,
		arg.Title,
		arg.EntryDate,
		arg.PeriodType,
		arg.Responses,
		arg.IsDraft,
	)
	var i ReflectionEntry
	err := row.Scan(
		&i.ID,
		&i.UserID,
		&i.TemplateID,
		&i.Title,
		&i.EntryDate,
		&i.PeriodType,
		&i.Responses,
		&i.IsDraft,
		&i.ArchivedAt,
		&i.CreatedAt,
		&i.UpdatedAt,
		&i.DeletedAt,
	)
	return i, err
}

const updateReflectionTemplate = `-- name: UpdateReflectionTemplate :one
UPDATE reflection_templates
SET title = $3,
    description = $4,
    prompts = $5,
    updated_at = NOW()
WHERE id = $1
  AND user_id = $2
  AND is_system = FALSE
  AND deleted_at IS NULL
RETURNING id, user_id, title, slug, description, prompts, is_system, archived_at, created_at, updated_at, deleted_at
`

type UpdateReflectionTemplateParams struct {
	ID          uuid.UUID `json:"id"`
	UserID      uuid.UUID `json:"user_id"`
	Title       string    `json:"title"`
	Description *string   `json:"description"`
	Prompts     []byte    `json:"prompts"`
}

func (q *Queries) UpdateReflectionTemplate(ctx context.Context, arg UpdateReflectionTemplateParams) (ReflectionTemplate, error) {
	row := q.db.QueryRow(ctx, updateReflectionTemplate,
		arg.ID,
		arg.UserID,
		arg.Title,
		arg.Description,
		arg.Prompts,
	)
	var i ReflectionTemplate
	err := row.Scan(
		&i.ID,
		&i.UserID,
		&i.Title,
		&i.Slug,
		&i.Description,
		&i.Prompts,
		&i.IsSystem,
		&i.ArchivedAt,
		&i.CreatedAt,
		&i.UpdatedAt,
		&i.DeletedAt,
	)
	return i, err
}

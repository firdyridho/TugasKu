package sqlc

import (
	"context"
	"time"

	"github.com/google/uuid"
)

const archiveNote = `-- name: ArchiveNote :one
UPDATE personal_notes
SET archived_at = CASE WHEN $3::BOOLEAN THEN COALESCE(archived_at, NOW()) ELSE NULL END,
    updated_at = NOW()
WHERE id = $1
  AND user_id = $2
  AND deleted_at IS NULL
RETURNING id, user_id, category_id, title, content_blocks, is_pinned, archived_at, created_at, updated_at, deleted_at
`

type ArchiveNoteParams struct {
	ID       uuid.UUID `json:"id"`
	UserID   uuid.UUID `json:"user_id"`
	Archived bool      `json:"archived"`
}

func (q *Queries) ArchiveNote(ctx context.Context, arg ArchiveNoteParams) (PersonalNote, error) {
	row := q.db.QueryRow(ctx, archiveNote, arg.ID, arg.UserID, arg.Archived)
	var i PersonalNote
	err := row.Scan(
		&i.ID,
		&i.UserID,
		&i.CategoryID,
		&i.Title,
		&i.ContentBlocks,
		&i.IsPinned,
		&i.ArchivedAt,
		&i.CreatedAt,
		&i.UpdatedAt,
		&i.DeletedAt,
	)
	return i, err
}

const countNotesByUser = `-- name: CountNotesByUser :one
SELECT COUNT(*)::BIGINT
FROM personal_notes n
WHERE n.user_id = $1
  AND n.deleted_at IS NULL
  AND (
      $2::TEXT = 'all'
      OR ($2::TEXT = 'archived' AND n.archived_at IS NOT NULL)
      OR (COALESCE($2::TEXT, 'active') = 'active' AND n.archived_at IS NULL)
  )
  AND (
      $3::TEXT IS NULL
      OR ($3::TEXT = 'uncategorized' AND n.category_id IS NULL)
      OR ($3::TEXT <> 'uncategorized' AND n.category_id::TEXT = $3::TEXT)
  )
  AND ($4::BOOLEAN IS NULL OR n.is_pinned = $4::BOOLEAN)
  AND (
      $5::TEXT IS NULL
      OR n.title ILIKE '%' || $5::TEXT || '%'
      OR EXISTS (
          SELECT 1
          FROM jsonb_array_elements(n.content_blocks) AS elem
          WHERE COALESCE(elem->>'content', '') ILIKE '%' || $5::TEXT || '%'
      )
  )
`

type CountNotesByUserParams struct {
	UserID         uuid.UUID `json:"user_id"`
	ArchivedMode   *string   `json:"archived_mode"`
	CategoryFilter *string   `json:"category_filter"`
	PinnedFilter   *bool     `json:"pinned_filter"`
	SearchQuery    *string   `json:"search_query"`
}

func (q *Queries) CountNotesByUser(ctx context.Context, arg CountNotesByUserParams) (int64, error) {
	row := q.db.QueryRow(ctx, countNotesByUser,
		arg.UserID,
		arg.ArchivedMode,
		arg.CategoryFilter,
		arg.PinnedFilter,
		arg.SearchQuery,
	)
	var count int64
	err := row.Scan(&count)
	return count, err
}

const createNote = `-- name: CreateNote :one
INSERT INTO personal_notes (
    id,
    user_id,
    category_id,
    title,
    content_blocks,
    is_pinned
) VALUES (
    $1, $2, $3, $4, $5, $6
)
RETURNING id, user_id, category_id, title, content_blocks, is_pinned, archived_at, created_at, updated_at, deleted_at
`

type CreateNoteParams struct {
	ID            uuid.UUID     `json:"id"`
	UserID        uuid.UUID     `json:"user_id"`
	CategoryID    uuid.NullUUID `json:"category_id"`
	Title         string        `json:"title"`
	ContentBlocks []byte        `json:"content_blocks"`
	IsPinned      bool          `json:"is_pinned"`
}

func (q *Queries) CreateNote(ctx context.Context, arg CreateNoteParams) (PersonalNote, error) {
	row := q.db.QueryRow(ctx, createNote,
		arg.ID,
		arg.UserID,
		arg.CategoryID,
		arg.Title,
		arg.ContentBlocks,
		arg.IsPinned,
	)
	var i PersonalNote
	err := row.Scan(
		&i.ID,
		&i.UserID,
		&i.CategoryID,
		&i.Title,
		&i.ContentBlocks,
		&i.IsPinned,
		&i.ArchivedAt,
		&i.CreatedAt,
		&i.UpdatedAt,
		&i.DeletedAt,
	)
	return i, err
}

const getNoteByID = `-- name: GetNoteByID :one
SELECT
    n.id,
    n.user_id,
    n.category_id,
    n.title,
    n.content_blocks,
    n.is_pinned,
    n.archived_at,
    n.created_at,
    n.updated_at,
    n.deleted_at,
    c.name AS category_name,
    c.color_hex AS category_color_hex
FROM personal_notes n
LEFT JOIN categories c ON c.id = n.category_id AND c.deleted_at IS NULL
WHERE n.id = $1
  AND n.user_id = $2
  AND n.deleted_at IS NULL
LIMIT 1
`

type GetNoteByIDParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

type GetNoteByIDRow struct {
	ID               uuid.UUID     `json:"id"`
	UserID           uuid.UUID     `json:"user_id"`
	CategoryID       uuid.NullUUID `json:"category_id"`
	Title            string        `json:"title"`
	ContentBlocks    []byte        `json:"content_blocks"`
	IsPinned         bool          `json:"is_pinned"`
	ArchivedAt       *time.Time    `json:"archived_at"`
	CreatedAt        time.Time     `json:"created_at"`
	UpdatedAt        time.Time     `json:"updated_at"`
	DeletedAt        *time.Time    `json:"deleted_at"`
	CategoryName     *string       `json:"category_name"`
	CategoryColorHex *string       `json:"category_color_hex"`
}

func (q *Queries) GetNoteByID(ctx context.Context, arg GetNoteByIDParams) (GetNoteByIDRow, error) {
	row := q.db.QueryRow(ctx, getNoteByID, arg.ID, arg.UserID)
	var i GetNoteByIDRow
	err := row.Scan(
		&i.ID,
		&i.UserID,
		&i.CategoryID,
		&i.Title,
		&i.ContentBlocks,
		&i.IsPinned,
		&i.ArchivedAt,
		&i.CreatedAt,
		&i.UpdatedAt,
		&i.DeletedAt,
		&i.CategoryName,
		&i.CategoryColorHex,
	)
	return i, err
}

const listNotesByUser = `-- name: ListNotesByUser :many
SELECT
    n.id,
    n.user_id,
    n.category_id,
    n.title,
    n.content_blocks,
    n.is_pinned,
    n.archived_at,
    n.created_at,
    n.updated_at,
    n.deleted_at,
    c.name AS category_name,
    c.color_hex AS category_color_hex
FROM personal_notes n
LEFT JOIN categories c ON c.id = n.category_id AND c.deleted_at IS NULL
WHERE n.user_id = $1
  AND n.deleted_at IS NULL
  AND (
      $2::TEXT = 'all'
      OR ($2::TEXT = 'archived' AND n.archived_at IS NOT NULL)
      OR (COALESCE($2::TEXT, 'active') = 'active' AND n.archived_at IS NULL)
  )
  AND (
      $3::TEXT IS NULL
      OR ($3::TEXT = 'uncategorized' AND n.category_id IS NULL)
      OR ($3::TEXT <> 'uncategorized' AND n.category_id::TEXT = $3::TEXT)
  )
  AND ($4::BOOLEAN IS NULL OR n.is_pinned = $4::BOOLEAN)
  AND (
      $5::TEXT IS NULL
      OR n.title ILIKE '%' || $5::TEXT || '%'
      OR EXISTS (
          SELECT 1
          FROM jsonb_array_elements(n.content_blocks) AS elem
          WHERE COALESCE(elem->>'content', '') ILIKE '%' || $5::TEXT || '%'
      )
  )
ORDER BY n.is_pinned DESC, n.updated_at DESC, n.created_at DESC
LIMIT $6 OFFSET $7
`

type ListNotesByUserParams struct {
	UserID         uuid.UUID `json:"user_id"`
	ArchivedMode   *string   `json:"archived_mode"`
	CategoryFilter *string   `json:"category_filter"`
	PinnedFilter   *bool     `json:"pinned_filter"`
	SearchQuery    *string   `json:"search_query"`
	Limit          int32     `json:"limit"`
	Offset         int32     `json:"offset"`
}

type ListNotesByUserRow struct {
	ID               uuid.UUID     `json:"id"`
	UserID           uuid.UUID     `json:"user_id"`
	CategoryID       uuid.NullUUID `json:"category_id"`
	Title            string        `json:"title"`
	ContentBlocks    []byte        `json:"content_blocks"`
	IsPinned         bool          `json:"is_pinned"`
	ArchivedAt       *time.Time    `json:"archived_at"`
	CreatedAt        time.Time     `json:"created_at"`
	UpdatedAt        time.Time     `json:"updated_at"`
	DeletedAt        *time.Time    `json:"deleted_at"`
	CategoryName     *string       `json:"category_name"`
	CategoryColorHex *string       `json:"category_color_hex"`
}

func (q *Queries) ListNotesByUser(ctx context.Context, arg ListNotesByUserParams) ([]ListNotesByUserRow, error) {
	rows, err := q.db.Query(ctx, listNotesByUser,
		arg.UserID,
		arg.ArchivedMode,
		arg.CategoryFilter,
		arg.PinnedFilter,
		arg.SearchQuery,
		arg.Limit,
		arg.Offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ListNotesByUserRow{}
	for rows.Next() {
		var i ListNotesByUserRow
		if err := rows.Scan(
			&i.ID,
			&i.UserID,
			&i.CategoryID,
			&i.Title,
			&i.ContentBlocks,
			&i.IsPinned,
			&i.ArchivedAt,
			&i.CreatedAt,
			&i.UpdatedAt,
			&i.DeletedAt,
			&i.CategoryName,
			&i.CategoryColorHex,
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

const softDeleteNote = `-- name: SoftDeleteNote :execrows
UPDATE personal_notes
SET deleted_at = NOW(),
    updated_at = NOW()
WHERE id = $1
  AND user_id = $2
  AND deleted_at IS NULL
`

type SoftDeleteNoteParams struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
}

func (q *Queries) SoftDeleteNote(ctx context.Context, arg SoftDeleteNoteParams) (int64, error) {
	result, err := q.db.Exec(ctx, softDeleteNote, arg.ID, arg.UserID)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected(), nil
}

const updateNote = `-- name: UpdateNote :one
UPDATE personal_notes
SET category_id = $3,
    title = $4,
    content_blocks = $5,
    is_pinned = $6,
    updated_at = NOW()
WHERE id = $1
  AND user_id = $2
  AND deleted_at IS NULL
RETURNING id, user_id, category_id, title, content_blocks, is_pinned, archived_at, created_at, updated_at, deleted_at
`

type UpdateNoteParams struct {
	ID            uuid.UUID     `json:"id"`
	UserID        uuid.UUID     `json:"user_id"`
	CategoryID    uuid.NullUUID `json:"category_id"`
	Title         string        `json:"title"`
	ContentBlocks []byte        `json:"content_blocks"`
	IsPinned      bool          `json:"is_pinned"`
}

func (q *Queries) UpdateNote(ctx context.Context, arg UpdateNoteParams) (PersonalNote, error) {
	row := q.db.QueryRow(ctx, updateNote,
		arg.ID,
		arg.UserID,
		arg.CategoryID,
		arg.Title,
		arg.ContentBlocks,
		arg.IsPinned,
	)
	var i PersonalNote
	err := row.Scan(
		&i.ID,
		&i.UserID,
		&i.CategoryID,
		&i.Title,
		&i.ContentBlocks,
		&i.IsPinned,
		&i.ArchivedAt,
		&i.CreatedAt,
		&i.UpdatedAt,
		&i.DeletedAt,
	)
	return i, err
}

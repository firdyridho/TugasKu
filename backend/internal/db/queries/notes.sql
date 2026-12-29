-- ============================================================================
-- SPRINT 8: MY GROWTH - PERSONAL NOTES (JSONB BLOCKS)
-- ============================================================================

-- name: CountNotesByUser :one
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
  );

-- name: ListNotesByUser :many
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
LIMIT $6 OFFSET $7;

-- name: GetNoteByID :one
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
LIMIT 1;

-- name: CreateNote :one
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
RETURNING id, user_id, category_id, title, content_blocks, is_pinned, archived_at, created_at, updated_at, deleted_at;

-- name: UpdateNote :one
UPDATE personal_notes
SET category_id = $3,
    title = $4,
    content_blocks = $5,
    is_pinned = $6,
    updated_at = NOW()
WHERE id = $1
  AND user_id = $2
  AND deleted_at IS NULL
RETURNING id, user_id, category_id, title, content_blocks, is_pinned, archived_at, created_at, updated_at, deleted_at;

-- name: ArchiveNote :one
UPDATE personal_notes
SET archived_at = CASE WHEN $3::BOOLEAN THEN COALESCE(archived_at, NOW()) ELSE NULL END,
    updated_at = NOW()
WHERE id = $1
  AND user_id = $2
  AND deleted_at IS NULL
RETURNING id, user_id, category_id, title, content_blocks, is_pinned, archived_at, created_at, updated_at, deleted_at;

-- name: SoftDeleteNote :execrows
UPDATE personal_notes
SET deleted_at = NOW(),
    updated_at = NOW()
WHERE id = $1
  AND user_id = $2
  AND deleted_at IS NULL;

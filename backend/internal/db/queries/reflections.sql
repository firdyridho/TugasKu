-- ============================================================================
-- SPRINT 7: MY GROWTH - REFLECTION TEMPLATES & ENTRIES
-- ============================================================================

-- name: ListReflectionTemplatesByUser :many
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
ORDER BY is_system DESC, created_at ASC;

-- name: GetReflectionTemplateByID :one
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
LIMIT 1;

-- name: CreateReflectionTemplate :one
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
RETURNING id, user_id, title, slug, description, prompts, is_system, archived_at, created_at, updated_at, deleted_at;

-- name: UpdateReflectionTemplate :one
UPDATE reflection_templates
SET title = $3,
    description = $4,
    prompts = $5,
    updated_at = NOW()
WHERE id = $1
  AND user_id = $2
  AND is_system = FALSE
  AND deleted_at IS NULL
RETURNING id, user_id, title, slug, description, prompts, is_system, archived_at, created_at, updated_at, deleted_at;

-- name: ArchiveReflectionTemplate :one
UPDATE reflection_templates
SET archived_at = CASE WHEN $3::BOOLEAN THEN COALESCE(archived_at, NOW()) ELSE NULL END,
    updated_at = NOW()
WHERE id = $1
  AND user_id = $2
  AND is_system = FALSE
  AND deleted_at IS NULL
RETURNING id, user_id, title, slug, description, prompts, is_system, archived_at, created_at, updated_at, deleted_at;

-- name: SoftDeleteReflectionTemplate :execrows
UPDATE reflection_templates
SET deleted_at = NOW(),
    updated_at = NOW()
WHERE id = $1
  AND user_id = $2
  AND is_system = FALSE
  AND deleted_at IS NULL;

-- name: CountReflectionEntriesByUser :one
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
  );

-- name: ListReflectionEntriesByUser :many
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
LIMIT $8 OFFSET $9;

-- name: GetReflectionEntryByID :one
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
LIMIT 1;

-- name: CreateReflectionEntry :one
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
RETURNING id, user_id, template_id, title, entry_date, period_type, responses, is_draft, archived_at, created_at, updated_at, deleted_at;

-- name: UpdateReflectionEntry :one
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
RETURNING id, user_id, template_id, title, entry_date, period_type, responses, is_draft, archived_at, created_at, updated_at, deleted_at;

-- name: ArchiveReflectionEntry :one
UPDATE reflection_entries
SET archived_at = CASE WHEN $3::BOOLEAN THEN COALESCE(archived_at, NOW()) ELSE NULL END,
    updated_at = NOW()
WHERE id = $1
  AND user_id = $2
  AND deleted_at IS NULL
RETURNING id, user_id, template_id, title, entry_date, period_type, responses, is_draft, archived_at, created_at, updated_at, deleted_at;

-- name: SoftDeleteReflectionEntry :execrows
UPDATE reflection_entries
SET deleted_at = NOW(),
    updated_at = NOW()
WHERE id = $1
  AND user_id = $2
  AND deleted_at IS NULL;

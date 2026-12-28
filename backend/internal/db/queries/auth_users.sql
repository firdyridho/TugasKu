-- name: CreateUser :one
INSERT INTO users (
    id,
    full_name,
    email,
    password_hash,
    student_id,
    major,
    cohort_year
) VALUES (
    $1, $2, $3, $4, $5, $6, $7
)
RETURNING id, full_name, email, password_hash, student_id, major, cohort_year, created_at, updated_at, deleted_at;

-- name: GetUserByEmail :one
SELECT id, full_name, email, password_hash, student_id, major, cohort_year, created_at, updated_at, deleted_at
FROM users
WHERE email = $1 AND deleted_at IS NULL
LIMIT 1;

-- name: GetUserByID :one
SELECT id, full_name, email, password_hash, student_id, major, cohort_year, created_at, updated_at, deleted_at
FROM users
WHERE id = $1 AND deleted_at IS NULL
LIMIT 1;

-- name: UpdateUserProfile :one
UPDATE users
SET full_name = $2,
    student_id = $3,
    major = $4,
    cohort_year = $5,
    updated_at = NOW()
WHERE id = $1 AND deleted_at IS NULL
RETURNING id, full_name, email, password_hash, student_id, major, cohort_year, created_at, updated_at, deleted_at;

-- name: UpdateUserPassword :exec
UPDATE users
SET password_hash = $2,
    updated_at = NOW()
WHERE id = $1 AND deleted_at IS NULL;

-- name: CreateUserPreferences :one
INSERT INTO user_preferences (
    user_id,
    timezone,
    theme,
    week_start,
    show_academic_space,
    show_org_space
) VALUES (
    $1, $2, $3, $4, $5, $6
)
RETURNING user_id, timezone, theme, week_start, show_academic_space, show_org_space, updated_at;

-- name: GetUserPreferences :one
SELECT user_id, timezone, theme, week_start, show_academic_space, show_org_space, updated_at
FROM user_preferences
WHERE user_id = $1
LIMIT 1;

-- name: UpdateUserPreferences :one
UPDATE user_preferences
SET timezone = $2,
    theme = $3,
    week_start = $4,
    show_academic_space = $5,
    show_org_space = $6,
    updated_at = NOW()
WHERE user_id = $1
RETURNING user_id, timezone, theme, week_start, show_academic_space, show_org_space, updated_at;

-- name: CreateUserSession :one
INSERT INTO user_sessions (
    id,
    user_id,
    token_hash,
    is_remember_me,
    expires_at
) VALUES (
    $1, $2, $3, $4, $5
)
RETURNING id, user_id, token_hash, is_remember_me, expires_at, created_at;

-- name: GetActiveSessionByTokenHash :one
SELECT s.id, s.user_id, s.token_hash, s.is_remember_me, s.expires_at, s.created_at
FROM user_sessions s
JOIN users u ON u.id = s.user_id
WHERE s.token_hash = $1
  AND s.expires_at > NOW()
  AND u.deleted_at IS NULL
LIMIT 1;

-- name: DeleteSessionByTokenHash :exec
DELETE FROM user_sessions
WHERE token_hash = $1 AND user_id = $2;

-- name: DeleteExpiredSessionsByUser :exec
DELETE FROM user_sessions
WHERE user_id = $1 AND expires_at <= NOW();

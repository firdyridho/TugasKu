package sqlc

import (
	"context"
	"time"

	"github.com/google/uuid"
)

const createUser = `-- name: CreateUser :one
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
RETURNING id, full_name, email, password_hash, student_id, major, cohort_year, created_at, updated_at, deleted_at
`

type CreateUserParams struct {
	ID           uuid.UUID `json:"id"`
	FullName     string    `json:"full_name"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"password_hash"`
	StudentID    *string   `json:"student_id"`
	Major        *string   `json:"major"`
	CohortYear   *int16    `json:"cohort_year"`
}

func (q *Queries) CreateUser(ctx context.Context, arg CreateUserParams) (User, error) {
	row := q.db.QueryRow(ctx, createUser,
		arg.ID,
		arg.FullName,
		arg.Email,
		arg.PasswordHash,
		arg.StudentID,
		arg.Major,
		arg.CohortYear,
	)
	var i User
	err := row.Scan(
		&i.ID,
		&i.FullName,
		&i.Email,
		&i.PasswordHash,
		&i.StudentID,
		&i.Major,
		&i.CohortYear,
		&i.CreatedAt,
		&i.UpdatedAt,
		&i.DeletedAt,
	)
	return i, err
}

const createUserPreferences = `-- name: CreateUserPreferences :one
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
RETURNING user_id, timezone, theme, week_start, show_academic_space, show_org_space, updated_at
`

type CreateUserPreferencesParams struct {
	UserID            uuid.UUID `json:"user_id"`
	Timezone          string    `json:"timezone"`
	Theme             string    `json:"theme"`
	WeekStart         string    `json:"week_start"`
	ShowAcademicSpace bool      `json:"show_academic_space"`
	ShowOrgSpace      bool      `json:"show_org_space"`
}

func (q *Queries) CreateUserPreferences(ctx context.Context, arg CreateUserPreferencesParams) (UserPreference, error) {
	row := q.db.QueryRow(ctx, createUserPreferences,
		arg.UserID,
		arg.Timezone,
		arg.Theme,
		arg.WeekStart,
		arg.ShowAcademicSpace,
		arg.ShowOrgSpace,
	)
	var i UserPreference
	err := row.Scan(
		&i.UserID,
		&i.Timezone,
		&i.Theme,
		&i.WeekStart,
		&i.ShowAcademicSpace,
		&i.ShowOrgSpace,
		&i.UpdatedAt,
	)
	return i, err
}

const createUserSession = `-- name: CreateUserSession :one
INSERT INTO user_sessions (
    id,
    user_id,
    token_hash,
    is_remember_me,
    expires_at
) VALUES (
    $1, $2, $3, $4, $5
)
RETURNING id, user_id, token_hash, is_remember_me, expires_at, created_at
`

type CreateUserSessionParams struct {
	ID           uuid.UUID `json:"id"`
	UserID       uuid.UUID `json:"user_id"`
	TokenHash    string    `json:"token_hash"`
	IsRememberMe bool      `json:"is_remember_me"`
	ExpiresAt    time.Time `json:"expires_at"`
}

func (q *Queries) CreateUserSession(ctx context.Context, arg CreateUserSessionParams) (UserSession, error) {
	row := q.db.QueryRow(ctx, createUserSession,
		arg.ID,
		arg.UserID,
		arg.TokenHash,
		arg.IsRememberMe,
		arg.ExpiresAt,
	)
	var i UserSession
	err := row.Scan(
		&i.ID,
		&i.UserID,
		&i.TokenHash,
		&i.IsRememberMe,
		&i.ExpiresAt,
		&i.CreatedAt,
	)
	return i, err
}

const deleteExpiredSessionsByUser = `-- name: DeleteExpiredSessionsByUser :exec
DELETE FROM user_sessions
WHERE user_id = $1 AND expires_at <= NOW()
`

func (q *Queries) DeleteExpiredSessionsByUser(ctx context.Context, userID uuid.UUID) error {
	_, err := q.db.Exec(ctx, deleteExpiredSessionsByUser, userID)
	return err
}

const deleteSessionByTokenHash = `-- name: DeleteSessionByTokenHash :exec
DELETE FROM user_sessions
WHERE token_hash = $1 AND user_id = $2
`

type DeleteSessionByTokenHashParams struct {
	TokenHash string    `json:"token_hash"`
	UserID    uuid.UUID `json:"user_id"`
}

func (q *Queries) DeleteSessionByTokenHash(ctx context.Context, arg DeleteSessionByTokenHashParams) error {
	_, err := q.db.Exec(ctx, deleteSessionByTokenHash, arg.TokenHash, arg.UserID)
	return err
}

const getActiveSessionByTokenHash = `-- name: GetActiveSessionByTokenHash :one
SELECT s.id, s.user_id, s.token_hash, s.is_remember_me, s.expires_at, s.created_at
FROM user_sessions s
JOIN users u ON u.id = s.user_id
WHERE s.token_hash = $1
  AND s.expires_at > NOW()
  AND u.deleted_at IS NULL
LIMIT 1
`

func (q *Queries) GetActiveSessionByTokenHash(ctx context.Context, tokenHash string) (UserSession, error) {
	row := q.db.QueryRow(ctx, getActiveSessionByTokenHash, tokenHash)
	var i UserSession
	err := row.Scan(
		&i.ID,
		&i.UserID,
		&i.TokenHash,
		&i.IsRememberMe,
		&i.ExpiresAt,
		&i.CreatedAt,
	)
	return i, err
}

const getUserByEmail = `-- name: GetUserByEmail :one
SELECT id, full_name, email, password_hash, student_id, major, cohort_year, created_at, updated_at, deleted_at
FROM users
WHERE email = $1 AND deleted_at IS NULL
LIMIT 1
`

func (q *Queries) GetUserByEmail(ctx context.Context, email string) (User, error) {
	row := q.db.QueryRow(ctx, getUserByEmail, email)
	var i User
	err := row.Scan(
		&i.ID,
		&i.FullName,
		&i.Email,
		&i.PasswordHash,
		&i.StudentID,
		&i.Major,
		&i.CohortYear,
		&i.CreatedAt,
		&i.UpdatedAt,
		&i.DeletedAt,
	)
	return i, err
}

const getUserByID = `-- name: GetUserByID :one
SELECT id, full_name, email, password_hash, student_id, major, cohort_year, created_at, updated_at, deleted_at
FROM users
WHERE id = $1 AND deleted_at IS NULL
LIMIT 1
`

func (q *Queries) GetUserByID(ctx context.Context, id uuid.UUID) (User, error) {
	row := q.db.QueryRow(ctx, getUserByID, id)
	var i User
	err := row.Scan(
		&i.ID,
		&i.FullName,
		&i.Email,
		&i.PasswordHash,
		&i.StudentID,
		&i.Major,
		&i.CohortYear,
		&i.CreatedAt,
		&i.UpdatedAt,
		&i.DeletedAt,
	)
	return i, err
}

const getUserPreferences = `-- name: GetUserPreferences :one
SELECT user_id, timezone, theme, week_start, show_academic_space, show_org_space, updated_at
FROM user_preferences
WHERE user_id = $1
LIMIT 1
`

func (q *Queries) GetUserPreferences(ctx context.Context, userID uuid.UUID) (UserPreference, error) {
	row := q.db.QueryRow(ctx, getUserPreferences, userID)
	var i UserPreference
	err := row.Scan(
		&i.UserID,
		&i.Timezone,
		&i.Theme,
		&i.WeekStart,
		&i.ShowAcademicSpace,
		&i.ShowOrgSpace,
		&i.UpdatedAt,
	)
	return i, err
}

const updateUserPassword = `-- name: UpdateUserPassword :exec
UPDATE users
SET password_hash = $2,
    updated_at = NOW()
WHERE id = $1 AND deleted_at IS NULL
`

type UpdateUserPasswordParams struct {
	ID           uuid.UUID `json:"id"`
	PasswordHash string    `json:"password_hash"`
}

func (q *Queries) UpdateUserPassword(ctx context.Context, arg UpdateUserPasswordParams) error {
	_, err := q.db.Exec(ctx, updateUserPassword, arg.ID, arg.PasswordHash)
	return err
}

const updateUserPreferences = `-- name: UpdateUserPreferences :one
UPDATE user_preferences
SET timezone = $2,
    theme = $3,
    week_start = $4,
    show_academic_space = $5,
    show_org_space = $6,
    updated_at = NOW()
WHERE user_id = $1
RETURNING user_id, timezone, theme, week_start, show_academic_space, show_org_space, updated_at
`

type UpdateUserPreferencesParams struct {
	UserID            uuid.UUID `json:"user_id"`
	Timezone          string    `json:"timezone"`
	Theme             string    `json:"theme"`
	WeekStart         string    `json:"week_start"`
	ShowAcademicSpace bool      `json:"show_academic_space"`
	ShowOrgSpace      bool      `json:"show_org_space"`
}

func (q *Queries) UpdateUserPreferences(ctx context.Context, arg UpdateUserPreferencesParams) (UserPreference, error) {
	row := q.db.QueryRow(ctx, updateUserPreferences,
		arg.UserID,
		arg.Timezone,
		arg.Theme,
		arg.WeekStart,
		arg.ShowAcademicSpace,
		arg.ShowOrgSpace,
	)
	var i UserPreference
	err := row.Scan(
		&i.UserID,
		&i.Timezone,
		&i.Theme,
		&i.WeekStart,
		&i.ShowAcademicSpace,
		&i.ShowOrgSpace,
		&i.UpdatedAt,
	)
	return i, err
}

const updateUserProfile = `-- name: UpdateUserProfile :one
UPDATE users
SET full_name = $2,
    student_id = $3,
    major = $4,
    cohort_year = $5,
    updated_at = NOW()
WHERE id = $1 AND deleted_at IS NULL
RETURNING id, full_name, email, password_hash, student_id, major, cohort_year, created_at, updated_at, deleted_at
`

type UpdateUserProfileParams struct {
	ID         uuid.UUID `json:"id"`
	FullName   string    `json:"full_name"`
	StudentID  *string   `json:"student_id"`
	Major      *string   `json:"major"`
	CohortYear *int16    `json:"cohort_year"`
}

func (q *Queries) UpdateUserProfile(ctx context.Context, arg UpdateUserProfileParams) (User, error) {
	row := q.db.QueryRow(ctx, updateUserProfile,
		arg.ID,
		arg.FullName,
		arg.StudentID,
		arg.Major,
		arg.CohortYear,
	)
	var i User
	err := row.Scan(
		&i.ID,
		&i.FullName,
		&i.Email,
		&i.PasswordHash,
		&i.StudentID,
		&i.Major,
		&i.CohortYear,
		&i.CreatedAt,
		&i.UpdatedAt,
		&i.DeletedAt,
	)
	return i, err
}

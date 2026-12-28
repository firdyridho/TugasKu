package sqlc

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID           uuid.UUID  `json:"id"`
	FullName     string     `json:"full_name"`
	Email        string     `json:"email"`
	PasswordHash string     `json:"password_hash"`
	StudentID    *string    `json:"student_id"`
	Major        *string    `json:"major"`
	CohortYear   *int16     `json:"cohort_year"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	DeletedAt    *time.Time `json:"deleted_at"`
}

type UserPreference struct {
	UserID            uuid.UUID `json:"user_id"`
	Timezone          string    `json:"timezone"`
	Theme             string    `json:"theme"`
	WeekStart         string    `json:"week_start"`
	ShowAcademicSpace bool      `json:"show_academic_space"`
	ShowOrgSpace      bool      `json:"show_org_space"`
	UpdatedAt         time.Time `json:"updated_at"`
}

type UserSession struct {
	ID           uuid.UUID `json:"id"`
	UserID       uuid.UUID `json:"user_id"`
	TokenHash    string    `json:"token_hash"`
	IsRememberMe bool      `json:"is_remember_me"`
	ExpiresAt    time.Time `json:"expires_at"`
	CreatedAt    time.Time `json:"created_at"`
}

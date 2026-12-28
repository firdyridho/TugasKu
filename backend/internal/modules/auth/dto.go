package auth

import (
	"time"

	"github.com/firdyridho/pleriva/backend/internal/db/sqlc"
	"github.com/google/uuid"
)

type RegisterRequest struct {
	FullName   string  `json:"full_name"`
	Email      string  `json:"email"`
	Password   string  `json:"password"`
	StudentID  *string `json:"student_id"`
	Major      *string `json:"major"`
	CohortYear *int16  `json:"cohort_year"`
	RememberMe bool    `json:"remember_me"`
}

type LoginRequest struct {
	Email      string `json:"email"`
	Password   string `json:"password"`
	RememberMe bool   `json:"remember_me"`
}

type UserDTO struct {
	ID         uuid.UUID `json:"id"`
	FullName   string    `json:"full_name"`
	Email      string    `json:"email"`
	StudentID  *string   `json:"student_id"`
	Major      *string   `json:"major"`
	CohortYear *int16    `json:"cohort_year"`
	CreatedAt  time.Time `json:"created_at"`
}

type PreferencesDTO struct {
	Timezone          string    `json:"timezone"`
	Theme             string    `json:"theme"`
	WeekStart         string    `json:"week_start"`
	ShowAcademicSpace bool      `json:"show_academic_space"`
	ShowOrgSpace      bool      `json:"show_org_space"`
	UpdatedAt         time.Time `json:"updated_at"`
}

type AuthPayload struct {
	User        UserDTO        `json:"user"`
	Preferences PreferencesDTO `json:"preferences"`
}

func ToUserDTO(u sqlc.User) UserDTO {
	return UserDTO{
		ID:         u.ID,
		FullName:   u.FullName,
		Email:      u.Email,
		StudentID:  u.StudentID,
		Major:      u.Major,
		CohortYear: u.CohortYear,
		CreatedAt:  u.CreatedAt,
	}
}

func ToPreferencesDTO(p sqlc.UserPreference) PreferencesDTO {
	return PreferencesDTO{
		Timezone:          p.Timezone,
		Theme:             p.Theme,
		WeekStart:         p.WeekStart,
		ShowAcademicSpace: p.ShowAcademicSpace,
		ShowOrgSpace:      p.ShowOrgSpace,
		UpdatedAt:         p.UpdatedAt,
	}
}

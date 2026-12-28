package users

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/firdyridho/pleriva/backend/internal/db/sqlc"
	"github.com/firdyridho/pleriva/backend/internal/modules/auth"
	"github.com/firdyridho/pleriva/backend/internal/shared/response"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

var ErrOldPasswordMismatch = errors.New("old password mismatch")

type ValidationError struct {
	Fields []response.FieldError
}

func (v *ValidationError) Error() string {
	return "validation failed"
}

type Service struct {
	queries sqlc.Querier
}

func NewService(queries sqlc.Querier) *Service {
	return &Service{queries: queries}
}

func trimOptional(v *string) *string {
	if v == nil {
		return nil
	}
	t := strings.TrimSpace(*v)
	if t == "" {
		return nil
	}
	return &t
}

func (s *Service) UpdateProfile(ctx context.Context, userID uuid.UUID, req UpdateProfileRequest) (*auth.UserDTO, error) {
	fullName := strings.TrimSpace(req.FullName)
	var errs []response.FieldError
	if fullName == "" {
		errs = append(errs, response.FieldError{Field: "full_name", Message: "Nama lengkap wajib diisi."})
	}
	if req.CohortYear != nil && (*req.CohortYear < 1990 || *req.CohortYear > int16(time.Now().Year()+5)) {
		errs = append(errs, response.FieldError{Field: "cohort_year", Message: "Tahun angkatan tidak valid."})
	}
	if len(errs) > 0 {
		return nil, &ValidationError{Fields: errs}
	}

	u, err := s.queries.UpdateUserProfile(ctx, sqlc.UpdateUserProfileParams{
		ID:         userID,
		FullName:   fullName,
		StudentID:  trimOptional(req.StudentID),
		Major:      trimOptional(req.Major),
		CohortYear: req.CohortYear,
	})
	if err != nil {
		return nil, err
	}

	dto := auth.ToUserDTO(u)
	return &dto, nil
}

func (s *Service) ChangePassword(ctx context.Context, userID uuid.UUID, req ChangePasswordRequest) error {
	var errs []response.FieldError
	if req.OldPassword == "" {
		errs = append(errs, response.FieldError{Field: "old_password", Message: "Kata sandi lama wajib diisi."})
	}
	if len(req.NewPassword) < auth.MinPasswordLength {
		errs = append(errs, response.FieldError{Field: "new_password", Message: "Kata sandi baru minimal 8 karakter."})
	}
	if req.ConfirmPassword != "" && req.NewPassword != req.ConfirmPassword {
		errs = append(errs, response.FieldError{Field: "confirm_password", Message: "Konfirmasi kata sandi baru tidak cocok."})
	}
	if len(errs) > 0 {
		return &ValidationError{Fields: errs}
	}

	u, err := s.queries.GetUserByID(ctx, userID)
	if err != nil {
		return err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(req.OldPassword)); err != nil {
		return ErrOldPasswordMismatch
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	return s.queries.UpdateUserPassword(ctx, sqlc.UpdateUserPasswordParams{
		ID:           userID,
		PasswordHash: string(hash),
	})
}

func (s *Service) GetPreferences(ctx context.Context, userID uuid.UUID) (*auth.PreferencesDTO, error) {
	prefs, err := s.queries.GetUserPreferences(ctx, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			prefs, err = s.queries.CreateUserPreferences(ctx, sqlc.CreateUserPreferencesParams{
				UserID:            userID,
				Timezone:          "Asia/Jakarta",
				Theme:             "system",
				WeekStart:         "monday",
				ShowAcademicSpace: true,
				ShowOrgSpace:      true,
			})
		}
		if err != nil {
			return nil, err
		}
	}
	dto := auth.ToPreferencesDTO(prefs)
	return &dto, nil
}

func (s *Service) UpdatePreferences(ctx context.Context, userID uuid.UUID, req UpdatePreferencesRequest) (*auth.PreferencesDTO, error) {
	var errs []response.FieldError

	tz := strings.TrimSpace(req.Timezone)
	if tz == "" {
		tz = "Asia/Jakarta"
	} else if _, err := time.LoadLocation(tz); err != nil {
		errs = append(errs, response.FieldError{Field: "timezone", Message: "Zona waktu IANA tidak valid."})
	}

	if req.Theme != "light" && req.Theme != "dark" && req.Theme != "system" {
		errs = append(errs, response.FieldError{Field: "theme", Message: "Tema harus light, dark, atau system."})
	}
	if req.WeekStart != "monday" && req.WeekStart != "sunday" {
		errs = append(errs, response.FieldError{Field: "week_start", Message: "Awal minggu harus monday atau sunday."})
	}

	if len(errs) > 0 {
		return nil, &ValidationError{Fields: errs}
	}

	// Ensure preference row exists first
	_, err := s.GetPreferences(ctx, userID)
	if err != nil {
		return nil, err
	}

	prefs, err := s.queries.UpdateUserPreferences(ctx, sqlc.UpdateUserPreferencesParams{
		UserID:            userID,
		Timezone:          tz,
		Theme:             req.Theme,
		WeekStart:         req.WeekStart,
		ShowAcademicSpace: req.ShowAcademicSpace,
		ShowOrgSpace:      req.ShowOrgSpace,
	})
	if err != nil {
		return nil, err
	}
	dto := auth.ToPreferencesDTO(prefs)
	return &dto, nil
}

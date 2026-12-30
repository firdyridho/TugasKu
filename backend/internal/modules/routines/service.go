package routines

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/firdyridho/pleriva/backend/internal/db/sqlc"
	"github.com/firdyridho/pleriva/backend/internal/shared/response"
	uuidutil "github.com/firdyridho/pleriva/backend/internal/shared/uuid"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

var (
	ErrRoutineNotFound = errors.New("weekly routine not found")
	hexPattern         = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)
)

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

func sanitizeOptText(v *string) *string {
	if v == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*v)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func isValidWeekday(d string) bool {
	switch d {
	case "monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday":
		return true
	default:
		return false
	}
}

func isValidRoutineType(t string) bool {
	return t == "personal" || t == "activity" || t == "other"
}

func ParsePGTime(raw string) (pgtype.Time, error) {
	trimmed := strings.TrimSpace(raw)
	for _, layout := range []string{"15:04", "15:04:05"} {
		if parsed, err := time.Parse(layout, trimmed); err == nil {
			micro := int64(parsed.Hour())*3600_000_000 + int64(parsed.Minute())*60_000_000 + int64(parsed.Second())*1_000_000
			return pgtype.Time{Microseconds: micro, Valid: true}, nil
		}
	}
	return pgtype.Time{}, errors.New("invalid time")
}

func ValidateRoutineFields(title, dayOfWeek, startStr, endStr, routineType, colorHex string) (day string, start, end pgtype.Time, rType, hex string, errs []response.FieldError) {
	trimmedTitle := strings.TrimSpace(title)
	if trimmedTitle == "" {
		errs = append(errs, response.FieldError{Field: "title", Message: "Nama rutinitas wajib diisi."})
	} else if len([]rune(trimmedTitle)) > 200 {
		errs = append(errs, response.FieldError{Field: "title", Message: "Nama rutinitas maksimal 200 karakter."})
	}

	day = strings.ToLower(strings.TrimSpace(dayOfWeek))
	if !isValidWeekday(day) {
		errs = append(errs, response.FieldError{Field: "day_of_week", Message: "Hari harus monday sampai sunday."})
	}

	var errS, errE error
	start, errS = ParsePGTime(startStr)
	if errS != nil {
		errs = append(errs, response.FieldError{Field: "start_time", Message: "Jam mulai harus berformat JJ:MM."})
	}
	end, errE = ParsePGTime(endStr)
	if errE != nil {
		errs = append(errs, response.FieldError{Field: "end_time", Message: "Jam selesai harus berformat JJ:MM."})
	}
	if errS == nil && errE == nil && end.Microseconds <= start.Microseconds {
		errs = append(errs, response.FieldError{Field: "end_time", Message: "Jam selesai harus lebih akhir daripada jam mulai."})
	}

	rType = strings.ToLower(strings.TrimSpace(routineType))
	if rType == "" {
		rType = "personal"
	} else if !isValidRoutineType(rType) {
		errs = append(errs, response.FieldError{Field: "routine_type", Message: "Jenis rutinitas harus personal, activity, atau other."})
	}

	hex = strings.TrimSpace(colorHex)
	if hex == "" {
		hex = "#5B2633"
	} else if !hexPattern.MatchString(hex) {
		errs = append(errs, response.FieldError{Field: "color_hex", Message: "Warna harus berformat hex #RRGGBB."})
	}
	return
}

func (s *Service) verifyCategoryOwnership(ctx context.Context, userID uuid.UUID, catID *uuid.UUID) (uuid.NullUUID, *response.FieldError, error) {
	if catID == nil {
		return uuid.NullUUID{Valid: false}, nil, nil
	}
	if _, err := s.queries.GetCategoryByID(ctx, sqlc.GetCategoryByIDParams{ID: *catID, UserID: userID}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return uuid.NullUUID{}, &response.FieldError{Field: "category_id", Message: "Kategori tidak ditemukan."}, nil
		}
		return uuid.NullUUID{}, nil, err
	}
	return uuid.NullUUID{UUID: *catID, Valid: true}, nil, nil
}

func (s *Service) List(ctx context.Context, userID uuid.UUID, dayOfWeek, routineType string) ([]WeeklyRoutineDTO, error) {
	var dayPtr, typePtr *string
	if v := strings.ToLower(strings.TrimSpace(dayOfWeek)); v != "" && v != "all" {
		dayPtr = &v
	}
	if v := strings.ToLower(strings.TrimSpace(routineType)); v != "" && v != "all" {
		typePtr = &v
	}

	rows, err := s.queries.ListWeeklyRoutinesByUser(ctx, sqlc.ListWeeklyRoutinesByUserParams{
		UserID:      userID,
		DayOfWeek:   dayPtr,
		RoutineType: typePtr,
	})
	if err != nil {
		return nil, err
	}
	out := make([]WeeklyRoutineDTO, 0, len(rows))
	for _, r := range rows {
		out = append(out, RoutineFromRow(r))
	}
	return out, nil
}

func (s *Service) Create(ctx context.Context, userID uuid.UUID, req CreateRoutineRequest) (*WeeklyRoutineDTO, error) {
	day, start, end, rType, hex, errs := ValidateRoutineFields(
		req.Title, req.DayOfWeek, req.StartTime, req.EndTime, req.RoutineType, req.ColorHex,
	)
	catNull, catErr, err := s.verifyCategoryOwnership(ctx, userID, req.CategoryID)
	if err != nil {
		return nil, err
	}
	if catErr != nil {
		errs = append(errs, *catErr)
	}
	if len(errs) > 0 {
		return nil, &ValidationError{Fields: errs}
	}

	id, err := uuidutil.NewV7()
	if err != nil {
		return nil, err
	}
	created, err := s.queries.CreateWeeklyRoutine(ctx, sqlc.CreateWeeklyRoutineParams{
		ID:          id,
		UserID:      userID,
		CategoryID:  catNull,
		Title:       strings.TrimSpace(req.Title),
		Description: sanitizeOptText(req.Description),
		DayOfWeek:   day,
		StartTime:   start,
		EndTime:     end,
		Location:    sanitizeOptText(req.Location),
		RoutineType: rType,
		ColorHex:    hex,
	})
	if err != nil {
		return nil, err
	}

	row, err := s.queries.GetWeeklyRoutineByID(ctx, sqlc.GetWeeklyRoutineByIDParams{ID: created.ID, UserID: userID})
	if err != nil {
		return nil, err
	}
	dto := RoutineFromRow(row)
	return &dto, nil
}

func (s *Service) Update(ctx context.Context, userID, routineID uuid.UUID, req UpdateRoutineRequest) (*WeeklyRoutineDTO, error) {
	existing, err := s.queries.GetWeeklyRoutineByID(ctx, sqlc.GetWeeklyRoutineByIDParams{ID: routineID, UserID: userID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRoutineNotFound
		}
		return nil, err
	}

	title := existing.Title
	if req.Title.Set {
		if req.Title.Value == nil {
			title = ""
		} else {
			title = *req.Title.Value
		}
	}
	dayStr := existing.DayOfWeek
	if req.DayOfWeek.Set && req.DayOfWeek.Value != nil {
		dayStr = *req.DayOfWeek.Value
	}
	startStr := FormatPGTime(existing.StartTime)
	if req.StartTime.Set && req.StartTime.Value != nil {
		startStr = *req.StartTime.Value
	}
	endStr := FormatPGTime(existing.EndTime)
	if req.EndTime.Set && req.EndTime.Value != nil {
		endStr = *req.EndTime.Value
	}
	rTypeStr := existing.RoutineType
	if req.RoutineType.Set && req.RoutineType.Value != nil {
		rTypeStr = *req.RoutineType.Value
	}
	colorStr := existing.ColorHex
	if req.ColorHex.Set && req.ColorHex.Value != nil {
		colorStr = *req.ColorHex.Value
	}
	desc := existing.Description
	if req.Description.Set {
		desc = sanitizeOptText(req.Description.Value)
	}
	loc := existing.Location
	if req.Location.Set {
		loc = sanitizeOptText(req.Location.Value)
	}

	catNull := existing.CategoryID
	var errs []response.FieldError
	if req.CategoryID.Set {
		var catErr *response.FieldError
		catNull, catErr, err = s.verifyCategoryOwnership(ctx, userID, req.CategoryID.Value)
		if err != nil {
			return nil, err
		}
		if catErr != nil {
			errs = append(errs, *catErr)
		}
	}

	day, start, end, rType, hex, valErrs := ValidateRoutineFields(title, dayStr, startStr, endStr, rTypeStr, colorStr)
	errs = append(errs, valErrs...)
	if len(errs) > 0 {
		return nil, &ValidationError{Fields: errs}
	}

	if _, err := s.queries.UpdateWeeklyRoutine(ctx, sqlc.UpdateWeeklyRoutineParams{
		ID:          routineID,
		UserID:      userID,
		CategoryID:  catNull,
		Title:       strings.TrimSpace(title),
		Description: desc,
		DayOfWeek:   day,
		StartTime:   start,
		EndTime:     end,
		Location:    loc,
		RoutineType: rType,
		ColorHex:    hex,
	}); err != nil {
		return nil, err
	}

	row, err := s.queries.GetWeeklyRoutineByID(ctx, sqlc.GetWeeklyRoutineByIDParams{ID: routineID, UserID: userID})
	if err != nil {
		return nil, err
	}
	dto := RoutineFromRow(row)
	return &dto, nil
}

func (s *Service) Delete(ctx context.Context, userID, routineID uuid.UUID) error {
	rows, err := s.queries.SoftDeleteWeeklyRoutine(ctx, sqlc.SoftDeleteWeeklyRoutineParams{ID: routineID, UserID: userID})
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrRoutineNotFound
	}
	return nil
}

func (s *Service) CopyToTask(ctx context.Context, userID, routineID uuid.UUID, req CopyToTaskRequest) (*CopiedTaskSummaryDTO, error) {
	r, err := s.queries.GetWeeklyRoutineByID(ctx, sqlc.GetWeeklyRoutineByIDParams{ID: routineID, UserID: userID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRoutineNotFound
		}
		return nil, err
	}

	var dueDate pgtype.Date
	if req.DueDate != nil && strings.TrimSpace(*req.DueDate) != "" {
		parsed, errParse := time.Parse("2006-01-02", strings.TrimSpace(*req.DueDate))
		if errParse != nil {
			return nil, &ValidationError{
				Fields: []response.FieldError{{Field: "due_date", Message: "Format tanggal harus YYYY-MM-DD."}},
			}
		}
		dueDate = pgtype.Date{Time: parsed, Valid: true}
	} else {
		tzName := "Asia/Jakarta"
		if prefs, errP := s.queries.GetUserPreferences(ctx, userID); errP == nil && strings.TrimSpace(prefs.Timezone) != "" {
			tzName = prefs.Timezone
		}
		loc, errLoc := time.LoadLocation(tzName)
		if errLoc != nil {
			loc = time.FixedZone("WIB", 7*3600)
		}
		now := time.Now().In(loc)
		dueDate = pgtype.Date{
			Time:  time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC),
			Valid: true,
		}
	}

	// Inherit Personal category when routine has none
	catID := r.CategoryID
	if !catID.Valid {
		if cat, errC := s.queries.GetCategoryBySlugOrNameForUser(ctx, sqlc.GetCategoryBySlugOrNameForUserParams{
			UserID: userID,
			Slug:   "personal",
		}); errC == nil {
			catID = uuid.NullUUID{UUID: cat.ID, Valid: true}
		}
	}

	descParts := []string{fmt.Sprintf("Dari rutinitas mingguan (%s–%s)", FormatPGTime(r.StartTime), FormatPGTime(r.EndTime))}
	if r.Location != nil && *r.Location != "" {
		descParts = append(descParts, "Lokasi: "+*r.Location)
	}
	if r.Description != nil && *r.Description != "" {
		descParts = append(descParts, *r.Description)
	}
	desc := strings.Join(descParts, "\n")

	taskID, err := uuidutil.NewV7()
	if err != nil {
		return nil, err
	}

	created, err := s.queries.CreateTask(ctx, sqlc.CreateTaskParams{
		ID:          taskID,
		UserID:      userID,
		CategoryID:  catID,
		Title:       r.Title,
		Description: &desc,
		Priority:    "medium",
		Status:      "todo",
		DueDate:     dueDate,
		StartTime:   r.StartTime,
		EndTime:     r.EndTime,
	})
	if err != nil {
		return nil, err
	}

	dueStr := created.DueDate.Time.Format("2006-01-02")
	return &CopiedTaskSummaryDTO{
		ID:         created.ID,
		Title:      created.Title,
		Status:     created.Status,
		DueDate:    &dueStr,
		CategoryID: nullUUIDPtr(created.CategoryID),
	}, nil
}

package courses

import (
	"context"
	"errors"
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
	ErrCourseNotFound = errors.New("course not found")
	ErrExamNotFound   = errors.New("exam not found")
	hexColorPattern   = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)
)

type ValidationError struct {
	Fields []response.FieldError
}

func (v *ValidationError) Error() string {
	return "validation failed"
}

type ReminderCanceller interface {
	CancelForCourse(ctx context.Context, userID, courseID uuid.UUID)
}

type Service struct {
	queries           sqlc.Querier
	reminderCanceller ReminderCanceller
}

func NewService(queries sqlc.Querier) *Service {
	return &Service{queries: queries}
}

func (s *Service) SetReminderCanceller(rc ReminderCanceller) {
	s.reminderCanceller = rc
}

func isValidDayOfWeek(d string) bool {
	switch d {
	case "monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday":
		return true
	default:
		return false
	}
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

func ParsePGTime(raw string) (pgtype.Time, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return pgtype.Time{}, errors.New("empty time")
	}
	for _, layout := range []string{"15:04", "15:04:05"} {
		if parsed, err := time.Parse(layout, trimmed); err == nil {
			micro := int64(parsed.Hour())*3600_000_000 + int64(parsed.Minute())*60_000_000 + int64(parsed.Second())*1_000_000
			return pgtype.Time{Microseconds: micro, Valid: true}, nil
		}
	}
	return pgtype.Time{}, errors.New("invalid time format")
}

// ValidateCreateCourse enforces Hard Required course fields (PRD §3.4 & §7.6).
func ValidateCreateCourse(req CreateCourseRequest) (startTime, endTime pgtype.Time, colorHex *string, errs []response.FieldError) {
	title := strings.TrimSpace(req.Title)
	if title == "" {
		errs = append(errs, response.FieldError{Field: "title", Message: "Nama mata kuliah wajib diisi."})
	} else if len([]rune(title)) > 160 {
		errs = append(errs, response.FieldError{Field: "title", Message: "Nama mata kuliah maksimal 160 karakter."})
	}

	day := strings.ToLower(strings.TrimSpace(req.DayOfWeek))
	if !isValidDayOfWeek(day) {
		errs = append(errs, response.FieldError{Field: "day_of_week", Message: "Hari kuliah harus monday sampai sunday."})
	}

	var errStart, errEnd error
	startTime, errStart = ParsePGTime(req.StartTime)
	if errStart != nil {
		errs = append(errs, response.FieldError{Field: "start_time", Message: "Jam mulai harus berformat JJ:MM (contoh 08:00)."})
	}
	endTime, errEnd = ParsePGTime(req.EndTime)
	if errEnd != nil {
		errs = append(errs, response.FieldError{Field: "end_time", Message: "Jam selesai harus berformat JJ:MM (contoh 10:30)."})
	}
	if errStart == nil && errEnd == nil && endTime.Microseconds <= startTime.Microseconds {
		errs = append(errs, response.FieldError{Field: "end_time", Message: "Jam selesai harus lebih akhir daripada jam mulai."})
	}

	colorHex = sanitizeOptText(req.ColorHex)
	if colorHex != nil && !hexColorPattern.MatchString(*colorHex) {
		errs = append(errs, response.FieldError{Field: "color_hex", Message: "Warna mata kuliah harus format hex #RRGGBB."})
	}

	return startTime, endTime, colorHex, errs
}

func (s *Service) List(ctx context.Context, userID uuid.UUID, includeArchived bool, search string) ([]CourseDTO, error) {
	var searchPtr *string
	if trimmed := strings.TrimSpace(search); trimmed != "" {
		searchPtr = &trimmed
	}
	rows, err := s.queries.ListCoursesByUser(ctx, sqlc.ListCoursesByUserParams{
		UserID:          userID,
		IncludeArchived: &includeArchived,
		SearchQuery:     searchPtr,
	})
	if err != nil {
		return nil, err
	}
	out := make([]CourseDTO, 0, len(rows))
	for _, r := range rows {
		out = append(out, CourseFromListRow(r))
	}
	return out, nil
}

func (s *Service) Create(ctx context.Context, userID uuid.UUID, req CreateCourseRequest) (*CourseDTO, error) {
	startTime, endTime, colorHex, errs := ValidateCreateCourse(req)
	if len(errs) > 0 {
		return nil, &ValidationError{Fields: errs}
	}

	id, err := uuidutil.NewV7()
	if err != nil {
		return nil, err
	}

	created, err := s.queries.CreateCourse(ctx, sqlc.CreateCourseParams{
		ID:        id,
		UserID:    userID,
		Title:     strings.TrimSpace(req.Title),
		Lecturer:  sanitizeOptText(req.Lecturer),
		DayOfWeek: strings.ToLower(strings.TrimSpace(req.DayOfWeek)),
		StartTime: startTime,
		EndTime:   endTime,
		Room:      sanitizeOptText(req.Room),
		ClassCode: sanitizeOptText(req.ClassCode),
		Notes:     sanitizeOptText(req.Notes),
		ColorHex:  colorHex,
	})
	if err != nil {
		return nil, err
	}
	dto := CourseFromModel(created)
	return &dto, nil
}

func (s *Service) GetDetail(ctx context.Context, userID, courseID uuid.UUID) (*CourseDetailDTO, error) {
	row, err := s.queries.GetCourseByID(ctx, sqlc.GetCourseByIDParams{
		ID:     courseID,
		UserID: userID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrCourseNotFound
		}
		return nil, err
	}

	examsRows, err := s.queries.ListExamsByCourse(ctx, sqlc.ListExamsByCourseParams{
		CourseID: courseID,
		UserID:   userID,
	})
	if err != nil {
		return nil, err
	}

	exams := make([]CourseExamDTO, 0, len(examsRows))
	var utsExamAt, uasExamAt *time.Time
	for _, e := range examsRows {
		exams = append(exams, ExamFromModel(e))
		if e.ExamType == "uts" {
			utsExamAt = e.ExamAt
		} else if e.ExamType == "uas" {
			uasExamAt = e.ExamAt
		}
	}

	base := CourseFromGetRow(row)
	base.UtsExamAt = utsExamAt
	base.UasExamAt = uasExamAt

	return &CourseDetailDTO{
		CourseDTO: base,
		Exams:     exams,
	}, nil
}

func (s *Service) Update(ctx context.Context, userID, courseID uuid.UUID, req UpdateCourseRequest) (*CourseDTO, error) {
	existing, err := s.queries.GetCourseByID(ctx, sqlc.GetCourseByIDParams{
		ID:     courseID,
		UserID: userID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrCourseNotFound
		}
		return nil, err
	}

	var errs []response.FieldError

	title := existing.Title
	if req.Title.Set {
		if req.Title.Value == nil || strings.TrimSpace(*req.Title.Value) == "" {
			errs = append(errs, response.FieldError{Field: "title", Message: "Nama mata kuliah wajib diisi."})
		} else if len([]rune(strings.TrimSpace(*req.Title.Value))) > 160 {
			errs = append(errs, response.FieldError{Field: "title", Message: "Nama mata kuliah maksimal 160 karakter."})
		} else {
			title = strings.TrimSpace(*req.Title.Value)
		}
	}

	lecturer := existing.Lecturer
	if req.Lecturer.Set {
		lecturer = sanitizeOptText(req.Lecturer.Value)
	}

	day := existing.DayOfWeek
	if req.DayOfWeek.Set {
		if req.DayOfWeek.Value == nil || !isValidDayOfWeek(strings.ToLower(strings.TrimSpace(*req.DayOfWeek.Value))) {
			errs = append(errs, response.FieldError{Field: "day_of_week", Message: "Hari kuliah harus monday sampai sunday."})
		} else {
			day = strings.ToLower(strings.TrimSpace(*req.DayOfWeek.Value))
		}
	}

	startTime := existing.StartTime
	if req.StartTime.Set {
		if req.StartTime.Value == nil {
			errs = append(errs, response.FieldError{Field: "start_time", Message: "Jam mulai wajib diisi."})
		} else {
			parsed, errParse := ParsePGTime(*req.StartTime.Value)
			if errParse != nil {
				errs = append(errs, response.FieldError{Field: "start_time", Message: "Jam mulai harus berformat JJ:MM."})
			} else {
				startTime = parsed
			}
		}
	}

	endTime := existing.EndTime
	if req.EndTime.Set {
		if req.EndTime.Value == nil {
			errs = append(errs, response.FieldError{Field: "end_time", Message: "Jam selesai wajib diisi."})
		} else {
			parsed, errParse := ParsePGTime(*req.EndTime.Value)
			if errParse != nil {
				errs = append(errs, response.FieldError{Field: "end_time", Message: "Jam selesai harus berformat JJ:MM."})
			} else {
				endTime = parsed
			}
		}
	}

	if endTime.Valid && startTime.Valid && endTime.Microseconds <= startTime.Microseconds {
		errs = append(errs, response.FieldError{Field: "end_time", Message: "Jam selesai harus lebih akhir daripada jam mulai."})
	}

	room := existing.Room
	if req.Room.Set {
		room = sanitizeOptText(req.Room.Value)
	}

	classCode := existing.ClassCode
	if req.ClassCode.Set {
		classCode = sanitizeOptText(req.ClassCode.Value)
	}

	notes := existing.Notes
	if req.Notes.Set {
		notes = sanitizeOptText(req.Notes.Value)
	}

	colorHex := existing.ColorHex
	if req.ColorHex.Set {
		colorHex = sanitizeOptText(req.ColorHex.Value)
		if colorHex != nil && !hexColorPattern.MatchString(*colorHex) {
			errs = append(errs, response.FieldError{Field: "color_hex", Message: "Warna mata kuliah harus format hex #RRGGBB."})
		}
	}

	if len(errs) > 0 {
		return nil, &ValidationError{Fields: errs}
	}

	updated, err := s.queries.UpdateCourse(ctx, sqlc.UpdateCourseParams{
		ID:        courseID,
		UserID:    userID,
		Title:     title,
		Lecturer:  lecturer,
		DayOfWeek: day,
		StartTime: startTime,
		EndTime:   endTime,
		Room:      room,
		ClassCode: classCode,
		Notes:     notes,
		ColorHex:  colorHex,
	})
	if err != nil {
		return nil, err
	}

	dto := CourseFromModel(updated)
	dto.ActiveTasksCount = existing.ActiveTasksCount
	dto.UploadCount = existing.UploadCount
	dto.QuestionCount = existing.QuestionCount
	return &dto, nil
}

func (s *Service) Archive(ctx context.Context, userID, courseID uuid.UUID, archived bool) (*CourseDTO, error) {
	updated, err := s.queries.ArchiveCourse(ctx, sqlc.ArchiveCourseParams{
		ID:       courseID,
		UserID:   userID,
		Archived: archived,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrCourseNotFound
		}
		return nil, err
	}
	dto := CourseFromModel(updated)
	return &dto, nil
}

func (s *Service) Delete(ctx context.Context, userID, courseID uuid.UUID) error {
	rows, err := s.queries.SoftDeleteCourse(ctx, sqlc.SoftDeleteCourseParams{
		ID:     courseID,
		UserID: userID,
	})
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrCourseNotFound
	}
	if s.reminderCanceller != nil {
		s.reminderCanceller.CancelForCourse(ctx, userID, courseID)
	}
	return nil
}

func (s *Service) UpsertExam(ctx context.Context, userID, courseID uuid.UUID, examType string, req UpsertExamRequest) (*CourseExamDTO, error) {
	examType = strings.ToLower(strings.TrimSpace(examType))
	if examType != "uts" && examType != "uas" {
		return nil, &ValidationError{
			Fields: []response.FieldError{{Field: "exam_type", Message: "Tipe ujian harus uts atau uas."}},
		}
	}

	course, err := s.queries.GetCourseByID(ctx, sqlc.GetCourseByIDParams{
		ID:     courseID,
		UserID: userID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrCourseNotFound
		}
		return nil, err
	}

	title := strings.TrimSpace(req.Title)
	if title == "" {
		title = strings.ToUpper(examType) + " " + course.Title
	} else if len([]rune(title)) > 160 {
		return nil, &ValidationError{
			Fields: []response.FieldError{{Field: "title", Message: "Judul ujian maksimal 160 karakter."}},
		}
	}

	desc := sanitizeOptText(req.Description)

	existing, err := s.queries.GetExamByCourseAndType(ctx, sqlc.GetExamByCourseAndTypeParams{
		CourseID: courseID,
		UserID:   userID,
		ExamType: examType,
	})
	if err == nil {
		updated, errUpd := s.queries.UpdateCourseExam(ctx, sqlc.UpdateCourseExamParams{
			ID:          existing.ID,
			UserID:      userID,
			Title:       title,
			ExamAt:      req.ExamAt,
			Description: desc,
		})
		if errUpd != nil {
			return nil, errUpd
		}
		dto := ExamFromModel(updated)
		return &dto, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	id, err := uuidutil.NewV7()
	if err != nil {
		return nil, err
	}
	created, err := s.queries.CreateCourseExam(ctx, sqlc.CreateCourseExamParams{
		ID:          id,
		CourseID:    courseID,
		UserID:      userID,
		ExamType:    examType,
		Title:       title,
		ExamAt:      req.ExamAt,
		Description: desc,
	})
	if err != nil {
		return nil, err
	}
	dto := ExamFromModel(created)
	return &dto, nil
}

func (s *Service) ModifyExamLinks(ctx context.Context, userID, examID uuid.UUID, link bool, req ExamLinksRequest) (*ExamLinksResultDTO, error) {
	if _, err := s.queries.GetExamByID(ctx, sqlc.GetExamByIDParams{
		ID:     examID,
		UserID: userID,
	}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrExamNotFound
		}
		return nil, err
	}

	examNull := uuid.NullUUID{UUID: examID, Valid: true}

	if len(req.UploadIDs) > 0 {
		if link {
			if err := s.queries.LinkUploadsToExam(ctx, sqlc.LinkUploadsToExamParams{
				UserID: userID,
				ExamID: examNull,
				Ids:    req.UploadIDs,
			}); err != nil {
				return nil, err
			}
		} else {
			if err := s.queries.UnlinkUploadsFromExam(ctx, sqlc.UnlinkUploadsFromExamParams{
				UserID: userID,
				ExamID: examNull,
				Ids:    req.UploadIDs,
			}); err != nil {
				return nil, err
			}
		}
	}

	if len(req.QuestionIDs) > 0 {
		if link {
			if err := s.queries.LinkQuestionsToExam(ctx, sqlc.LinkQuestionsToExamParams{
				UserID: userID,
				ExamID: examNull,
				Ids:    req.QuestionIDs,
			}); err != nil {
				return nil, err
			}
		} else {
			if err := s.queries.UnlinkQuestionsFromExam(ctx, sqlc.UnlinkQuestionsFromExamParams{
				UserID: userID,
				ExamID: examNull,
				Ids:    req.QuestionIDs,
			}); err != nil {
				return nil, err
			}
		}
	}

	return &ExamLinksResultDTO{
		ExamID:                examID,
		UpdatedUploadsCount:   len(req.UploadIDs),
		UpdatedQuestionsCount: len(req.QuestionIDs),
	}, nil
}

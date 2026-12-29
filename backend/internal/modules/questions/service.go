package questions

import (
	"context"
	"errors"
	"net/url"
	"path/filepath"
	"strings"

	"github.com/firdyridho/pleriva/backend/internal/db/sqlc"
	"github.com/firdyridho/pleriva/backend/internal/shared/response"
	"github.com/firdyridho/pleriva/backend/internal/shared/storage"
	uuidutil "github.com/firdyridho/pleriva/backend/internal/shared/uuid"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var (
	ErrQuestionNotFound = errors.New("study question not found")
	ErrFileMissing      = errors.New("question side has no file")
	ErrInvalidSide      = errors.New("side must be question or answer")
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

func isValidDifficulty(d string) bool {
	return d == "easy" || d == "medium" || d == "hard"
}

func isValidHTTPURL(raw string) bool {
	u, err := url.ParseRequestURI(strings.TrimSpace(raw))
	if err != nil {
		return false
	}
	return (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

func ValidateCreateInput(input CreateQuestionInput) (title, difficulty string, qText, qLink, aText, aLink, notes, sourceRef *string, errs []response.FieldError) {
	title = strings.TrimSpace(input.Title)
	if title == "" {
		errs = append(errs, response.FieldError{Field: "title", Message: "Judul soal wajib diisi."})
	} else if len([]rune(title)) > 180 {
		errs = append(errs, response.FieldError{Field: "title", Message: "Judul soal maksimal 180 karakter."})
	}

	if input.CourseID != nil && input.OrgID != nil {
		errs = append(errs, response.FieldError{Field: "course_id", Message: "Soal tidak dapat sekaligus terikat ke mata kuliah dan organisasi."})
	}

	difficulty = strings.ToLower(strings.TrimSpace(input.Difficulty))
	if difficulty == "" {
		difficulty = "medium"
	} else if !isValidDifficulty(difficulty) {
		errs = append(errs, response.FieldError{Field: "difficulty", Message: "Tingkat kesulitan harus easy, medium, atau hard."})
	}

	qText = sanitizeOptText(input.QuestionText)
	qLink = sanitizeOptText(input.QuestionLink)
	if qLink != nil && !isValidHTTPURL(*qLink) {
		errs = append(errs, response.FieldError{Field: "question_link", Message: "Tautan soal harus berupa URL http:// atau https:// yang valid."})
	}

	aText = sanitizeOptText(input.AnswerText)
	aLink = sanitizeOptText(input.AnswerLink)
	if aLink != nil && !isValidHTTPURL(*aLink) {
		errs = append(errs, response.FieldError{Field: "answer_link", Message: "Tautan jawaban harus berupa URL http:// atau https:// yang valid."})
	}

	if qText == nil && qLink == nil && input.QuestionFile == nil {
		errs = append(errs, response.FieldError{Field: "question_text", Message: "Isi minimal salah satu: teks soal, berkas soal, atau tautan soal."})
	}

	notes = sanitizeOptText(input.Notes)
	sourceRef = sanitizeOptText(input.SourceRef)
	return
}

func parseOptionalFilterUUID(raw, field string) (uuid.NullUUID, *response.FieldError) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return uuid.NullUUID{Valid: false}, nil
	}
	parsed, err := uuid.Parse(trimmed)
	if err != nil {
		return uuid.NullUUID{}, &response.FieldError{Field: field, Message: "Format UUID filter tidak valid."}
	}
	return uuid.NullUUID{UUID: parsed, Valid: true}, nil
}

func (s *Service) List(ctx context.Context, userID uuid.UUID, f ListQuestionsFilter) ([]StudyQuestionDTO, response.Meta, error) {
	page := f.Page
	if page < 1 {
		page = 1
	}
	perPage := f.PerPage
	if perPage <= 0 {
		perPage = 20
	} else if perPage > 100 {
		perPage = 100
	}
	offset := int32((page - 1) * perPage)

	var errs []response.FieldError
	courseNull, errF := parseOptionalFilterUUID(f.CourseID, "course_id")
	if errF != nil {
		errs = append(errs, *errF)
	}
	orgNull, errF := parseOptionalFilterUUID(f.OrgID, "org_id")
	if errF != nil {
		errs = append(errs, *errF)
	}
	taskNull, errF := parseOptionalFilterUUID(f.TaskID, "task_id")
	if errF != nil {
		errs = append(errs, *errF)
	}
	examNull, errF := parseOptionalFilterUUID(f.ExamID, "exam_id")
	if errF != nil {
		errs = append(errs, *errF)
	}
	if len(errs) > 0 {
		return nil, response.Meta{}, &ValidationError{Fields: errs}
	}

	var scopePtr, diffPtr, searchPtr *string
	if v := strings.ToLower(strings.TrimSpace(f.Scope)); v != "" {
		scopePtr = &v
	}
	if v := strings.ToLower(strings.TrimSpace(f.Difficulty)); v != "" && v != "all" {
		if !isValidDifficulty(v) {
			return nil, response.Meta{}, &ValidationError{
				Fields: []response.FieldError{{Field: "difficulty", Message: "Filter tingkat kesulitan harus easy, medium, atau hard."}},
			}
		}
		diffPtr = &v
	}
	if v := strings.TrimSpace(f.Search); v != "" {
		searchPtr = &v
	}

	total, err := s.queries.CountStudyQuestionsByUser(ctx, sqlc.CountStudyQuestionsByUserParams{
		UserID:           userID,
		CourseID:         courseNull,
		OrgID:            orgNull,
		TaskID:           taskNull,
		ExamID:           examNull,
		ScopeFilter:      scopePtr,
		DifficultyFilter: diffPtr,
		SearchQuery:      searchPtr,
	})
	if err != nil {
		return nil, response.Meta{}, err
	}

	rows, err := s.queries.ListStudyQuestionsByUser(ctx, sqlc.ListStudyQuestionsByUserParams{
		UserID:           userID,
		Limit:            int32(perPage),
		Offset:           offset,
		CourseID:         courseNull,
		OrgID:            orgNull,
		TaskID:           taskNull,
		ExamID:           examNull,
		ScopeFilter:      scopePtr,
		DifficultyFilter: diffPtr,
		SearchQuery:      searchPtr,
	})
	if err != nil {
		return nil, response.Meta{}, err
	}

	items := make([]StudyQuestionDTO, 0, len(rows))
	for _, r := range rows {
		items = append(items, QuestionFromRow(r))
	}

	totalPages := 0
	if total > 0 {
		totalPages = int((total + int64(perPage) - 1) / int64(perPage))
	}
	return items, response.Meta{
		Page:       page,
		PerPage:    perPage,
		Total:      int(total),
		TotalPages: totalPages,
	}, nil
}

func (s *Service) verifyRelations(ctx context.Context, userID uuid.UUID, courseID, orgID, taskID, examID *uuid.UUID) (courseNull, orgNull, taskNull, examNull uuid.NullUUID, errs []response.FieldError, err error) {
	if courseID != nil {
		if _, errC := s.queries.GetCourseByID(ctx, sqlc.GetCourseByIDParams{ID: *courseID, UserID: userID}); errC != nil {
			if errors.Is(errC, pgx.ErrNoRows) {
				errs = append(errs, response.FieldError{Field: "course_id", Message: "Mata kuliah tidak ditemukan."})
			} else {
				return courseNull, orgNull, taskNull, examNull, nil, errC
			}
		} else {
			courseNull = uuid.NullUUID{UUID: *courseID, Valid: true}
		}
	}
	if orgID != nil {
		if _, errO := s.queries.GetOrganisationByID(ctx, sqlc.GetOrganisationByIDParams{ID: *orgID, UserID: userID}); errO != nil {
			if errors.Is(errO, pgx.ErrNoRows) {
				errs = append(errs, response.FieldError{Field: "org_id", Message: "Organisasi tidak ditemukan."})
			} else {
				return courseNull, orgNull, taskNull, examNull, nil, errO
			}
		} else {
			orgNull = uuid.NullUUID{UUID: *orgID, Valid: true}
		}
	}
	if taskID != nil {
		taskRow, errT := s.queries.GetTaskByID(ctx, sqlc.GetTaskByIDParams{ID: *taskID, UserID: userID})
		if errT != nil {
			if errors.Is(errT, pgx.ErrNoRows) {
				errs = append(errs, response.FieldError{Field: "task_id", Message: "Tugas tidak ditemukan."})
			} else {
				return courseNull, orgNull, taskNull, examNull, nil, errT
			}
		} else {
			taskNull = uuid.NullUUID{UUID: *taskID, Valid: true}
			if !courseNull.Valid && !orgNull.Valid {
				if taskRow.CourseID.Valid {
					courseNull = taskRow.CourseID
				} else if taskRow.OrgID.Valid {
					orgNull = taskRow.OrgID
				}
			}
		}
	}
	if examID != nil {
		examRow, errE := s.queries.GetExamByID(ctx, sqlc.GetExamByIDParams{ID: *examID, UserID: userID})
		if errE != nil {
			if errors.Is(errE, pgx.ErrNoRows) {
				errs = append(errs, response.FieldError{Field: "exam_id", Message: "Paket ujian tidak ditemukan."})
			} else {
				return courseNull, orgNull, taskNull, examNull, nil, errE
			}
		} else {
			examNull = uuid.NullUUID{UUID: *examID, Valid: true}
			if !courseNull.Valid && !orgNull.Valid {
				courseNull = uuid.NullUUID{UUID: examRow.CourseID, Valid: true}
			}
		}
	}
	return courseNull, orgNull, taskNull, examNull, errs, nil
}

func (s *Service) Create(ctx context.Context, userID uuid.UUID, input CreateQuestionInput) (*StudyQuestionDTO, error) {
	title, difficulty, qText, qLink, aText, aLink, notes, sourceRef, errs := ValidateCreateInput(input)
	if len(errs) > 0 {
		return nil, &ValidationError{Fields: errs}
	}

	courseNull, orgNull, taskNull, examNull, relErrs, err := s.verifyRelations(ctx, userID, input.CourseID, input.OrgID, input.TaskID, input.ExamID)
	if err != nil {
		return nil, err
	}
	if len(relErrs) > 0 {
		return nil, &ValidationError{Fields: relErrs}
	}

	var qFilePath, qFileName, aFilePath, aFileName *string
	if input.QuestionFile != nil {
		qFilePath = &input.QuestionFile.RelativePath
		qFileName = &input.QuestionFile.OriginalFilename
	}
	if input.AnswerFile != nil {
		aFilePath = &input.AnswerFile.RelativePath
		aFileName = &input.AnswerFile.OriginalFilename
	}

	id, err := uuidutil.NewV7()
	if err != nil {
		return nil, err
	}

	created, err := s.queries.CreateStudyQuestion(ctx, sqlc.CreateStudyQuestionParams{
		ID:               id,
		UserID:           userID,
		CourseID:         courseNull,
		OrgID:            orgNull,
		TaskID:           taskNull,
		ExamID:           examNull,
		Title:            title,
		QuestionText:     qText,
		QuestionFilePath: qFilePath,
		QuestionFileName: qFileName,
		QuestionLink:     qLink,
		AnswerText:       aText,
		AnswerFilePath:   aFilePath,
		AnswerFileName:   aFileName,
		AnswerLink:       aLink,
		Notes:            notes,
		SourceRef:        sourceRef,
		Difficulty:       difficulty,
	})
	if err != nil {
		return nil, err
	}

	row, err := s.queries.GetStudyQuestionByID(ctx, sqlc.GetStudyQuestionByIDParams{ID: created.ID, UserID: userID})
	if err != nil {
		return nil, err
	}
	dto := QuestionFromRow(row)
	return &dto, nil
}

func (s *Service) Update(ctx context.Context, userID, questionID uuid.UUID, req UpdateQuestionRequest) (*StudyQuestionDTO, error) {
	existing, err := s.queries.GetStudyQuestionByID(ctx, sqlc.GetStudyQuestionByIDParams{ID: questionID, UserID: userID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrQuestionNotFound
		}
		return nil, err
	}

	var errs []response.FieldError
	title := existing.Title
	if req.Title.Set {
		if req.Title.Value == nil || strings.TrimSpace(*req.Title.Value) == "" {
			errs = append(errs, response.FieldError{Field: "title", Message: "Judul soal wajib diisi."})
		} else if len([]rune(strings.TrimSpace(*req.Title.Value))) > 180 {
			errs = append(errs, response.FieldError{Field: "title", Message: "Judul soal maksimal 180 karakter."})
		} else {
			title = strings.TrimSpace(*req.Title.Value)
		}
	}

	qText := existing.QuestionText
	if req.QuestionText.Set {
		qText = sanitizeOptText(req.QuestionText.Value)
	}
	qLink := existing.QuestionLink
	if req.QuestionLink.Set {
		qLink = sanitizeOptText(req.QuestionLink.Value)
		if qLink != nil && !isValidHTTPURL(*qLink) {
			errs = append(errs, response.FieldError{Field: "question_link", Message: "Tautan soal harus berupa URL http:// atau https:// yang valid."})
		}
	}

	aText := existing.AnswerText
	if req.AnswerText.Set {
		aText = sanitizeOptText(req.AnswerText.Value)
	}
	aLink := existing.AnswerLink
	if req.AnswerLink.Set {
		aLink = sanitizeOptText(req.AnswerLink.Value)
		if aLink != nil && !isValidHTTPURL(*aLink) {
			errs = append(errs, response.FieldError{Field: "answer_link", Message: "Tautan jawaban harus berupa URL http:// atau https:// yang valid."})
		}
	}

	notes := existing.Notes
	if req.Notes.Set {
		notes = sanitizeOptText(req.Notes.Value)
	}
	sourceRef := existing.SourceRef
	if req.SourceRef.Set {
		sourceRef = sanitizeOptText(req.SourceRef.Value)
	}

	difficulty := existing.Difficulty
	if req.Difficulty.Set {
		if req.Difficulty.Value == nil || !isValidDifficulty(strings.ToLower(strings.TrimSpace(*req.Difficulty.Value))) {
			errs = append(errs, response.FieldError{Field: "difficulty", Message: "Tingkat kesulitan harus easy, medium, atau hard."})
		} else {
			difficulty = strings.ToLower(strings.TrimSpace(*req.Difficulty.Value))
		}
	}

	qPath := existing.QuestionFilePath
	qName := existing.QuestionFileName
	if req.RemoveQuestionFile {
		qPath = nil
		qName = nil
	}
	if req.NewQuestionFile != nil {
		qPath = &req.NewQuestionFile.RelativePath
		qName = &req.NewQuestionFile.OriginalFilename
	}

	aPath := existing.AnswerFilePath
	aName := existing.AnswerFileName
	if req.RemoveAnswerFile {
		aPath = nil
		aName = nil
	}
	if req.NewAnswerFile != nil {
		aPath = &req.NewAnswerFile.RelativePath
		aName = &req.NewAnswerFile.OriginalFilename
	}

	if qText == nil && qLink == nil && (qPath == nil || *qPath == "") {
		errs = append(errs, response.FieldError{Field: "question_text", Message: "Soal tidak boleh kosong seluruhnya."})
	}

	taskNull := existing.TaskID
	if req.TaskID.Set {
		if req.TaskID.Value == nil {
			taskNull = uuid.NullUUID{Valid: false}
		} else {
			_, _, tNull, _, relErrs, errV := s.verifyRelations(ctx, userID, nil, nil, req.TaskID.Value, nil)
			if errV != nil {
				return nil, errV
			}
			errs = append(errs, relErrs...)
			taskNull = tNull
		}
	}

	examNull := existing.ExamID
	if req.ExamID.Set {
		if req.ExamID.Value == nil {
			examNull = uuid.NullUUID{Valid: false}
		} else {
			_, _, _, eNull, relErrs, errV := s.verifyRelations(ctx, userID, nil, nil, nil, req.ExamID.Value)
			if errV != nil {
				return nil, errV
			}
			errs = append(errs, relErrs...)
			examNull = eNull
		}
	}

	if len(errs) > 0 {
		return nil, &ValidationError{Fields: errs}
	}

	if _, err := s.queries.UpdateStudyQuestion(ctx, sqlc.UpdateStudyQuestionParams{
		ID:               questionID,
		UserID:           userID,
		Title:            title,
		QuestionText:     qText,
		QuestionFilePath: qPath,
		QuestionFileName: qName,
		QuestionLink:     qLink,
		AnswerText:       aText,
		AnswerFilePath:   aPath,
		AnswerFileName:   aName,
		AnswerLink:       aLink,
		Notes:            notes,
		SourceRef:        sourceRef,
		Difficulty:       difficulty,
		TaskID:           taskNull,
		ExamID:           examNull,
	}); err != nil {
		return nil, err
	}

	row, err := s.queries.GetStudyQuestionByID(ctx, sqlc.GetStudyQuestionByIDParams{ID: questionID, UserID: userID})
	if err != nil {
		return nil, err
	}
	dto := QuestionFromRow(row)
	return &dto, nil
}

func (s *Service) LinkToTask(ctx context.Context, userID, questionID uuid.UUID, taskID *uuid.UUID) (*StudyQuestionDTO, error) {
	if _, err := s.queries.GetStudyQuestionByID(ctx, sqlc.GetStudyQuestionByIDParams{ID: questionID, UserID: userID}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrQuestionNotFound
		}
		return nil, err
	}

	taskNull := uuid.NullUUID{Valid: false}
	if taskID != nil {
		if _, err := s.queries.GetTaskByID(ctx, sqlc.GetTaskByIDParams{ID: *taskID, UserID: userID}); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, &ValidationError{
					Fields: []response.FieldError{{Field: "task_id", Message: "Tugas tidak ditemukan."}},
				}
			}
			return nil, err
		}
		taskNull = uuid.NullUUID{UUID: *taskID, Valid: true}
	}

	if _, err := s.queries.LinkQuestionToTask(ctx, sqlc.LinkQuestionToTaskParams{
		ID:     questionID,
		UserID: userID,
		TaskID: taskNull,
	}); err != nil {
		return nil, err
	}
	row, err := s.queries.GetStudyQuestionByID(ctx, sqlc.GetStudyQuestionByIDParams{ID: questionID, UserID: userID})
	if err != nil {
		return nil, err
	}
	dto := QuestionFromRow(row)
	return &dto, nil
}

func (s *Service) Delete(ctx context.Context, userID, questionID uuid.UUID) error {
	rows, err := s.queries.SoftDeleteStudyQuestion(ctx, sqlc.SoftDeleteStudyQuestionParams{
		ID:     questionID,
		UserID: userID,
	})
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrQuestionNotFound
	}
	return nil
}

func (s *Service) GetSideFileInfo(ctx context.Context, userID, questionID uuid.UUID, side string) (relPath, origName, mimeType string, err error) {
	side = strings.ToLower(strings.TrimSpace(side))
	if side != "question" && side != "answer" {
		return "", "", "", ErrInvalidSide
	}

	row, err := s.queries.GetStudyQuestionByID(ctx, sqlc.GetStudyQuestionByIDParams{ID: questionID, UserID: userID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", "", "", ErrQuestionNotFound
		}
		return "", "", "", err
	}

	var pathPtr, namePtr *string
	if side == "question" {
		pathPtr = row.QuestionFilePath
		namePtr = row.QuestionFileName
	} else {
		pathPtr = row.AnswerFilePath
		namePtr = row.AnswerFileName
	}

	if pathPtr == nil || strings.TrimSpace(*pathPtr) == "" {
		return "", "", "", ErrFileMissing
	}

	orig := side + filepath.Ext(*pathPtr)
	if namePtr != nil && strings.TrimSpace(*namePtr) != "" {
		orig = *namePtr
	}
	ext := strings.ToLower(filepath.Ext(orig))
	mime, ok := storage.AllowedExtensions[ext]
	if !ok {
		mime = "application/octet-stream"
	}
	return *pathPtr, orig, mime, nil
}

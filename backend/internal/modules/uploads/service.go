package uploads

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strings"

	"github.com/firdyridho/pleriva/backend/internal/db/sqlc"
	"github.com/firdyridho/pleriva/backend/internal/shared/response"
	"github.com/firdyridho/pleriva/backend/internal/shared/storage"
	uuidutil "github.com/firdyridho/pleriva/backend/internal/shared/uuid"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var (
	ErrUploadNotFound = errors.New("upload not found")
	ErrFileMissing    = errors.New("upload has no local file")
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

func isValidUploadType(t string) bool {
	return t == "material" || t == "submission" || t == "resource" || t == "other"
}

func isValidHTTPURL(raw string) bool {
	u, err := url.ParseRequestURI(strings.TrimSpace(raw))
	if err != nil {
		return false
	}
	return (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

func NormalizeExtraLinks(links []ExtraLinkDTO) ([]ExtraLinkDTO, []byte, []response.FieldError) {
	if len(links) == 0 {
		return []ExtraLinkDTO{}, []byte("[]"), nil
	}
	var errs []response.FieldError
	clean := make([]ExtraLinkDTO, 0, len(links))
	for _, item := range links {
		rawURL := strings.TrimSpace(item.URL)
		if rawURL == "" {
			continue
		}
		if !isValidHTTPURL(rawURL) {
			errs = append(errs, response.FieldError{Field: "extra_links", Message: "Setiap tautan tambahan harus berupa URL http:// atau https:// yang valid."})
			continue
		}
		label := strings.TrimSpace(item.Label)
		if label == "" {
			label = storage.DetectPlatformLabel(rawURL)
		}
		clean = append(clean, ExtraLinkDTO{Label: label, URL: rawURL})
	}
	encoded, err := json.Marshal(clean)
	if err != nil {
		encoded = []byte("[]")
	}
	return clean, encoded, errs
}

func ValidateCreateInput(input CreateUploadInput) (uploadType, title string, linkURL *string, extraJSON []byte, errs []response.FieldError) {
	uploadType = strings.ToLower(strings.TrimSpace(input.UploadType))
	if uploadType == "" {
		uploadType = "material"
	} else if !isValidUploadType(uploadType) {
		errs = append(errs, response.FieldError{Field: "upload_type", Message: "Tipe unggahan harus material, submission, resource, atau other."})
	}

	if input.CourseID != nil && input.OrgID != nil {
		errs = append(errs, response.FieldError{Field: "course_id", Message: "Unggahan tidak dapat sekaligus terikat ke mata kuliah dan organisasi."})
	}

	linkURL = sanitizeOptText(input.LinkURL)
	if linkURL != nil && !isValidHTTPURL(*linkURL) {
		errs = append(errs, response.FieldError{Field: "link_url", Message: "Tautan harus berupa URL http:// atau https:// yang valid."})
	}

	if input.SavedFile == nil && linkURL == nil {
		errs = append(errs, response.FieldError{Field: "file", Message: "Pilih berkas untuk diunggah atau masukkan tautan URL materi."})
	}

	title = strings.TrimSpace(input.Title)
	if title == "" && input.SavedFile != nil {
		title = strings.TrimSpace(input.SavedFile.OriginalFilename)
	}
	if title == "" {
		errs = append(errs, response.FieldError{Field: "title", Message: "Judul materi atau berkas wajib diisi."})
	} else if len([]rune(title)) > 180 {
		errs = append(errs, response.FieldError{Field: "title", Message: "Judul materi maksimal 180 karakter."})
	}

	_, extraJSON, linkErrs := NormalizeExtraLinks(input.ExtraLinks)
	errs = append(errs, linkErrs...)
	return uploadType, title, linkURL, extraJSON, errs
}

func parseOptionalFilterUUID(raw, field string) (uuid.NullUUID, *response.FieldError) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return uuid.NullUUID{Valid: false}, nil
	}
	parsed, err := uuid.Parse(trimmed)
	if err != nil {
		return uuid.NullUUID{}, &response.FieldError{Field: field, Message: "Format ID filter tidak valid."}
	}
	return uuid.NullUUID{UUID: parsed, Valid: true}, nil
}

func (s *Service) List(ctx context.Context, userID uuid.UUID, f ListUploadsFilter) ([]UploadDTO, response.Meta, error) {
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

	var scopePtr, searchPtr *string
	if v := strings.ToLower(strings.TrimSpace(f.Scope)); v != "" {
		scopePtr = &v
	}
	if v := strings.TrimSpace(f.Search); v != "" {
		searchPtr = &v
	}

	total, err := s.queries.CountUploadsByUser(ctx, sqlc.CountUploadsByUserParams{
		UserID:      userID,
		CourseID:    courseNull,
		OrgID:       orgNull,
		TaskID:      taskNull,
		ExamID:      examNull,
		ScopeFilter: scopePtr,
		SearchQuery: searchPtr,
	})
	if err != nil {
		return nil, response.Meta{}, err
	}

	rows, err := s.queries.ListUploadsByUser(ctx, sqlc.ListUploadsByUserParams{
		UserID:      userID,
		Limit:       int32(perPage),
		Offset:      offset,
		CourseID:    courseNull,
		OrgID:       orgNull,
		TaskID:      taskNull,
		ExamID:      examNull,
		ScopeFilter: scopePtr,
		SearchQuery: searchPtr,
	})
	if err != nil {
		return nil, response.Meta{}, err
	}

	items := make([]UploadDTO, 0, len(rows))
	for _, r := range rows {
		items = append(items, UploadFromRow(r))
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
			// Inherit course_id/org_id cleanly if omitted during direct task upload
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

func (s *Service) Create(ctx context.Context, userID uuid.UUID, input CreateUploadInput) (*UploadDTO, error) {
	uploadType, title, linkURL, extraJSON, errs := ValidateCreateInput(input)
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

	var origName, storagePath, mimeType *string
	var fileSize int64
	if input.SavedFile != nil {
		origName = &input.SavedFile.OriginalFilename
		storagePath = &input.SavedFile.RelativePath
		mimeType = &input.SavedFile.MimeType
		fileSize = input.SavedFile.Size
	}

	id, err := uuidutil.NewV7()
	if err != nil {
		return nil, err
	}

	created, err := s.queries.CreateUpload(ctx, sqlc.CreateUploadParams{
		ID:               id,
		UserID:           userID,
		CourseID:         courseNull,
		OrgID:            orgNull,
		TaskID:           taskNull,
		ExamID:           examNull,
		UploadType:       uploadType,
		Title:            title,
		OriginalFilename: origName,
		StoragePath:      storagePath,
		LinkUrl:          linkURL,
		Notes:            sanitizeOptText(input.Notes),
		ExtraLinks:       extraJSON,
		FileSize:         fileSize,
		MimeType:         mimeType,
	})
	if err != nil {
		return nil, err
	}

	row, err := s.queries.GetUploadByID(ctx, sqlc.GetUploadByIDParams{ID: created.ID, UserID: userID})
	if err != nil {
		dto := UploadFromModel(created)
		return &dto, nil
	}
	dto := UploadFromRow(row)
	return &dto, nil
}

func (s *Service) Get(ctx context.Context, userID, uploadID uuid.UUID) (*UploadDTO, error) {
	row, err := s.queries.GetUploadByID(ctx, sqlc.GetUploadByIDParams{ID: uploadID, UserID: userID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUploadNotFound
		}
		return nil, err
	}
	dto := UploadFromRow(row)
	return &dto, nil
}

func (s *Service) GetStreamInfo(ctx context.Context, userID, uploadID uuid.UUID) (storagePath, originalFilename, mimeType string, err error) {
	row, err := s.queries.GetUploadByID(ctx, sqlc.GetUploadByIDParams{ID: uploadID, UserID: userID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", "", "", ErrUploadNotFound
		}
		return "", "", "", err
	}
	if row.StoragePath == nil || strings.TrimSpace(*row.StoragePath) == "" {
		return "", "", "", ErrFileMissing
	}
	orig := row.Title
	if row.OriginalFilename != nil && *row.OriginalFilename != "" {
		orig = *row.OriginalFilename
	}
	mime := "application/octet-stream"
	if row.MimeType != nil && *row.MimeType != "" {
		mime = *row.MimeType
	}
	return *row.StoragePath, orig, mime, nil
}

func (s *Service) Update(ctx context.Context, userID, uploadID uuid.UUID, req UpdateUploadRequest) (*UploadDTO, error) {
	existing, err := s.queries.GetUploadByID(ctx, sqlc.GetUploadByIDParams{ID: uploadID, UserID: userID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUploadNotFound
		}
		return nil, err
	}

	var errs []response.FieldError
	title := existing.Title
	if req.Title.Set {
		if req.Title.Value == nil || strings.TrimSpace(*req.Title.Value) == "" {
			errs = append(errs, response.FieldError{Field: "title", Message: "Judul materi wajib diisi."})
		} else if len([]rune(strings.TrimSpace(*req.Title.Value))) > 180 {
			errs = append(errs, response.FieldError{Field: "title", Message: "Judul materi maksimal 180 karakter."})
		} else {
			title = strings.TrimSpace(*req.Title.Value)
		}
	}

	uploadType := existing.UploadType
	if req.UploadType.Set {
		if req.UploadType.Value == nil || !isValidUploadType(strings.ToLower(strings.TrimSpace(*req.UploadType.Value))) {
			errs = append(errs, response.FieldError{Field: "upload_type", Message: "Tipe unggahan tidak valid."})
		} else {
			uploadType = strings.ToLower(strings.TrimSpace(*req.UploadType.Value))
		}
	}

	linkURL := existing.LinkUrl
	if req.LinkURL.Set {
		linkURL = sanitizeOptText(req.LinkURL.Value)
		if linkURL != nil && !isValidHTTPURL(*linkURL) {
			errs = append(errs, response.FieldError{Field: "link_url", Message: "Tautan harus berupa URL http:// atau https:// yang valid."})
		}
	}

	if (existing.StoragePath == nil || *existing.StoragePath == "") && linkURL == nil {
		errs = append(errs, response.FieldError{Field: "link_url", Message: "Unggahan URL tanpa berkas tidak boleh mengosongkan link_url."})
	}

	notes := existing.Notes
	if req.Notes.Set {
		notes = sanitizeOptText(req.Notes.Value)
	}

	extraLinks := existing.ExtraLinks
	if extraLinks == nil {
		extraLinks = []byte("[]")
	}
	if req.ExtraLinks.Set {
		var linkErrs []response.FieldError
		var list []ExtraLinkDTO
		if req.ExtraLinks.Value != nil {
			list = *req.ExtraLinks.Value
		}
		_, extraLinks, linkErrs = NormalizeExtraLinks(list)
		errs = append(errs, linkErrs...)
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

	_, err = s.queries.UpdateUpload(ctx, sqlc.UpdateUploadParams{
		ID:         uploadID,
		UserID:     userID,
		Title:      title,
		UploadType: uploadType,
		LinkUrl:    linkURL,
		Notes:      notes,
		ExtraLinks: extraLinks,
		TaskID:     taskNull,
		ExamID:     examNull,
	})
	if err != nil {
		return nil, err
	}

	return s.Get(ctx, userID, uploadID)
}

func (s *Service) LinkToTask(ctx context.Context, userID, uploadID uuid.UUID, taskID *uuid.UUID) (*UploadDTO, error) {
	if _, err := s.queries.GetUploadByID(ctx, sqlc.GetUploadByIDParams{ID: uploadID, UserID: userID}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUploadNotFound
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

	if _, err := s.queries.LinkUploadToTask(ctx, sqlc.LinkUploadToTaskParams{
		ID:     uploadID,
		UserID: userID,
		TaskID: taskNull,
	}); err != nil {
		return nil, err
	}
	return s.Get(ctx, userID, uploadID)
}

func (s *Service) Delete(ctx context.Context, userID, uploadID uuid.UUID) error {
	rows, err := s.queries.SoftDeleteUpload(ctx, sqlc.SoftDeleteUploadParams{
		ID:     uploadID,
		UserID: userID,
	})
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrUploadNotFound
	}
	return nil
}

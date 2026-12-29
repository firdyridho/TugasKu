package questions

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/firdyridho/pleriva/backend/internal/shared/middleware"
	"github.com/firdyridho/pleriva/backend/internal/shared/response"
	"github.com/firdyridho/pleriva/backend/internal/shared/storage"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type Handler struct {
	service *Service
	store   *storage.LocalStore
}

func NewHandler(service *Service, store *storage.LocalStore) *Handler {
	return &Handler{
		service: service,
		store:   store,
	}
}

func parseOptFormUUID(val, field string, errs *[]response.FieldError) *uuid.UUID {
	trimmed := strings.TrimSpace(val)
	if trimmed == "" {
		return nil
	}
	parsed, err := uuid.Parse(trimmed)
	if err != nil {
		*errs = append(*errs, response.FieldError{Field: field, Message: "Format UUID tidak valid."})
		return nil
	}
	return &parsed
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	perPage, _ := strconv.Atoi(q.Get("per_page"))

	items, meta, err := h.service.List(r.Context(), userID, ListQuestionsFilter{
		Page:       page,
		PerPage:    perPage,
		CourseID:   q.Get("course_id"),
		OrgID:      q.Get("org_id"),
		TaskID:     q.Get("task_id"),
		ExamID:     q.Get("exam_id"),
		Scope:      q.Get("scope"),
		Difficulty: q.Get("difficulty"),
		Search:     q.Get("search"),
	})
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Parameter filter soal tidak valid.", valErr.Fields...)
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memuat bank soal.")
		return
	}
	response.JSONWithMeta(w, http.StatusOK, items, &meta)
}

func (h *Handler) saveOptionalFormFile(w http.ResponseWriter, r *http.Request, userID uuid.UUID, field string) (*storage.SavedFile, bool) {
	file, header, err := r.FormFile(field)
	if err != nil {
		if errors.Is(err, http.ErrMissingFile) {
			return nil, true
		}
		response.Error(w, http.StatusBadRequest, "INVALID_FILE", "Gagal membaca berkas "+field+".")
		return nil, false
	}
	defer file.Close()

	saved, errSave := h.store.SaveMultipartFile(userID, file, header)
	if errSave != nil {
		switch {
		case errors.Is(errSave, storage.ErrFileTooLarge):
			response.Error(w, http.StatusRequestEntityTooLarge, "FILE_TOO_LARGE", "Ukuran berkas melebihi batas maksimal 25 MB.")
		case errors.Is(errSave, storage.ErrExtensionNotAllowed), errors.Is(errSave, storage.ErrInvalidMIME):
			response.Error(w, http.StatusUnprocessableEntity, "INVALID_FILE_TYPE", errSave.Error(), response.FieldError{Field: field, Message: errSave.Error()})
		default:
			response.Error(w, http.StatusInternalServerError, "STORAGE_ERROR", "Gagal menyimpan berkas.")
		}
		return nil, false
	}
	return saved, true
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	ct := strings.ToLower(r.Header.Get("Content-Type"))
	var input CreateQuestionInput
	var qFile, aFile *storage.SavedFile

	if strings.Contains(ct, "multipart/form-data") {
		r.Body = http.MaxBytesReader(w, r.Body, (h.store.MaxBytes()*2)+2*1024*1024)
		if err := r.ParseMultipartForm(4 << 20); err != nil {
			var maxErr *http.MaxBytesError
			if errors.As(err, &maxErr) {
				response.Error(w, http.StatusRequestEntityTooLarge, "FILE_TOO_LARGE", "Total ukuran berkas terlalu besar (maks 25 MB per berkas).")
				return
			}
			response.Error(w, http.StatusBadRequest, "INVALID_MULTIPART", "Gagal membaca form soal multipart.")
			return
		}
		defer func() {
			if r.MultipartForm != nil {
				_ = r.MultipartForm.RemoveAll()
			}
		}()

		var errs []response.FieldError
		courseID := parseOptFormUUID(r.FormValue("course_id"), "course_id", &errs)
		orgID := parseOptFormUUID(r.FormValue("org_id"), "org_id", &errs)
		taskID := parseOptFormUUID(r.FormValue("task_id"), "task_id", &errs)
		examID := parseOptFormUUID(r.FormValue("exam_id"), "exam_id", &errs)
		if len(errs) > 0 {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data soal tidak valid.", errs...)
			return
		}

		var okFile bool
		qFile, okFile = h.saveOptionalFormFile(w, r, userID, "question_file")
		if !okFile {
			return
		}
		aFile, okFile = h.saveOptionalFormFile(w, r, userID, "answer_file")
		if !okFile {
			if qFile != nil {
				_ = h.store.Remove(qFile.RelativePath)
			}
			return
		}

		qText := r.FormValue("question_text")
		qLink := r.FormValue("question_link")
		aText := r.FormValue("answer_text")
		aLink := r.FormValue("answer_link")
		notes := r.FormValue("notes")
		sourceRef := r.FormValue("source_ref")
		input = CreateQuestionInput{
			CourseID:     courseID,
			OrgID:        orgID,
			TaskID:       taskID,
			ExamID:       examID,
			Title:        r.FormValue("title"),
			QuestionText: &qText,
			QuestionLink: &qLink,
			AnswerText:   &aText,
			AnswerLink:   &aLink,
			Notes:        &notes,
			SourceRef:    &sourceRef,
			Difficulty:   r.FormValue("difficulty"),
			QuestionFile: qFile,
			AnswerFile:   aFile,
		}
	} else {
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
			return
		}
	}

	created, err := h.service.Create(r.Context(), userID, input)
	if err != nil {
		if qFile != nil {
			_ = h.store.Remove(qFile.RelativePath)
		}
		if aFile != nil {
			_ = h.store.Remove(aFile.RelativePath)
		}
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Mohon periksa kembali data soal.", valErr.Fields...)
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menyimpan soal.")
		return
	}

	response.JSON(w, http.StatusCreated, created)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID soal tidak valid.")
		return
	}

	ct := strings.ToLower(r.Header.Get("Content-Type"))
	var req UpdateQuestionRequest
	var qFile, aFile *storage.SavedFile

	if strings.Contains(ct, "multipart/form-data") {
		r.Body = http.MaxBytesReader(w, r.Body, (h.store.MaxBytes()*2)+2*1024*1024)
		if err := r.ParseMultipartForm(4 << 20); err != nil {
			var maxErr *http.MaxBytesError
			if errors.As(err, &maxErr) {
				response.Error(w, http.StatusRequestEntityTooLarge, "FILE_TOO_LARGE", "Total ukuran berkas terlalu besar.")
				return
			}
			response.Error(w, http.StatusBadRequest, "INVALID_MULTIPART", "Gagal membaca form soal multipart.")
			return
		}
		defer func() {
			if r.MultipartForm != nil {
				_ = r.MultipartForm.RemoveAll()
			}
		}()

		setOptStr := func(key string, dst *Optional[string]) {
			if vals, exists := r.MultipartForm.Value[key]; exists && len(vals) > 0 {
				v := vals[0]
				dst.Set = true
				dst.Value = &v
			}
		}
		setOptStr("title", &req.Title)
		setOptStr("question_text", &req.QuestionText)
		setOptStr("question_link", &req.QuestionLink)
		setOptStr("answer_text", &req.AnswerText)
		setOptStr("answer_link", &req.AnswerLink)
		setOptStr("notes", &req.Notes)
		setOptStr("source_ref", &req.SourceRef)
		setOptStr("difficulty", &req.Difficulty)

		if vals, exists := r.MultipartForm.Value["task_id"]; exists && len(vals) > 0 {
			req.TaskID.Set = true
			if strings.TrimSpace(vals[0]) != "" {
				parsed, errP := uuid.Parse(strings.TrimSpace(vals[0]))
				if errP != nil {
					response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Format task_id tidak valid.", response.FieldError{Field: "task_id", Message: "Format UUID tidak valid."})
					return
				}
				req.TaskID.Value = &parsed
			}
		}
		if vals, exists := r.MultipartForm.Value["exam_id"]; exists && len(vals) > 0 {
			req.ExamID.Set = true
			if strings.TrimSpace(vals[0]) != "" {
				parsed, errP := uuid.Parse(strings.TrimSpace(vals[0]))
				if errP != nil {
					response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Format exam_id tidak valid.", response.FieldError{Field: "exam_id", Message: "Format UUID tidak valid."})
					return
				}
				req.ExamID.Value = &parsed
			}
		}

		req.RemoveQuestionFile = r.FormValue("remove_question_file") == "true"
		req.RemoveAnswerFile = r.FormValue("remove_answer_file") == "true"

		var okFile bool
		qFile, okFile = h.saveOptionalFormFile(w, r, userID, "question_file")
		if !okFile {
			return
		}
		aFile, okFile = h.saveOptionalFormFile(w, r, userID, "answer_file")
		if !okFile {
			if qFile != nil {
				_ = h.store.Remove(qFile.RelativePath)
			}
			return
		}
		req.NewQuestionFile = qFile
		req.NewAnswerFile = aFile
	} else {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
			return
		}
	}

	updated, err := h.service.Update(r.Context(), userID, id, req)
	if err != nil {
		if qFile != nil {
			_ = h.store.Remove(qFile.RelativePath)
		}
		if aFile != nil {
			_ = h.store.Remove(aFile.RelativePath)
		}
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Mohon periksa kembali data soal.", valErr.Fields...)
			return
		}
		if errors.Is(err, ErrQuestionNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Soal tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memperbarui soal.")
		return
	}

	response.JSON(w, http.StatusOK, updated)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID soal tidak valid.")
		return
	}

	if err := h.service.Delete(r.Context(), userID, id); err != nil {
		if errors.Is(err, ErrQuestionNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Soal tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menghapus soal.")
		return
	}
	response.JSON(w, http.StatusOK, map[string]bool{"deleted": true})
}

func (h *Handler) LinkTask(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID soal tidak valid.")
		return
	}

	var req LinkTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
		return
	}

	updated, err := h.service.LinkToTask(r.Context(), userID, id, req.TaskID)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data tugas tidak valid.", valErr.Fields...)
			return
		}
		if errors.Is(err, ErrQuestionNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Soal tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menautkan soal ke tugas.")
		return
	}
	response.JSON(w, http.StatusOK, updated)
}

func (h *Handler) StreamSideFile(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID soal tidak valid.")
		return
	}
	side := chi.URLParam(r, "side")

	relPath, origName, mimeType, err := h.service.GetSideFileInfo(r.Context(), userID, id, side)
	if err != nil {
		if errors.Is(err, ErrInvalidSide) {
			response.Error(w, http.StatusBadRequest, "INVALID_SIDE", "Parameter side harus question atau answer.")
			return
		}
		if errors.Is(err, ErrQuestionNotFound) || errors.Is(err, ErrFileMissing) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Berkas soal/jawaban tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memuat berkas.")
		return
	}

	disposition := r.URL.Query().Get("disposition")
	if err := h.store.ServeFile(w, r, relPath, origName, mimeType, disposition); err != nil {
		response.Error(w, http.StatusNotFound, "FILE_NOT_FOUND", "Berkas fisik tidak ditemukan di penyimpanan.")
		return
	}
}

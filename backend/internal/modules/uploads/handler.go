package uploads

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

	items, meta, err := h.service.List(r.Context(), userID, ListUploadsFilter{
		Page:     page,
		PerPage:  perPage,
		CourseID: q.Get("course_id"),
		OrgID:    q.Get("org_id"),
		TaskID:   q.Get("task_id"),
		ExamID:   q.Get("exam_id"),
		Scope:    q.Get("scope"),
		Search:   q.Get("search"),
	})
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Parameter pencarian tidak valid.", valErr.Fields...)
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memuat daftar unggahan.")
		return
	}
	response.JSONWithMeta(w, http.StatusOK, items, &meta)
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	ct := strings.ToLower(r.Header.Get("Content-Type"))
	var input CreateUploadInput
	var savedFile *storage.SavedFile

	if strings.Contains(ct, "multipart/form-data") {
		r.Body = http.MaxBytesReader(w, r.Body, h.store.MaxBytes()+2*1024*1024)
		if err := r.ParseMultipartForm(4 << 20); err != nil {
			var maxBytesErr *http.MaxBytesError
			if errors.As(err, &maxBytesErr) {
				response.Error(w, http.StatusRequestEntityTooLarge, "FILE_TOO_LARGE", "Ukuran berkas melebihi batas maksimal 25 MB.")
				return
			}
			response.Error(w, http.StatusBadRequest, "INVALID_MULTIPART", "Gagal membaca data unggahan multipart.")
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

		var extraLinks []ExtraLinkDTO
		if rawLinks := strings.TrimSpace(r.FormValue("extra_links")); rawLinks != "" {
			if err := json.Unmarshal([]byte(rawLinks), &extraLinks); err != nil {
				errs = append(errs, response.FieldError{Field: "extra_links", Message: "Format JSON tautan tambahan tidak valid."})
			}
		}

		if len(errs) > 0 {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data unggahan tidak valid.", errs...)
			return
		}

		file, header, errFile := r.FormFile("file")
		if errFile != nil && !errors.Is(errFile, http.ErrMissingFile) {
			response.Error(w, http.StatusBadRequest, "INVALID_FILE", "Gagal membaca berkas yang diunggah.")
			return
		}
		if errFile == nil && file != nil {
			defer file.Close()
			saved, errSave := h.store.SaveMultipartFile(userID, file, header)
			if errSave != nil {
				switch {
				case errors.Is(errSave, storage.ErrFileTooLarge):
					response.Error(w, http.StatusRequestEntityTooLarge, "FILE_TOO_LARGE", "Ukuran berkas melebihi batas maksimal 25 MB.")
				case errors.Is(errSave, storage.ErrExtensionNotAllowed), errors.Is(errSave, storage.ErrInvalidMIME):
					response.Error(w, http.StatusUnprocessableEntity, "INVALID_FILE_TYPE", errSave.Error(), response.FieldError{Field: "file", Message: errSave.Error()})
				default:
					response.Error(w, http.StatusInternalServerError, "STORAGE_ERROR", "Gagal menyimpan berkas.")
				}
				return
			}
			savedFile = saved
		}

		linkVal := r.FormValue("link_url")
		notesVal := r.FormValue("notes")
		input = CreateUploadInput{
			CourseID:   courseID,
			OrgID:      orgID,
			TaskID:     taskID,
			ExamID:     examID,
			UploadType: r.FormValue("upload_type"),
			Title:      r.FormValue("title"),
			LinkURL:    &linkVal,
			Notes:      &notesVal,
			ExtraLinks: extraLinks,
			SavedFile:  savedFile,
		}
	} else {
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
			return
		}
	}

	created, err := h.service.Create(r.Context(), userID, input)
	if err != nil {
		if savedFile != nil {
			_ = h.store.Remove(savedFile.RelativePath)
		}
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Mohon periksa kembali data materi atau berkas.", valErr.Fields...)
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menyimpan materi.")
		return
	}

	response.JSON(w, http.StatusCreated, created)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID materi tidak valid.")
		return
	}

	item, err := h.service.Get(r.Context(), userID, id)
	if err != nil {
		if errors.Is(err, ErrUploadNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Materi tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memuat detail materi.")
		return
	}
	response.JSON(w, http.StatusOK, item)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID materi tidak valid.")
		return
	}

	var req UpdateUploadRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
		return
	}

	updated, err := h.service.Update(r.Context(), userID, id, req)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Mohon periksa kembali data materi.", valErr.Fields...)
			return
		}
		if errors.Is(err, ErrUploadNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Materi tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memperbarui materi.")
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
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID materi tidak valid.")
		return
	}

	if err := h.service.Delete(r.Context(), userID, id); err != nil {
		if errors.Is(err, ErrUploadNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Materi tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menghapus materi.")
		return
	}
	response.JSON(w, http.StatusOK, map[string]bool{"deleted": true})
}

func (h *Handler) Stream(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID materi tidak valid.")
		return
	}

	relPath, origName, mimeType, err := h.service.GetStreamInfo(r.Context(), userID, id)
	if err != nil {
		if errors.Is(err, ErrUploadNotFound) || errors.Is(err, ErrFileMissing) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Berkas materi tidak ditemukan.")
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

func (h *Handler) LinkTask(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID materi tidak valid.")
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
		if errors.Is(err, ErrUploadNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Materi tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menautkan materi ke tugas.")
		return
	}
	response.JSON(w, http.StatusOK, updated)
}

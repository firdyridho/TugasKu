package courses

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/firdyridho/pleriva/backend/internal/shared/middleware"
	"github.com/firdyridho/pleriva/backend/internal/shared/response"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	q := r.URL.Query()
	includeArchived := q.Get("archived") == "all" || q.Get("archived") == "true"
	search := q.Get("search")

	items, err := h.service.List(r.Context(), userID, includeArchived, search)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memuat daftar mata kuliah.")
		return
	}
	response.JSON(w, http.StatusOK, items)
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	var req CreateCourseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
		return
	}

	created, err := h.service.Create(r.Context(), userID, req)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Mohon periksa kembali data mata kuliah.", valErr.Fields...)
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal membuat mata kuliah.")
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
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID mata kuliah tidak valid.")
		return
	}

	detail, err := h.service.GetDetail(r.Context(), userID, id)
	if err != nil {
		if errors.Is(err, ErrCourseNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Mata kuliah tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memuat detail mata kuliah.")
		return
	}
	response.JSON(w, http.StatusOK, detail)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID mata kuliah tidak valid.")
		return
	}

	var req UpdateCourseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
		return
	}

	updated, err := h.service.Update(r.Context(), userID, id, req)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Mohon periksa kembali data mata kuliah.", valErr.Fields...)
			return
		}
		if errors.Is(err, ErrCourseNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Mata kuliah tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memperbarui mata kuliah.")
		return
	}
	response.JSON(w, http.StatusOK, updated)
}

func (h *Handler) Archive(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID mata kuliah tidak valid.")
		return
	}

	var req ArchiveCourseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
		return
	}

	updated, err := h.service.Archive(r.Context(), userID, id, req.Archived)
	if err != nil {
		if errors.Is(err, ErrCourseNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Mata kuliah tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal mengubah status arsip mata kuliah.")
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
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID mata kuliah tidak valid.")
		return
	}

	if err := h.service.Delete(r.Context(), userID, id); err != nil {
		if errors.Is(err, ErrCourseNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Mata kuliah tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menghapus mata kuliah.")
		return
	}
	response.JSON(w, http.StatusOK, map[string]bool{"deleted": true})
}

func (h *Handler) UpsertExam(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	courseID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID mata kuliah tidak valid.")
		return
	}
	examType := chi.URLParam(r, "exam_type")

	var req UpsertExamRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
		return
	}

	exam, err := h.service.UpsertExam(r.Context(), userID, courseID, examType, req)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data ujian tidak valid.", valErr.Fields...)
			return
		}
		if errors.Is(err, ErrCourseNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Mata kuliah tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menyimpan data ujian.")
		return
	}
	response.JSON(w, http.StatusOK, exam)
}

func (h *Handler) LinkExamItems(w http.ResponseWriter, r *http.Request) {
	h.handleExamLinks(w, r, true)
}

func (h *Handler) UnlinkExamItems(w http.ResponseWriter, r *http.Request) {
	h.handleExamLinks(w, r, false)
}

func (h *Handler) handleExamLinks(w http.ResponseWriter, r *http.Request, link bool) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	examID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID ujian tidak valid.")
		return
	}

	var req ExamLinksRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
		return
	}

	res, err := h.service.ModifyExamLinks(r.Context(), userID, examID, link, req)
	if err != nil {
		if errors.Is(err, ErrExamNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Ujian tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memperbarui isi paket ujian.")
		return
	}
	response.JSON(w, http.StatusOK, res)
}

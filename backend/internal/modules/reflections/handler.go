package reflections

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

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

func (h *Handler) ListTemplates(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	q := r.URL.Query()
	includeArchived := q.Get("include_archived") == "true" || q.Get("archived") == "true" || q.Get("archived") == "all"

	items, err := h.service.ListTemplates(r.Context(), userID, includeArchived)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memuat daftar template refleksi.")
		return
	}
	response.JSON(w, http.StatusOK, items)
}

func (h *Handler) CreateTemplate(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	var req CreateTemplateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
		return
	}

	created, err := h.service.CreateTemplate(r.Context(), userID, req)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Mohon periksa kembali data template refleksi.", valErr.Fields...)
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal membuat template refleksi.")
		return
	}
	response.JSON(w, http.StatusCreated, created)
}

func (h *Handler) UpdateTemplate(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID template tidak valid.")
		return
	}

	var req UpdateTemplateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
		return
	}

	updated, err := h.service.UpdateTemplate(r.Context(), userID, id, req)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data template refleksi tidak valid.", valErr.Fields...)
			return
		}
		if errors.Is(err, ErrSystemTemplateImmutable) {
			response.Error(w, http.StatusForbidden, "FORBIDDEN", "Template bawaan sistem bersifat baca-saja dan tidak dapat diubah.")
			return
		}
		if errors.Is(err, ErrTemplateNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Template refleksi tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memperbarui template refleksi.")
		return
	}
	response.JSON(w, http.StatusOK, updated)
}

func (h *Handler) ArchiveTemplate(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID template tidak valid.")
		return
	}

	var req ArchiveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
		return
	}

	updated, err := h.service.ArchiveTemplate(r.Context(), userID, id, req.Archived)
	if err != nil {
		if errors.Is(err, ErrSystemTemplateImmutable) {
			response.Error(w, http.StatusForbidden, "FORBIDDEN", "Template bawaan sistem tidak dapat diarsipkan.")
			return
		}
		if errors.Is(err, ErrTemplateNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Template refleksi tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal mengarsipkan template refleksi.")
		return
	}
	response.JSON(w, http.StatusOK, updated)
}

func (h *Handler) DeleteTemplate(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID template tidak valid.")
		return
	}

	if err := h.service.DeleteTemplate(r.Context(), userID, id); err != nil {
		if errors.Is(err, ErrSystemTemplateImmutable) {
			response.Error(w, http.StatusForbidden, "FORBIDDEN", "Template bawaan sistem tidak dapat dihapus.")
			return
		}
		if errors.Is(err, ErrTemplateNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Template refleksi tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menghapus template refleksi.")
		return
	}
	response.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) ListEntries(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	q := r.URL.Query()
	page, _ := strconv.ParseInt(q.Get("page"), 10, 64)
	perPage, _ := strconv.ParseInt(q.Get("per_page"), 10, 64)

	filter := ListEntriesFilter{
		Page:         page,
		PerPage:      perPage,
		ArchivedMode: q.Get("archived"),
		TemplateID:   q.Get("template_id"),
		PeriodType:   q.Get("period_type"),
		StartDate:    q.Get("start_date"),
		EndDate:      q.Get("end_date"),
		Query:        q.Get("q"),
	}

	items, meta, err := h.service.ListEntries(r.Context(), userID, filter)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Parameter pencarian refleksi tidak valid.", valErr.Fields...)
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memuat daftar refleksi.")
		return
	}
	response.JSONWithMeta(w, http.StatusOK, items, &meta)
}

func (h *Handler) CreateEntry(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	var req CreateEntryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
		return
	}

	created, err := h.service.CreateEntry(r.Context(), userID, req)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Mohon lengkapi judul dan tanggal refleksi.", valErr.Fields...)
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal membuat catatan refleksi.")
		return
	}
	response.JSON(w, http.StatusCreated, created)
}

func (h *Handler) GetEntry(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID refleksi tidak valid.")
		return
	}

	entry, err := h.service.GetEntry(r.Context(), userID, id)
	if err != nil {
		if errors.Is(err, ErrEntryNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Catatan refleksi tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memuat catatan refleksi.")
		return
	}
	response.JSON(w, http.StatusOK, entry)
}

func (h *Handler) UpdateEntry(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID refleksi tidak valid.")
		return
	}

	var req UpdateEntryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
		return
	}

	updated, err := h.service.UpdateEntry(r.Context(), userID, id, req)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Perubahan refleksi tidak valid.", valErr.Fields...)
			return
		}
		if errors.Is(err, ErrEntryNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Catatan refleksi tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menyimpan catatan refleksi.")
		return
	}
	response.JSON(w, http.StatusOK, updated)
}

func (h *Handler) ArchiveEntry(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID refleksi tidak valid.")
		return
	}

	var req ArchiveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
		return
	}

	updated, err := h.service.ArchiveEntry(r.Context(), userID, id, req.Archived)
	if err != nil {
		if errors.Is(err, ErrEntryNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Catatan refleksi tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal mengarsipkan catatan refleksi.")
		return
	}
	response.JSON(w, http.StatusOK, updated)
}

func (h *Handler) DeleteEntry(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID refleksi tidak valid.")
		return
	}

	if err := h.service.DeleteEntry(r.Context(), userID, id); err != nil {
		if errors.Is(err, ErrEntryNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Catatan refleksi tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menghapus catatan refleksi.")
		return
	}
	response.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

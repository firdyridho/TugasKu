package notes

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

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	q := r.URL.Query()
	page, _ := strconv.ParseInt(q.Get("page"), 10, 64)
	perPage, _ := strconv.ParseInt(q.Get("per_page"), 10, 64)

	filter := ListNotesFilter{
		Page:         page,
		PerPage:      perPage,
		ArchivedMode: q.Get("archived"),
		CategoryID:   q.Get("category_id"),
		Pinned:       q.Get("pinned"),
		Query:        q.Get("q"),
	}

	items, meta, err := h.service.List(r.Context(), userID, filter)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Parameter pencarian catatan tidak valid.", valErr.Fields...)
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memuat daftar catatan.")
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

	var req CreateNoteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
		return
	}

	created, err := h.service.Create(r.Context(), userID, req)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Mohon lengkapi judul catatan.", valErr.Fields...)
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal membuat catatan.")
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
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID catatan tidak valid.")
		return
	}

	note, err := h.service.Get(r.Context(), userID, id)
	if err != nil {
		if errors.Is(err, ErrNoteNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Catatan tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memuat catatan.")
		return
	}
	response.JSON(w, http.StatusOK, note)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID catatan tidak valid.")
		return
	}

	var req UpdateNoteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
		return
	}

	updated, err := h.service.Update(r.Context(), userID, id, req)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Perubahan catatan tidak valid.", valErr.Fields...)
			return
		}
		if errors.Is(err, ErrNoteNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Catatan tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menyimpan catatan.")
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
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID catatan tidak valid.")
		return
	}

	var req ArchiveNoteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
		return
	}

	updated, err := h.service.Archive(r.Context(), userID, id, req.Archived)
	if err != nil {
		if errors.Is(err, ErrNoteNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Catatan tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal mengarsipkan catatan.")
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
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID catatan tidak valid.")
		return
	}

	if err := h.service.Delete(r.Context(), userID, id); err != nil {
		if errors.Is(err, ErrNoteNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Catatan tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menghapus catatan.")
		return
	}
	response.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

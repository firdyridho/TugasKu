package habits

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

	items, err := h.service.List(r.Context(), userID, includeArchived, q.Get("search"))
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memuat daftar kebiasaan.")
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

	var req CreateHabitRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
		return
	}

	created, err := h.service.Create(r.Context(), userID, req)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Mohon periksa kembali data kebiasaan.", valErr.Fields...)
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal membuat kebiasaan.")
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
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID kebiasaan tidak valid.")
		return
	}

	detail, err := h.service.GetDetail(r.Context(), userID, id)
	if err != nil {
		if errors.Is(err, ErrHabitNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Kebiasaan tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memuat detail kebiasaan.")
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
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID kebiasaan tidak valid.")
		return
	}

	var req UpdateHabitRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
		return
	}

	updated, err := h.service.Update(r.Context(), userID, id, req)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data kebiasaan tidak valid.", valErr.Fields...)
			return
		}
		if errors.Is(err, ErrHabitNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Kebiasaan tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memperbarui kebiasaan.")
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
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID kebiasaan tidak valid.")
		return
	}

	var req ArchiveHabitRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
		return
	}

	updated, err := h.service.Archive(r.Context(), userID, id, req.Archived)
	if err != nil {
		if errors.Is(err, ErrHabitNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Kebiasaan tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal mengarsipkan kebiasaan.")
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
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID kebiasaan tidak valid.")
		return
	}

	if err := h.service.Delete(r.Context(), userID, id); err != nil {
		if errors.Is(err, ErrHabitNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Kebiasaan tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menghapus kebiasaan.")
		return
	}
	response.JSON(w, http.StatusOK, map[string]bool{"deleted": true})
}

func (h *Handler) CreateLog(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	habitID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID kebiasaan tidak valid.")
		return
	}

	var req CreateHabitLogRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
		return
	}

	created, err := h.service.CreateLog(r.Context(), userID, habitID, req)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Catatan log kebiasaan tidak valid.", valErr.Fields...)
			return
		}
		if errors.Is(err, ErrHabitNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Kebiasaan tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal mencatat log kebiasaan.")
		return
	}
	response.JSON(w, http.StatusCreated, created)
}

func (h *Handler) DeleteLog(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	logID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID log kebiasaan tidak valid.")
		return
	}

	if err := h.service.DeleteLog(r.Context(), userID, logID); err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", valErr.Fields[0].Message, valErr.Fields...)
			return
		}
		if errors.Is(err, ErrLogNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Log kebiasaan tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menghapus log kebiasaan.")
		return
	}
	response.JSON(w, http.StatusOK, map[string]bool{"deleted": true})
}

func (h *Handler) UpsertException(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	habitID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID kebiasaan tidak valid.")
		return
	}

	var req CreateHabitExceptionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
		return
	}

	saved, err := h.service.UpsertException(r.Context(), userID, habitID, req)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data pengecualian tidak valid.", valErr.Fields...)
			return
		}
		if errors.Is(err, ErrHabitNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Kebiasaan tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menyimpan pengecualian jadwal.")
		return
	}
	response.JSON(w, http.StatusOK, saved)
}

func (h *Handler) DeleteException(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	exID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID pengecualian tidak valid.")
		return
	}

	if err := h.service.DeleteException(r.Context(), userID, exID); err != nil {
		if errors.Is(err, ErrExceptionNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Pengecualian jadwal tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menghapus pengecualian jadwal.")
		return
	}
	response.JSON(w, http.StatusOK, map[string]bool{"deleted": true})
}

func (h *Handler) SetDailyStatus(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	habitID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID kebiasaan tidak valid.")
		return
	}

	var req SetHabitDailyStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
		return
	}

	res, err := h.service.SetDailyStatus(r.Context(), userID, habitID, req)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", valErr.Fields[0].Message, valErr.Fields...)
			return
		}
		if errors.Is(err, ErrHabitNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Kebiasaan tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memperbarui status kebiasaan.")
		return
	}
	response.JSON(w, http.StatusOK, res)
}

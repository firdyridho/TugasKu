package recurrence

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

func (h *Handler) UpdateRule(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	ruleID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID aturan pengulangan tidak valid.")
		return
	}

	var req RuleInput
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
		return
	}

	updated, err := h.service.UpdateRule(r.Context(), userID, ruleID, req)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Aturan pengulangan tidak valid.", valErr.Fields...)
			return
		}
		if errors.Is(err, ErrRuleNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Aturan pengulangan tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memperbarui aturan pengulangan.")
		return
	}
	response.JSON(w, http.StatusOK, updated)
}

func (h *Handler) DeleteRule(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	ruleID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID aturan pengulangan tidak valid.")
		return
	}

	if err := h.service.DeleteRule(r.Context(), userID, ruleID); err != nil {
		if errors.Is(err, ErrRuleNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Aturan pengulangan tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menghentikan aturan pengulangan.")
		return
	}
	response.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) HandleOccurrenceAction(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	ruleID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID aturan pengulangan tidak valid.")
		return
	}
	dateStr := chi.URLParam(r, "date")

	var req OccurrenceActionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
		return
	}

	res, err := h.service.HandleOccurrenceAction(r.Context(), userID, ruleID, dateStr, req)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Parameter aksi kejadian berulang tidak valid.", valErr.Fields...)
			return
		}
		if errors.Is(err, ErrRuleNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Aturan pengulangan tidak ditemukan.")
			return
		}
		if errors.Is(err, ErrParentMissing) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Entitas induk tidak memiliki tanggal dasar untuk pengulangan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memproses aksi pengulangan.")
		return
	}
	response.JSON(w, http.StatusOK, res)
}

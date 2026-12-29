package ai

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/firdyridho/pleriva/backend/internal/shared/middleware"
	"github.com/firdyridho/pleriva/backend/internal/shared/response"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Chat(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi tidak ditemukan.")
		return
	}

	var req ChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format JSON tidak valid.")
		return
	}

	res, err := h.service.Chat(r.Context(), userID, req)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Input pesan AI tidak valid.", valErr.Fields...)
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memproses permintaan Pleriva AI.")
		return
	}
	response.JSON(w, http.StatusOK, res)
}

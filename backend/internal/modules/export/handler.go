package export

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/firdyridho/pleriva/backend/internal/shared/middleware"
	"github.com/firdyridho/pleriva/backend/internal/shared/response"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Summary(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi tidak ditemukan.")
		return
	}

	summary, err := h.service.GetSummary(r.Context(), userID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menghitung ringkasan ekspor.")
		return
	}
	response.JSON(w, http.StatusOK, summary)
}

func (h *Handler) DownloadCSV(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi tidak ditemukan.")
		return
	}

	scope := strings.TrimSpace(r.URL.Query().Get("scope"))
	if scope == "" {
		scope = ScopeAll
	}

	payload, filename, err := h.service.ExportCSV(r.Context(), userID, scope)
	if err != nil {
		if errors.Is(err, ErrInvalidScope) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Nilai scope ekspor tidak valid.", response.FieldError{
				Field:   "scope",
				Message: "Gunakan salah satu: all, tasks, courses, course_tasks, org_tasks, org_agendas, weekly_routines, habits.",
			})
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal mengekspor data CSV.")
		return
	}

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(payload)
}

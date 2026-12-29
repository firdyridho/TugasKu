package calendar

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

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

func parseMultiQueryParam(r *http.Request, names ...string) []string {
	var out []string
	q := r.URL.Query()
	for _, name := range names {
		for _, raw := range q[name] {
			for _, part := range strings.Split(raw, ",") {
				trimmed := strings.TrimSpace(part)
				if trimmed != "" {
					out = append(out, trimmed)
				}
			}
		}
	}
	return out
}

func (h *Handler) GetCalendar(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi tidak ditemukan.")
		return
	}

	startStr := r.URL.Query().Get("start")
	endStr := r.URL.Query().Get("end")

	filter := CalendarFilters{
		CategoryIDs:   parseMultiQueryParam(r, "category_id", "category_ids"),
		SourceTypes:   parseMultiQueryParam(r, "source_type", "source_types"),
		ActivityTypes: parseMultiQueryParam(r, "activity_type", "activity_types"),
		Statuses:      parseMultiQueryParam(r, "status", "statuses"),
	}

	items, err := h.service.Aggregate(r.Context(), userID, startStr, endStr, filter)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Rentang tanggal kalender tidak valid.", valErr.Fields...)
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memuat kalender.")
		return
	}
	response.JSON(w, http.StatusOK, items)
}

func (h *Handler) GetPreferences(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi tidak ditemukan.")
		return
	}

	prefs, err := h.service.GetPreferences(r.Context(), userID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memuat preferensi kalender.")
		return
	}
	response.JSON(w, http.StatusOK, prefs)
}

func (h *Handler) UpdatePreferences(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi tidak ditemukan.")
		return
	}

	var req UpdateCalendarPreferencesRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format JSON tidak valid.")
		return
	}

	prefs, err := h.service.UpdatePreferences(r.Context(), userID, req)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Preferensi kalender tidak valid.", valErr.Fields...)
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menyimpan preferensi kalender.")
		return
	}
	response.JSON(w, http.StatusOK, prefs)
}

func (h *Handler) ListPersonalEvents(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi tidak ditemukan.")
		return
	}

	events, err := h.service.ListPersonalEvents(r.Context(), userID, r.URL.Query().Get("start"), r.URL.Query().Get("end"))
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memuat acara pribadi.")
		return
	}
	response.JSON(w, http.StatusOK, events)
}

func (h *Handler) CreatePersonalEvent(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi tidak ditemukan.")
		return
	}

	var req CreatePersonalEventRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format JSON tidak valid.")
		return
	}

	ev, err := h.service.CreatePersonalEvent(r.Context(), userID, req)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data acara pribadi tidak valid.", valErr.Fields...)
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal membuat acara pribadi.")
		return
	}
	response.JSON(w, http.StatusCreated, ev)
}

func (h *Handler) UpdatePersonalEvent(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi tidak ditemukan.")
		return
	}

	eventID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID acara tidak valid.")
		return
	}

	var req UpdatePersonalEventRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format JSON tidak valid.")
		return
	}

	ev, err := h.service.UpdatePersonalEvent(r.Context(), userID, eventID, req)
	if err != nil {
		if errors.Is(err, ErrPersonalEventNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Acara pribadi tidak ditemukan.")
			return
		}
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Pembaruan acara tidak valid.", valErr.Fields...)
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memperbarui acara pribadi.")
		return
	}
	response.JSON(w, http.StatusOK, ev)
}

func (h *Handler) DeletePersonalEvent(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi tidak ditemukan.")
		return
	}

	eventID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID acara tidak valid.")
		return
	}

	if err := h.service.DeletePersonalEvent(r.Context(), userID, eventID); err != nil {
		if errors.Is(err, ErrPersonalEventNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Acara pribadi tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menghapus acara pribadi.")
		return
	}
	response.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

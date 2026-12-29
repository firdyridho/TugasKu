package monthly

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

func parseYearMonthParams(r *http.Request) (int, int, error) {
	y, errY := strconv.Atoi(chi.URLParam(r, "year"))
	m, errM := strconv.Atoi(chi.URLParam(r, "month"))
	if errY != nil || errM != nil {
		return 0, 0, errors.New("invalid year or month")
	}
	return y, m, nil
}

func (h *Handler) GetPlan(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}
	year, month, err := parseYearMonthParams(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_PERIOD", "Format tahun dan bulan tidak valid.")
		return
	}
	plan, err := h.service.GetPlan(r.Context(), userID, year, month)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Periode bulan tidak valid.", valErr.Fields...)
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memuat rencana bulanan.")
		return
	}
	response.JSON(w, http.StatusOK, plan)
}

func (h *Handler) UpdatePlan(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}
	year, month, err := parseYearMonthParams(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_PERIOD", "Format tahun dan bulan tidak valid.")
		return
	}
	var req UpdateMonthlyPlanRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
		return
	}
	plan, err := h.service.UpdatePlan(r.Context(), userID, year, month, req)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Periode bulan tidak valid.", valErr.Fields...)
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menyimpan fokus bulanan.")
		return
	}
	response.JSON(w, http.StatusOK, plan)
}

func (h *Handler) ListSections(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}
	year, month, err := parseYearMonthParams(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_PERIOD", "Format tahun dan bulan tidak valid.")
		return
	}
	items, err := h.service.ListSections(r.Context(), userID, year, month)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Periode bulan tidak valid.", valErr.Fields...)
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memuat bagian rencana.")
		return
	}
	response.JSON(w, http.StatusOK, items)
}

func (h *Handler) CreateSection(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}
	year, month, err := parseYearMonthParams(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_PERIOD", "Format tahun dan bulan tidak valid.")
		return
	}
	var req CreateSectionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
		return
	}
	created, err := h.service.CreateSection(r.Context(), userID, year, month, req)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data bagian tidak valid.", valErr.Fields...)
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal membuat bagian rencana.")
		return
	}
	response.JSON(w, http.StatusCreated, created)
}

func (h *Handler) UpdateSection(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID bagian tidak valid.")
		return
	}
	var req UpdateSectionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
		return
	}
	updated, err := h.service.UpdateSection(r.Context(), userID, id, req)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data bagian tidak valid.", valErr.Fields...)
			return
		}
		if errors.Is(err, ErrSectionNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Bagian rencana tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memperbarui bagian rencana.")
		return
	}
	response.JSON(w, http.StatusOK, updated)
}

func (h *Handler) DeleteSection(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID bagian tidak valid.")
		return
	}
	if err := h.service.DeleteSection(r.Context(), userID, id); err != nil {
		if errors.Is(err, ErrSectionNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Bagian rencana tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menghapus bagian rencana.")
		return
	}
	response.JSON(w, http.StatusOK, map[string]bool{"deleted": true})
}

func (h *Handler) CreateGoal(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}
	year, month, err := parseYearMonthParams(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_PERIOD", "Format tahun dan bulan tidak valid.")
		return
	}
	var req CreateMonthlyGoalRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
		return
	}
	created, err := h.service.CreateGoal(r.Context(), userID, year, month, req)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data target bulanan tidak valid.", valErr.Fields...)
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menambahkan target bulanan.")
		return
	}
	response.JSON(w, http.StatusCreated, created)
}

func (h *Handler) UpdateGoal(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID target bulanan tidak valid.")
		return
	}
	var req UpdateMonthlyGoalRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
		return
	}
	updated, err := h.service.UpdateGoal(r.Context(), userID, id, req)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data target bulanan tidak valid.", valErr.Fields...)
			return
		}
		if errors.Is(err, ErrGoalNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Target bulanan tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memperbarui target bulanan.")
		return
	}
	response.JSON(w, http.StatusOK, updated)
}

func (h *Handler) DeleteGoal(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID target bulanan tidak valid.")
		return
	}
	if err := h.service.DeleteGoal(r.Context(), userID, id); err != nil {
		if errors.Is(err, ErrGoalNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Target bulanan tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menghapus target bulanan.")
		return
	}
	response.JSON(w, http.StatusOK, map[string]bool{"deleted": true})
}

func (h *Handler) CarryForward(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID target bulanan tidak valid.")
		return
	}
	var req CarryForwardRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
		return
	}
	carried, err := h.service.CarryForward(r.Context(), userID, id, req)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", valErr.Fields[0].Message, valErr.Fields...)
			return
		}
		if errors.Is(err, ErrGoalNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Target bulanan asal tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal melakukan Carry Forward target bulanan.")
		return
	}
	response.JSON(w, http.StatusCreated, carried)
}

func (h *Handler) CreateChecklist(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}
	goalID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID target bulanan tidak valid.")
		return
	}
	var req CreateChecklistRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
		return
	}
	created, err := h.service.CreateChecklist(r.Context(), userID, goalID, req)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", valErr.Fields[0].Message, valErr.Fields...)
			return
		}
		if errors.Is(err, ErrGoalNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Target bulanan tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menambahkan item checklist.")
		return
	}
	response.JSON(w, http.StatusCreated, created)
}

func (h *Handler) UpdateChecklist(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID item checklist tidak valid.")
		return
	}
	var req UpdateChecklistRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
		return
	}
	updated, err := h.service.UpdateChecklist(r.Context(), userID, id, req)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", valErr.Fields[0].Message, valErr.Fields...)
			return
		}
		if errors.Is(err, ErrChecklistNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Item checklist tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memperbarui item checklist.")
		return
	}
	response.JSON(w, http.StatusOK, updated)
}

func (h *Handler) DeleteChecklist(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID item checklist tidak valid.")
		return
	}
	if err := h.service.DeleteChecklist(r.Context(), userID, id); err != nil {
		if errors.Is(err, ErrChecklistNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Item checklist tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menghapus item checklist.")
		return
	}
	response.JSON(w, http.StatusOK, map[string]bool{"deleted": true})
}

func (h *Handler) ConvertChecklistToTask(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID item checklist tidak valid.")
		return
	}
	res, err := h.service.ConvertChecklistToTask(r.Context(), userID, id)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", valErr.Fields[0].Message, valErr.Fields...)
			return
		}
		if errors.Is(err, ErrChecklistNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Item checklist tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal mengonversi item checklist ke tugas.")
		return
	}
	response.JSON(w, http.StatusCreated, res)
}

func (h *Handler) LinkChecklistToTask(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID item checklist tidak valid.")
		return
	}
	var req LinkTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
		return
	}
	updated, err := h.service.LinkChecklistToTask(r.Context(), userID, id, req.TaskID)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", valErr.Fields[0].Message, valErr.Fields...)
			return
		}
		if errors.Is(err, ErrChecklistNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Item checklist tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menautkan item checklist ke tugas.")
		return
	}
	response.JSON(w, http.StatusOK, updated)
}

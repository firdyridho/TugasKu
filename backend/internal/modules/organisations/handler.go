package organisations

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
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memuat daftar organisasi.")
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

	var req CreateOrganisationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
		return
	}

	created, err := h.service.Create(r.Context(), userID, req)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Mohon periksa kembali data organisasi.", valErr.Fields...)
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal membuat organisasi.")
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
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID organisasi tidak valid.")
		return
	}

	org, err := h.service.Get(r.Context(), userID, id)
	if err != nil {
		if errors.Is(err, ErrOrgNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Organisasi tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memuat detail organisasi.")
		return
	}
	response.JSON(w, http.StatusOK, org)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID organisasi tidak valid.")
		return
	}

	var req UpdateOrganisationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
		return
	}

	updated, err := h.service.Update(r.Context(), userID, id, req)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Mohon periksa kembali data organisasi.", valErr.Fields...)
			return
		}
		if errors.Is(err, ErrOrgNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Organisasi tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memperbarui organisasi.")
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
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID organisasi tidak valid.")
		return
	}

	var req ArchiveOrganisationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
		return
	}

	updated, err := h.service.Archive(r.Context(), userID, id, req.Archived)
	if err != nil {
		if errors.Is(err, ErrOrgNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Organisasi tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal mengarsipkan organisasi.")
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
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID organisasi tidak valid.")
		return
	}

	if err := h.service.Delete(r.Context(), userID, id); err != nil {
		if errors.Is(err, ErrOrgNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Organisasi tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menghapus organisasi.")
		return
	}
	response.JSON(w, http.StatusOK, map[string]bool{"deleted": true})
}

func (h *Handler) ListAgendas(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	orgID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID organisasi tidak valid.")
		return
	}

	q := r.URL.Query()
	items, err := h.service.ListAgendas(r.Context(), userID, orgID, q.Get("agenda_type"), q.Get("status"))
	if err != nil {
		if errors.Is(err, ErrOrgNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Organisasi tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memuat agenda organisasi.")
		return
	}
	response.JSON(w, http.StatusOK, items)
}

func (h *Handler) CreateAgenda(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	orgID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID organisasi tidak valid.")
		return
	}

	var req CreateOrgAgendaRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
		return
	}

	created, err := h.service.CreateAgenda(r.Context(), userID, orgID, req)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Mohon periksa kembali data agenda.", valErr.Fields...)
			return
		}
		if errors.Is(err, ErrOrgNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Organisasi tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menambahkan agenda.")
		return
	}
	response.JSON(w, http.StatusCreated, created)
}

func (h *Handler) UpdateAgenda(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	agendaID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID agenda tidak valid.")
		return
	}

	var req UpdateOrgAgendaRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
		return
	}

	updated, err := h.service.UpdateAgenda(r.Context(), userID, agendaID, req)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data agenda tidak valid.", valErr.Fields...)
			return
		}
		if errors.Is(err, ErrAgendaNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Agenda tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memperbarui agenda.")
		return
	}
	response.JSON(w, http.StatusOK, updated)
}

func (h *Handler) DeleteAgenda(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	agendaID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID agenda tidak valid.")
		return
	}

	if err := h.service.DeleteAgenda(r.Context(), userID, agendaID); err != nil {
		if errors.Is(err, ErrAgendaNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Agenda tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menghapus agenda.")
		return
	}
	response.JSON(w, http.StatusOK, map[string]bool{"deleted": true})
}

func (h *Handler) ListMaterials(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	orgID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID organisasi tidak valid.")
		return
	}

	q := r.URL.Query()
	items, err := h.service.ListMaterials(r.Context(), userID, orgID, q.Get("material_type"), q.Get("search"))
	if err != nil {
		if errors.Is(err, ErrOrgNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Organisasi tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memuat materi & notulensi.")
		return
	}
	response.JSON(w, http.StatusOK, items)
}

func (h *Handler) CreateMaterial(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	orgID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID organisasi tidak valid.")
		return
	}

	var req CreateOrgMaterialRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
		return
	}

	created, err := h.service.CreateMaterial(r.Context(), userID, orgID, req)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data materi tidak valid.", valErr.Fields...)
			return
		}
		if errors.Is(err, ErrOrgNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Organisasi tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menambahkan materi.")
		return
	}
	response.JSON(w, http.StatusCreated, created)
}

func (h *Handler) UpdateMaterial(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	materialID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID materi tidak valid.")
		return
	}

	var req UpdateOrgMaterialRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
		return
	}

	updated, err := h.service.UpdateMaterial(r.Context(), userID, materialID, req)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data materi tidak valid.", valErr.Fields...)
			return
		}
		if errors.Is(err, ErrMaterialNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Materi tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memperbarui materi.")
		return
	}
	response.JSON(w, http.StatusOK, updated)
}

func (h *Handler) DeleteMaterial(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	materialID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID materi tidak valid.")
		return
	}

	if err := h.service.DeleteMaterial(r.Context(), userID, materialID); err != nil {
		if errors.Is(err, ErrMaterialNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Materi tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menghapus materi.")
		return
	}
	response.JSON(w, http.StatusOK, map[string]bool{"deleted": true})
}

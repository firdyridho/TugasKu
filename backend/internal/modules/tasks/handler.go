package tasks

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
	page, _ := strconv.Atoi(q.Get("page"))
	perPage, _ := strconv.Atoi(q.Get("per_page"))

	filter := ListTasksFilter{
		Page:         page,
		PerPage:      perPage,
		ArchivedMode: q.Get("archived"),
		Status:       q.Get("status"),
		CategoryID:   q.Get("category_id"),
		CourseID:     q.Get("course_id"),
		OrgID:        q.Get("org_id"),
		GoalID:       q.Get("goal_id"),
		Search:       q.Get("search"),
		DueDate:      q.Get("due_date"),
		Timezone:     q.Get("tz"),
	}

	items, meta, err := h.service.List(r.Context(), userID, filter)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Parameter pencarian tidak valid.", valErr.Fields...)
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memuat daftar tugas.")
		return
	}

	response.JSONWithMeta(w, http.StatusOK, items, &meta)
}

func (h *Handler) InboxCount(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	count, err := h.service.InboxCount(r.Context(), userID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memuat jumlah inbox.")
		return
	}

	response.JSON(w, http.StatusOK, map[string]int64{"count": count})
}

func (h *Handler) WeekSummary(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	q := r.URL.Query()
	days, err := h.service.WeekSummary(r.Context(), userID, q.Get("start"), q.Get("end"))
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Rentang tanggal tidak valid.", valErr.Fields...)
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memuat ringkasan mingguan.")
		return
	}

	response.JSON(w, http.StatusOK, map[string]any{"days": days})
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	var req CreateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
		return
	}

	task, err := h.service.Create(r.Context(), userID, req)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Mohon periksa kembali data tugas Anda.", valErr.Fields...)
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal membuat tugas.")
		return
	}

	response.JSON(w, http.StatusCreated, task)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	taskID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID tugas tidak valid.")
		return
	}

	detail, err := h.service.GetDetail(r.Context(), userID, taskID)
	if err != nil {
		if errors.Is(err, ErrTaskNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Tugas tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memuat detail tugas.")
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

	taskID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID tugas tidak valid.")
		return
	}

	var req UpdateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
		return
	}

	task, err := h.service.Update(r.Context(), userID, taskID, req)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Mohon periksa kembali pembaruan tugas.", valErr.Fields...)
			return
		}
		if errors.Is(err, ErrTaskNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Tugas tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memperbarui tugas.")
		return
	}

	response.JSON(w, http.StatusOK, task)
}

func (h *Handler) Archive(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	taskID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID tugas tidak valid.")
		return
	}

	var req ArchiveTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
		return
	}

	task, err := h.service.Archive(r.Context(), userID, taskID, req.Archived)
	if err != nil {
		if errors.Is(err, ErrTaskNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Tugas tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal mengubah status arsip tugas.")
		return
	}

	response.JSON(w, http.StatusOK, task)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	taskID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID tugas tidak valid.")
		return
	}

	if err := h.service.Delete(r.Context(), userID, taskID); err != nil {
		if errors.Is(err, ErrTaskNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Tugas tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menghapus tugas.")
		return
	}

	response.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) Complete(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	taskID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID tugas tidak valid.")
		return
	}

	res, err := h.service.Complete(r.Context(), userID, taskID)
	if err != nil {
		if errors.Is(err, ErrTaskNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Tugas tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menyelesaikan tugas.")
		return
	}

	response.JSON(w, http.StatusOK, res)
}

func (h *Handler) Reopen(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	taskID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID tugas tidak valid.")
		return
	}

	var req ReopenTaskRequest
	if r.Body != nil && r.ContentLength > 0 {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
			return
		}
	}

	task, err := h.service.Reopen(r.Context(), userID, taskID, req.Status)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Status reopen tidak valid.", valErr.Fields...)
			return
		}
		if errors.Is(err, ErrTaskNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Tugas tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal membuka kembali tugas.")
		return
	}

	response.JSON(w, http.StatusOK, task)
}

func (h *Handler) ConvertToGoal(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	taskID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID tugas tidak valid.")
		return
	}

	var req ConvertToGoalRequest
	if r.Body != nil && r.ContentLength > 0 {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
			return
		}
	}

	res, err := h.service.ConvertToGoal(r.Context(), userID, taskID, req)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", valErr.Fields[0].Message, valErr.Fields...)
			return
		}
		if errors.Is(err, ErrTaskNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Tugas tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal mengonversi item tugas menjadi goal.")
		return
	}

	response.JSON(w, http.StatusCreated, res)
}

func (h *Handler) ListSessions(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	taskID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID tugas tidak valid.")
		return
	}

	items, err := h.service.ListSessions(r.Context(), userID, taskID)
	if err != nil {
		if errors.Is(err, ErrTaskNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Tugas tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memuat sesi kerja.")
		return
	}

	response.JSON(w, http.StatusOK, items)
}

func (h *Handler) CreateSession(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	taskID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID tugas tidak valid.")
		return
	}

	var req CreateWorkSessionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
		return
	}

	res, err := h.service.CreateSession(r.Context(), userID, taskID, req)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Jadwal sesi kerja tidak valid.", valErr.Fields...)
			return
		}
		if errors.Is(err, ErrTaskNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Tugas tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal membuat sesi kerja.")
		return
	}

	response.JSON(w, http.StatusCreated, res)
}

func (h *Handler) UpdateSession(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	sessionID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID sesi kerja tidak valid.")
		return
	}

	var req UpdateWorkSessionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
		return
	}

	res, err := h.service.UpdateSession(r.Context(), userID, sessionID, req)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Pembaruan sesi kerja tidak valid.", valErr.Fields...)
			return
		}
		if errors.Is(err, ErrWorkSessionNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Sesi kerja tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memperbarui sesi kerja.")
		return
	}

	response.JSON(w, http.StatusOK, res)
}

func (h *Handler) DeleteSession(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	sessionID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID sesi kerja tidak valid.")
		return
	}

	if err := h.service.DeleteSession(r.Context(), userID, sessionID); err != nil {
		if errors.Is(err, ErrWorkSessionNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Sesi kerja tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menghapus sesi kerja.")
		return
	}

	response.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) CreateChecklistItem(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	taskID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID tugas tidak valid.")
		return
	}

	var req CreateChecklistItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
		return
	}

	item, err := h.service.CreateChecklistItem(r.Context(), userID, taskID, req)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Mohon isi judul subtask.", valErr.Fields...)
			return
		}
		if errors.Is(err, ErrTaskNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Tugas tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menambah subtask.")
		return
	}

	response.JSON(w, http.StatusCreated, item)
}

func (h *Handler) UpdateChecklistItem(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	itemID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID subtask tidak valid.")
		return
	}

	var req UpdateChecklistItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
		return
	}

	item, err := h.service.UpdateChecklistItem(r.Context(), userID, itemID, req)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Pembaruan subtask tidak valid.", valErr.Fields...)
			return
		}
		if errors.Is(err, ErrChecklistNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Subtask tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memperbarui subtask.")
		return
	}

	response.JSON(w, http.StatusOK, item)
}

func (h *Handler) DeleteChecklistItem(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	itemID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "ID subtask tidak valid.")
		return
	}

	if err := h.service.DeleteChecklistItem(r.Context(), userID, itemID); err != nil {
		if errors.Is(err, ErrChecklistNotFound) {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Subtask tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menghapus subtask.")
		return
	}

	response.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

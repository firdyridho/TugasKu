package tasks

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/firdyridho/pleriva/backend/internal/db/sqlc"
	"github.com/firdyridho/pleriva/backend/internal/modules/recurrence"
	"github.com/firdyridho/pleriva/backend/internal/shared/response"
	uuidutil "github.com/firdyridho/pleriva/backend/internal/shared/uuid"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrTaskNotFound        = errors.New("task not found")
	ErrWorkSessionNotFound = errors.New("work session not found")
	ErrChecklistNotFound   = errors.New("checklist item not found")
	ErrInvalidCategory     = errors.New("category not found")
)

type ValidationError struct {
	Fields []response.FieldError
}

func (v *ValidationError) Error() string {
	return "validation failed"
}

type ReminderCanceller interface {
	CancelForTask(ctx context.Context, userID, taskID uuid.UUID)
}

type HabitSyncHook interface {
	SyncFromTask(ctx context.Context, userID, habitID uuid.UUID, dateStr, taskStatus string) error
}

type Service struct {
	pool              *pgxpool.Pool
	queries           sqlc.Querier
	reminderCanceller ReminderCanceller
	habitSyncHook     HabitSyncHook
}

func NewService(pool *pgxpool.Pool, queries sqlc.Querier) *Service {
	return &Service{
		pool:    pool,
		queries: queries,
	}
}

func (s *Service) SetReminderCanceller(rc ReminderCanceller) {
	s.reminderCanceller = rc
}

func (s *Service) SetHabitSyncHook(hook HabitSyncHook) {
	s.habitSyncHook = hook
}

func parseOptionalPGTime(raw *string) (pgtype.Time, error) {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return pgtype.Time{Valid: false}, nil
	}
	trimmed := strings.TrimSpace(*raw)
	for _, layout := range []string{"15:04", "15:04:05"} {
		if parsed, err := time.Parse(layout, trimmed); err == nil {
			micro := int64(parsed.Hour())*3600_000_000 + int64(parsed.Minute())*60_000_000 + int64(parsed.Second())*1_000_000
			return pgtype.Time{Microseconds: micro, Valid: true}, nil
		}
	}
	return pgtype.Time{}, errors.New("invalid time")
}

func validateOptionalTimeWindow(startStr, endStr *string) (pgtype.Time, pgtype.Time, []response.FieldError) {
	var errs []response.FieldError
	st, errS := parseOptionalPGTime(startStr)
	if errS != nil {
		errs = append(errs, response.FieldError{Field: "start_time", Message: "Format jam mulai harus JJ:MM."})
	}
	et, errE := parseOptionalPGTime(endStr)
	if errE != nil {
		errs = append(errs, response.FieldError{Field: "end_time", Message: "Format jam selesai harus JJ:MM."})
	}
	if len(errs) > 0 {
		return pgtype.Time{Valid: false}, pgtype.Time{Valid: false}, errs
	}
	if st.Valid != et.Valid {
		errs = append(errs, response.FieldError{Field: "end_time", Message: "Isi jam mulai dan jam selesai secara berpasangan."})
		return pgtype.Time{Valid: false}, pgtype.Time{Valid: false}, errs
	}
	if st.Valid && et.Valid && et.Microseconds <= st.Microseconds {
		errs = append(errs, response.FieldError{Field: "end_time", Message: "Jam selesai harus lebih akhir dari jam mulai."})
		return pgtype.Time{Valid: false}, pgtype.Time{Valid: false}, errs
	}
	return st, et, nil
}

func (s *Service) userTodayDate(ctx context.Context, userID uuid.UUID) time.Time {
	tz := s.resolveUserTimezone(ctx, userID, "")
	loc, err := time.LoadLocation(tz)
	if err != nil {
		loc = time.FixedZone("WIB", 7*3600)
	}
	now := time.Now().In(loc)
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
}

func (s *Service) taskActiveDateString(ctx context.Context, userID uuid.UUID, dueDate pgtype.Date, dueAt *time.Time) string {
	if dueAt != nil {
		tz := s.resolveUserTimezone(ctx, userID, "")
		loc, err := time.LoadLocation(tz)
		if err != nil {
			loc = time.FixedZone("WIB", 7*3600)
		}
		return dueAt.In(loc).Format("2006-01-02")
	}
	if dueDate.Valid {
		return dueDate.Time.Format("2006-01-02")
	}
	return s.userTodayDate(ctx, userID).Format("2006-01-02")
}

func (s *Service) notifyLinkedHabit(ctx context.Context, userID uuid.UUID, habitID uuid.NullUUID, dueDate pgtype.Date, dueAt *time.Time, status string) {
	if s.habitSyncHook == nil || !habitID.Valid {
		return
	}
	dateStr := s.taskActiveDateString(ctx, userID, dueDate, dueAt)
	_ = s.habitSyncHook.SyncFromTask(ctx, userID, habitID.UUID, dateStr, status)
}

func isValidPriority(p string) bool {
	return p == "low" || p == "medium" || p == "high"
}

func isValidStatus(s string) bool {
	return s == "inbox" || s == "todo" || s == "in_progress" || s == "completed" || s == "cancelled"
}

func isValidWorkSessionStatus(s string) bool {
	return s == "planned" || s == "completed" || s == "cancelled"
}

func sanitizeOptText(v *string) *string {
	if v == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*v)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func parsePGDate(raw *string) (pgtype.Date, error) {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return pgtype.Date{Valid: false}, nil
	}
	t, err := time.Parse("2006-01-02", strings.TrimSpace(*raw))
	if err != nil {
		return pgtype.Date{}, err
	}
	return pgtype.Date{Time: t, Valid: true}, nil
}

// ValidateCreateTask validates Hard Required fields and Sprint 2 deadline/context rules.
func ValidateCreateTask(req CreateTaskRequest) (priority string, status string, dueDate pgtype.Date, errs []response.FieldError) {
	if strings.TrimSpace(req.Title) == "" {
		errs = append(errs, response.FieldError{Field: "title", Message: "Judul tugas wajib diisi."})
	} else if len([]rune(strings.TrimSpace(req.Title))) > 255 {
		errs = append(errs, response.FieldError{Field: "title", Message: "Judul tugas maksimal 255 karakter."})
	}

	priority = strings.TrimSpace(req.Priority)
	if priority == "" {
		priority = "medium"
	} else if !isValidPriority(priority) {
		errs = append(errs, response.FieldError{Field: "priority", Message: "Prioritas harus low, medium, atau high."})
	}

	status = strings.TrimSpace(req.Status)
	if status == "" {
		status = "todo"
	} else if !isValidStatus(status) {
		errs = append(errs, response.FieldError{Field: "status", Message: "Status tugas tidak valid."})
	}

	if req.CourseID != nil && req.OrgID != nil {
		errs = append(errs, response.FieldError{Field: "course_id", Message: "Tugas tidak dapat sekaligus terikat ke mata kuliah dan organisasi."})
	}

	parsedDate, err := parsePGDate(req.DueDate)
	if err != nil {
		errs = append(errs, response.FieldError{Field: "due_date", Message: "Format tanggal harus YYYY-MM-DD."})
	}
	dueDate = parsedDate

	if dueDate.Valid && req.DueAt != nil {
		errs = append(errs, response.FieldError{Field: "due_at", Message: "Pilih salah satu antara deadline tanggal saja (due_date) atau tanggal & jam (due_at)."})
	}

	return priority, status, dueDate, errs
}

func (s *Service) verifyCategoryOwnership(ctx context.Context, userID uuid.UUID, categoryID *uuid.UUID) (uuid.NullUUID, error) {
	if categoryID == nil {
		return uuid.NullUUID{Valid: false}, nil
	}
	if _, err := s.queries.GetCategoryByID(ctx, sqlc.GetCategoryByIDParams{
		ID:     *categoryID,
		UserID: userID,
	}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return uuid.NullUUID{}, ErrInvalidCategory
		}
		return uuid.NullUUID{}, err
	}
	return uuid.NullUUID{UUID: *categoryID, Valid: true}, nil
}

func (s *Service) resolveUserTimezone(ctx context.Context, userID uuid.UUID, override string) string {
	if strings.TrimSpace(override) != "" {
		return strings.TrimSpace(override)
	}
	prefs, err := s.queries.GetUserPreferences(ctx, userID)
	if err == nil && strings.TrimSpace(prefs.Timezone) != "" {
		return prefs.Timezone
	}
	return "Asia/Jakarta"
}

func (s *Service) List(ctx context.Context, userID uuid.UUID, f ListTasksFilter) ([]TaskDTO, response.Meta, error) {
	page := f.Page
	if page < 1 {
		page = 1
	}
	perPage := f.PerPage
	if perPage <= 0 {
		perPage = 20
	} else if perPage > 100 {
		perPage = 100
	}
	offset := int32((page - 1) * perPage)

	archivedMode := strings.TrimSpace(f.ArchivedMode)
	if archivedMode == "" {
		archivedMode = "active"
	}
	tz := s.resolveUserTimezone(ctx, userID, f.Timezone)

	var statusPtr, catPtr, searchPtr *string
	if v := strings.TrimSpace(f.Status); v != "" {
		statusPtr = &v
	}
	if v := strings.TrimSpace(f.CategoryID); v != "" {
		catPtr = &v
	}
	if v := strings.TrimSpace(f.Search); v != "" {
		searchPtr = &v
	}
	var dueOn pgtype.Date
	if strings.TrimSpace(f.DueDate) != "" {
		parsed, err := parsePGDate(&f.DueDate)
		if err != nil {
			return nil, response.Meta{}, &ValidationError{
				Fields: []response.FieldError{{Field: "due_date", Message: "Format filter tanggal harus YYYY-MM-DD."}},
			}
		}
		dueOn = parsed
	}

	var courseFilter, orgFilter, goalFilter uuid.NullUUID
	if v := strings.TrimSpace(f.CourseID); v != "" {
		parsed, err := uuid.Parse(v)
		if err != nil {
			return nil, response.Meta{}, &ValidationError{
				Fields: []response.FieldError{{Field: "course_id", Message: "Format course_id tidak valid."}},
			}
		}
		courseFilter = uuid.NullUUID{UUID: parsed, Valid: true}
	}
	if v := strings.TrimSpace(f.OrgID); v != "" {
		parsed, err := uuid.Parse(v)
		if err != nil {
			return nil, response.Meta{}, &ValidationError{
				Fields: []response.FieldError{{Field: "org_id", Message: "Format org_id tidak valid."}},
			}
		}
		orgFilter = uuid.NullUUID{UUID: parsed, Valid: true}
	}
	if v := strings.TrimSpace(f.GoalID); v != "" {
		parsed, err := uuid.Parse(v)
		if err != nil {
			return nil, response.Meta{}, &ValidationError{
				Fields: []response.FieldError{{Field: "goal_id", Message: "Format goal_id tidak valid."}},
			}
		}
		goalFilter = uuid.NullUUID{UUID: parsed, Valid: true}
	}

	total, err := s.queries.CountTasksByUser(ctx, sqlc.CountTasksByUserParams{
		UserID:         userID,
		ArchivedMode:   &archivedMode,
		StatusFilter:   statusPtr,
		CategoryFilter: catPtr,
		CourseFilter:   courseFilter,
		OrgFilter:      orgFilter,
		GoalFilter:     goalFilter,
		SearchQuery:    searchPtr,
		DueOn:          dueOn,
		Tz:             &tz,
	})
	if err != nil {
		return nil, response.Meta{}, err
	}

	rows, err := s.queries.ListTasksByUser(ctx, sqlc.ListTasksByUserParams{
		UserID:         userID,
		Limit:          int32(perPage),
		Offset:         offset,
		ArchivedMode:   &archivedMode,
		StatusFilter:   statusPtr,
		CategoryFilter: catPtr,
		CourseFilter:   courseFilter,
		OrgFilter:      orgFilter,
		GoalFilter:     goalFilter,
		SearchQuery:    searchPtr,
		DueOn:          dueOn,
		Tz:             &tz,
	})
	if err != nil {
		return nil, response.Meta{}, err
	}

	ruleByTask := make(map[uuid.UUID]*recurrence.RuleDTO)
	if rules, errR := s.queries.ListRecurrenceRulesByUser(ctx, userID); errR == nil {
		for _, r := range rules {
			if r.TaskID.Valid {
				dto := recurrence.ToRuleDTO(r)
				ruleByTask[r.TaskID.UUID] = &dto
			}
		}
	}

	items := make([]TaskDTO, 0, len(rows))
	for _, r := range rows {
		dto := TaskFromListRow(r)
		if rule, exists := ruleByTask[dto.ID]; exists {
			dto.RecurrenceRule = rule
		}
		items = append(items, dto)
	}

	totalPages := 0
	if total > 0 {
		totalPages = int((total + int64(perPage) - 1) / int64(perPage))
	}

	return items, response.Meta{
		Page:       page,
		PerPage:    perPage,
		Total:      int(total),
		TotalPages: totalPages,
	}, nil
}

func (s *Service) InboxCount(ctx context.Context, userID uuid.UUID) (int64, error) {
	return s.queries.CountInboxTasksByUser(ctx, userID)
}

func (s *Service) WeekSummary(ctx context.Context, userID uuid.UUID, startStr, endStr string) ([]WeekDaySummaryDTO, error) {
	startDate, err := parsePGDate(&startStr)
	if err != nil || !startDate.Valid {
		return nil, &ValidationError{
			Fields: []response.FieldError{{Field: "start", Message: "Parameter start (YYYY-MM-DD) tidak valid."}},
		}
	}
	endDate, err := parsePGDate(&endStr)
	if err != nil || !endDate.Valid {
		return nil, &ValidationError{
			Fields: []response.FieldError{{Field: "end", Message: "Parameter end (YYYY-MM-DD) tidak valid."}},
		}
	}
	if endDate.Time.Before(startDate.Time) {
		return nil, &ValidationError{
			Fields: []response.FieldError{{Field: "end", Message: "Tanggal akhir tidak boleh sebelum tanggal awal."}},
		}
	}

	tz := s.resolveUserTimezone(ctx, userID, "")
	rows, err := s.queries.ListWeekDaySummaryByUser(ctx, sqlc.ListWeekDaySummaryByUserParams{
		UserID:    userID,
		StartDate: startDate,
		EndDate:   endDate,
		Timezone:  tz,
	})
	if err != nil {
		return nil, err
	}

	byDay := make(map[string]sqlc.ListWeekDaySummaryByUserRow, len(rows))
	for _, r := range rows {
		if r.DayDate.Valid {
			byDay[r.DayDate.Time.Format("2006-01-02")] = r
		}
	}

	out := make([]WeekDaySummaryDTO, 0, 7)
	for cur := startDate.Time; !cur.After(endDate.Time) && len(out) < 14; cur = cur.AddDate(0, 0, 1) {
		key := cur.Format("2006-01-02")
		entry := WeekDaySummaryDTO{Date: key}
		if found, ok := byDay[key]; ok {
			entry.TotalCount = found.TotalCount
			entry.CompletedCount = found.CompletedCount
		}
		out = append(out, entry)
	}
	return out, nil
}

func (s *Service) Create(ctx context.Context, userID uuid.UUID, req CreateTaskRequest) (*TaskDTO, error) {
	priority, status, dueDate, errs := ValidateCreateTask(req)
	if len(errs) > 0 {
		return nil, &ValidationError{Fields: errs}
	}

	catID, err := s.verifyCategoryOwnership(ctx, userID, req.CategoryID)
	if err != nil {
		if errors.Is(err, ErrInvalidCategory) {
			return nil, &ValidationError{
				Fields: []response.FieldError{{Field: "category_id", Message: "Kategori tidak ditemukan."}},
			}
		}
		return nil, err
	}

	var courseNull, orgNull uuid.NullUUID
	if req.CourseID != nil {
		if _, err := s.queries.GetCourseByID(ctx, sqlc.GetCourseByIDParams{
			ID:     *req.CourseID,
			UserID: userID,
		}); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, &ValidationError{
					Fields: []response.FieldError{{Field: "course_id", Message: "Mata kuliah tidak ditemukan."}},
				}
			}
			return nil, err
		}
		courseNull = uuid.NullUUID{UUID: *req.CourseID, Valid: true}
		if !catID.Valid {
			if autoCat, err := s.queries.GetCategoryBySlugOrNameForUser(ctx, sqlc.GetCategoryBySlugOrNameForUserParams{
				UserID: userID,
				Slug:   "kuliah",
			}); err == nil {
				catID = uuid.NullUUID{UUID: autoCat.ID, Valid: true}
			}
		}
	}
	if req.OrgID != nil {
		if _, err := s.queries.GetOrganisationByID(ctx, sqlc.GetOrganisationByIDParams{
			ID:     *req.OrgID,
			UserID: userID,
		}); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, &ValidationError{
					Fields: []response.FieldError{{Field: "org_id", Message: "Organisasi tidak ditemukan."}},
				}
			}
			return nil, err
		}
		orgNull = uuid.NullUUID{UUID: *req.OrgID, Valid: true}
		if !catID.Valid {
			if autoCat, err := s.queries.GetCategoryBySlugOrNameForUser(ctx, sqlc.GetCategoryBySlugOrNameForUserParams{
				UserID: userID,
				Slug:   "organisasi",
			}); err == nil {
				catID = uuid.NullUUID{UUID: autoCat.ID, Valid: true}
			}
		}
	}

	var completedAt *time.Time
	if status == "completed" {
		now := time.Now().UTC()
		completedAt = &now
	}

	goalNull, msNull, gmErrs, err := s.verifyGoalAndMilestone(ctx, userID, req.GoalID, req.MilestoneID)
	if err != nil {
		return nil, err
	}
	if len(gmErrs) > 0 {
		return nil, &ValidationError{Fields: gmErrs}
	}

	var habitNull uuid.NullUUID
	if req.HabitID != nil {
		if _, errH := s.queries.GetHabitByID(ctx, sqlc.GetHabitByIDParams{
			ID:     *req.HabitID,
			UserID: userID,
		}); errH != nil {
			if errors.Is(errH, pgx.ErrNoRows) {
				return nil, &ValidationError{
					Fields: []response.FieldError{{Field: "habit_id", Message: "Kebiasaan yang ditautkan tidak ditemukan."}},
				}
			}
			return nil, errH
		}
		habitNull = uuid.NullUUID{UUID: *req.HabitID, Valid: true}
	}

	startTime, endTime, timeErrs := validateOptionalTimeWindow(req.StartTime, req.EndTime)
	if len(timeErrs) > 0 {
		return nil, &ValidationError{Fields: timeErrs}
	}
	if startTime.Valid && !dueDate.Valid && req.DueAt == nil {
		today := s.userTodayDate(ctx, userID)
		dueDate = pgtype.Date{Time: today, Valid: true}
	}

	if req.Recurrence != nil {
		if !dueDate.Valid && req.DueAt == nil {
			return nil, &ValidationError{
				Fields: []response.FieldError{{Field: "recurrence", Message: "Tugas berulang wajib memiliki tanggal atau waktu tenggat sebagai dasar pengulangan."}},
			}
		}
		_, _, _, _, _, _, _, rErrs := recurrence.ValidateAndNormalizeRuleInput(*req.Recurrence)
		if len(rErrs) > 0 {
			return nil, &ValidationError{Fields: rErrs}
		}
	}

	taskID, err := uuidutil.NewV7()
	if err != nil {
		return nil, err
	}

	execCreate := func(q sqlc.Querier) (sqlc.Task, *recurrence.RuleDTO, error) {
		created, errC := q.CreateTask(ctx, sqlc.CreateTaskParams{
			ID:                 taskID,
			UserID:             userID,
			CategoryID:         catID,
			CourseID:           courseNull,
			OrgID:              orgNull,
			GoalID:             goalNull,
			MilestoneID:        msNull,
			HabitID:            habitNull,
			Title:              strings.TrimSpace(req.Title),
			Description:        sanitizeOptText(req.Description),
			Notes:              sanitizeOptText(req.Notes),
			SubmissionLocation: sanitizeOptText(req.SubmissionLocation),
			Priority:           priority,
			Status:             status,
			DueDate:            dueDate,
			DueAt:              req.DueAt,
			StartTime:          startTime,
			EndTime:            endTime,
			CompletedAt:        completedAt,
		})
		if errC != nil {
			return sqlc.Task{}, nil, errC
		}
		var ruleDTO *recurrence.RuleDTO
		if req.Recurrence != nil {
			var errR error
			ruleDTO, errR = recurrence.UpsertTaskRule(ctx, q, userID, created.ID, *req.Recurrence)
			if errR != nil {
				return sqlc.Task{}, nil, errR
			}
		}
		return created, ruleDTO, nil
	}

	var created sqlc.Task
	var createdRule *recurrence.RuleDTO
	if s.pool != nil && req.Recurrence != nil {
		tx, errTx := s.pool.Begin(ctx)
		if errTx != nil {
			return nil, errTx
		}
		defer func() { _ = tx.Rollback(ctx) }()
		var errExec error
		created, createdRule, errExec = execCreate(sqlc.New(tx))
		if errExec != nil {
			return nil, errExec
		}
		if errCommit := tx.Commit(ctx); errCommit != nil {
			return nil, errCommit
		}
	} else {
		var errExec error
		created, createdRule, errExec = execCreate(s.queries)
		if errExec != nil {
			return nil, errExec
		}
	}

	if created.HabitID.Valid && (created.Status == "in_progress" || created.Status == "completed") {
		s.notifyLinkedHabit(ctx, userID, created.HabitID, created.DueDate, created.DueAt, created.Status)
	}

	row, err := s.queries.GetTaskByID(ctx, sqlc.GetTaskByIDParams{ID: created.ID, UserID: userID})
	if err != nil {
		dto := TaskFromModel(created, nil, nil, 0, 0, 0)
		dto.RecurrenceRule = createdRule
		return &dto, nil
	}
	dto := TaskFromGetRow(row)
	dto.RecurrenceRule = createdRule
	return &dto, nil
}

func (s *Service) GetDetail(ctx context.Context, userID, taskID uuid.UUID) (*TaskDetailDTO, error) {
	row, err := s.queries.GetTaskByID(ctx, sqlc.GetTaskByIDParams{ID: taskID, UserID: userID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrTaskNotFound
		}
		return nil, err
	}

	chkRows, err := s.queries.ListChecklistItemsByTask(ctx, sqlc.ListChecklistItemsByTaskParams{
		TaskID: taskID,
		UserID: userID,
	})
	if err != nil {
		return nil, err
	}

	sessRows, err := s.queries.ListWorkSessionsByTask(ctx, sqlc.ListWorkSessionsByTaskParams{
		TaskID: taskID,
		UserID: userID,
	})
	if err != nil {
		return nil, err
	}

	checklists := make([]ChecklistItemDTO, 0, len(chkRows))
	var chkCompleted int64
	for _, c := range chkRows {
		if c.IsCompleted {
			chkCompleted++
		}
		checklists = append(checklists, ToChecklistItemDTO(c))
	}

	sessions := make([]WorkSessionDTO, 0, len(sessRows))
	var activeSessions int64
	for _, ws := range sessRows {
		if ws.Status != "cancelled" {
			activeSessions++
		}
		sessions = append(sessions, ToWorkSessionDTO(ws))
	}

	base := TaskFromGetRow(row)
	base.ChecklistTotal = int64(len(checklists))
	base.ChecklistCompleted = chkCompleted
	base.SessionCount = activeSessions
	if uploadCount, err := s.queries.CountUploadsByUser(ctx, sqlc.CountUploadsByUserParams{
		UserID: userID,
		TaskID: uuid.NullUUID{UUID: taskID, Valid: true},
	}); err == nil {
		base.UploadCount = uploadCount
	}
	if questionCount, err := s.queries.CountStudyQuestionsByUser(ctx, sqlc.CountStudyQuestionsByUserParams{
		UserID: userID,
		TaskID: uuid.NullUUID{UUID: taskID, Valid: true},
	}); err == nil {
		base.QuestionCount = questionCount
	}
	if r, err := s.queries.GetRecurrenceRuleByTaskID(ctx, sqlc.GetRecurrenceRuleByTaskIDParams{
		TaskID: uuid.NullUUID{UUID: taskID, Valid: true},
		UserID: userID,
	}); err == nil {
		dto := recurrence.ToRuleDTO(r)
		base.RecurrenceRule = &dto
	}

	return &TaskDetailDTO{
		TaskDTO:        base,
		ChecklistItems: checklists,
		WorkSessions:   sessions,
	}, nil
}

func (s *Service) Update(ctx context.Context, userID, taskID uuid.UUID, req UpdateTaskRequest) (*TaskDTO, error) {
	existing, err := s.queries.GetTaskByID(ctx, sqlc.GetTaskByIDParams{ID: taskID, UserID: userID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrTaskNotFound
		}
		return nil, err
	}

	var errs []response.FieldError

	title := existing.Title
	if req.Title.Set {
		if req.Title.Value == nil || strings.TrimSpace(*req.Title.Value) == "" {
			errs = append(errs, response.FieldError{Field: "title", Message: "Judul tugas wajib diisi."})
		} else if len([]rune(strings.TrimSpace(*req.Title.Value))) > 255 {
			errs = append(errs, response.FieldError{Field: "title", Message: "Judul tugas maksimal 255 karakter."})
		} else {
			title = strings.TrimSpace(*req.Title.Value)
		}
	}

	categoryID := existing.CategoryID
	if req.CategoryID.Set {
		var errCat error
		categoryID, errCat = s.verifyCategoryOwnership(ctx, userID, req.CategoryID.Value)
		if errCat != nil {
			if errors.Is(errCat, ErrInvalidCategory) {
				errs = append(errs, response.FieldError{Field: "category_id", Message: "Kategori tidak ditemukan."})
			} else {
				return nil, errCat
			}
		}
	}

	goalNull := existing.GoalID
	msNull := existing.MilestoneID
	if req.GoalID.Set || req.MilestoneID.Set {
		var desiredGoal *uuid.UUID
		if req.GoalID.Set {
			desiredGoal = req.GoalID.Value
		} else if existing.GoalID.Valid {
			v := existing.GoalID.UUID
			desiredGoal = &v
		}
		var desiredMs *uuid.UUID
		if req.MilestoneID.Set {
			desiredMs = req.MilestoneID.Value
		} else if !req.GoalID.Set && existing.MilestoneID.Valid {
			v := existing.MilestoneID.UUID
			desiredMs = &v
		}
		var gmErrs []response.FieldError
		goalNull, msNull, gmErrs, err = s.verifyGoalAndMilestone(ctx, userID, desiredGoal, desiredMs)
		if err != nil {
			return nil, err
		}
		errs = append(errs, gmErrs...)
	}

	description := existing.Description
	if req.Description.Set {
		description = sanitizeOptText(req.Description.Value)
	}

	notes := existing.Notes
	if req.Notes.Set {
		notes = sanitizeOptText(req.Notes.Value)
	}

	submissionLocation := existing.SubmissionLocation
	if req.SubmissionLocation.Set {
		submissionLocation = sanitizeOptText(req.SubmissionLocation.Value)
	}

	priority := existing.Priority
	if req.Priority.Set {
		if req.Priority.Value == nil || !isValidPriority(strings.TrimSpace(*req.Priority.Value)) {
			errs = append(errs, response.FieldError{Field: "priority", Message: "Prioritas harus low, medium, atau high."})
		} else {
			priority = strings.TrimSpace(*req.Priority.Value)
		}
	}

	status := existing.Status
	completedAt := existing.CompletedAt
	if req.Status.Set {
		if req.Status.Value == nil || !isValidStatus(strings.TrimSpace(*req.Status.Value)) {
			errs = append(errs, response.FieldError{Field: "status", Message: "Status tugas tidak valid."})
		} else {
			status = strings.TrimSpace(*req.Status.Value)
			if status == "completed" && completedAt == nil {
				now := time.Now().UTC()
				completedAt = &now
			} else if status != "completed" {
				completedAt = nil
			}
		}
	}

	dueDate := existing.DueDate
	dueAt := existing.DueAt
	if req.DueDate.Set {
		parsed, errDate := parsePGDate(req.DueDate.Value)
		if errDate != nil {
			errs = append(errs, response.FieldError{Field: "due_date", Message: "Format tanggal harus YYYY-MM-DD."})
		} else {
			dueDate = parsed
			// Switching cleanly to date-only clears due_at unless due_at was also explicitly set (checked below).
			if dueDate.Valid && !req.DueAt.Set {
				dueAt = nil
			}
		}
	}
	if req.DueAt.Set {
		dueAt = req.DueAt.Value
		if dueAt != nil && !req.DueDate.Set {
			dueDate = pgtype.Date{Valid: false}
		}
	}
	if dueDate.Valid && dueAt != nil {
		errs = append(errs, response.FieldError{Field: "due_at", Message: "Pilih salah satu antara deadline tanggal saja (due_date) atau tanggal & jam (due_at)."})
	}
	if req.Recurrence.Set && req.Recurrence.Value != nil {
		if !dueDate.Valid && dueAt == nil {
			errs = append(errs, response.FieldError{Field: "recurrence", Message: "Tugas berulang wajib memiliki tanggal atau waktu tenggat sebagai dasar pengulangan."})
		}
		_, _, _, _, _, _, _, rErrs := recurrence.ValidateAndNormalizeRuleInput(*req.Recurrence.Value)
		errs = append(errs, rErrs...)
	}

	habitNull := existing.HabitID
	if req.HabitID.Set {
		if req.HabitID.Value == nil {
			habitNull = uuid.NullUUID{Valid: false}
		} else {
			if _, errH := s.queries.GetHabitByID(ctx, sqlc.GetHabitByIDParams{
				ID:     *req.HabitID.Value,
				UserID: userID,
			}); errH != nil {
				if errors.Is(errH, pgx.ErrNoRows) {
					errs = append(errs, response.FieldError{Field: "habit_id", Message: "Kebiasaan yang ditautkan tidak ditemukan."})
				} else {
					return nil, errH
				}
			} else {
				habitNull = uuid.NullUUID{UUID: *req.HabitID.Value, Valid: true}
			}
		}
	}

	startTime := existing.StartTime
	endTime := existing.EndTime
	if req.StartTime.Set || req.EndTime.Set {
		sVal := pgTimePtr(existing.StartTime)
		eVal := pgTimePtr(existing.EndTime)
		if req.StartTime.Set {
			sVal = req.StartTime.Value
		}
		if req.EndTime.Set {
			eVal = req.EndTime.Value
		}
		parsedS, parsedE, timeErrs := validateOptionalTimeWindow(sVal, eVal)
		errs = append(errs, timeErrs...)
		startTime = parsedS
		endTime = parsedE
	}
	if startTime.Valid && !dueDate.Valid && dueAt == nil {
		dueDate = pgtype.Date{Time: s.userTodayDate(ctx, userID), Valid: true}
	}

	if len(errs) > 0 {
		return nil, &ValidationError{Fields: errs}
	}

	execUpdate := func(q sqlc.Querier) (sqlc.Task, *recurrence.RuleDTO, error) {
		updated, errU := q.UpdateTask(ctx, sqlc.UpdateTaskParams{
			ID:                 taskID,
			UserID:             userID,
			CategoryID:         categoryID,
			GoalID:             goalNull,
			MilestoneID:        msNull,
			HabitID:            habitNull,
			Title:              title,
			Description:        description,
			Notes:              notes,
			SubmissionLocation: submissionLocation,
			Priority:           priority,
			Status:             status,
			DueDate:            dueDate,
			DueAt:              dueAt,
			StartTime:          startTime,
			EndTime:            endTime,
			CompletedAt:        completedAt,
		})
		if errU != nil {
			return sqlc.Task{}, nil, errU
		}

		var ruleDTO *recurrence.RuleDTO
		if req.Recurrence.Set {
			if req.Recurrence.Value == nil {
				_, _ = q.SoftDeleteRecurrenceRuleByTaskID(ctx, sqlc.SoftDeleteRecurrenceRuleByTaskIDParams{
					TaskID: uuid.NullUUID{UUID: taskID, Valid: true},
					UserID: userID,
				})
			} else {
				var errR error
				ruleDTO, errR = recurrence.UpsertTaskRule(ctx, q, userID, taskID, *req.Recurrence.Value)
				if errR != nil {
					return sqlc.Task{}, nil, errR
				}
			}
		} else if existingRule, errR := q.GetRecurrenceRuleByTaskID(ctx, sqlc.GetRecurrenceRuleByTaskIDParams{
			TaskID: uuid.NullUUID{UUID: taskID, Valid: true},
			UserID: userID,
		}); errR == nil {
			dto := recurrence.ToRuleDTO(existingRule)
			ruleDTO = &dto
		}

		if req.Status.Set {
			s.syncLinkedChecklistsOnTaskStatus(ctx, q, userID, taskID, status)
		}
		return updated, ruleDTO, nil
	}

	var updated sqlc.Task
	var ruleDTO *recurrence.RuleDTO
	if s.pool != nil && req.Recurrence.Set {
		tx, errTx := s.pool.Begin(ctx)
		if errTx != nil {
			return nil, errTx
		}
		defer func() { _ = tx.Rollback(ctx) }()
		var errExec error
		updated, ruleDTO, errExec = execUpdate(sqlc.New(tx))
		if errExec != nil {
			if errors.Is(errExec, pgx.ErrNoRows) {
				return nil, ErrTaskNotFound
			}
			return nil, errExec
		}
		if errCommit := tx.Commit(ctx); errCommit != nil {
			return nil, errCommit
		}
	} else {
		var errExec error
		updated, ruleDTO, errExec = execUpdate(s.queries)
		if errExec != nil {
			if errors.Is(errExec, pgx.ErrNoRows) {
				return nil, ErrTaskNotFound
			}
			return nil, errExec
		}
	}

	if s.reminderCanceller != nil && (updated.Status == "completed" || updated.Status == "cancelled") {
		s.reminderCanceller.CancelForTask(ctx, userID, taskID)
	}
	if req.Status.Set || req.HabitID.Set {
		s.notifyLinkedHabit(ctx, userID, updated.HabitID, updated.DueDate, updated.DueAt, updated.Status)
	}

	row, err := s.queries.GetTaskByID(ctx, sqlc.GetTaskByIDParams{ID: updated.ID, UserID: userID})
	if err != nil {
		dto := TaskFromModel(updated, nil, nil, 0, 0, 0)
		dto.RecurrenceRule = ruleDTO
		return &dto, nil
	}
	dto := TaskFromGetRow(row)
	dto.RecurrenceRule = ruleDTO
	return &dto, nil
}

func (s *Service) Archive(ctx context.Context, userID, taskID uuid.UUID, archived bool) (*TaskDTO, error) {
	updated, err := s.queries.ArchiveTask(ctx, sqlc.ArchiveTaskParams{
		ID:       taskID,
		UserID:   userID,
		Archived: archived,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrTaskNotFound
		}
		return nil, err
	}

	if s.reminderCanceller != nil && archived {
		s.reminderCanceller.CancelForTask(ctx, userID, taskID)
	}

	row, err := s.queries.GetTaskByID(ctx, sqlc.GetTaskByIDParams{ID: updated.ID, UserID: userID})
	if err != nil {
		dto := TaskFromModel(updated, nil, nil, 0, 0, 0)
		return &dto, nil
	}
	dto := TaskFromGetRow(row)
	return &dto, nil
}

func (s *Service) Delete(ctx context.Context, userID, taskID uuid.UUID) error {
	affected, err := s.queries.SoftDeleteTask(ctx, sqlc.SoftDeleteTaskParams{
		ID:     taskID,
		UserID: userID,
	})
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrTaskNotFound
	}
	reason := "task_deleted"
	_ = s.queries.AutoUnlinkMonthlyChecklistsByTask(ctx, sqlc.AutoUnlinkMonthlyChecklistsByTaskParams{
		LinkedTaskID:   uuid.NullUUID{UUID: taskID, Valid: true},
		UserID:         userID,
		UnlinkedReason: &reason,
	})
	if s.reminderCanceller != nil {
		s.reminderCanceller.CancelForTask(ctx, userID, taskID)
	}
	return nil
}

// Complete marks a task completed and atomically cancels its future planned work sessions inside a transaction.
func (s *Service) Complete(ctx context.Context, userID, taskID uuid.UUID) (*CompleteTaskResult, error) {
	afterComplete := func(res *CompleteTaskResult) {
		if s.reminderCanceller != nil {
			s.reminderCanceller.CancelForTask(ctx, userID, taskID)
		}
		if res != nil && res.Task.HabitID != nil {
			d, _ := parsePGDate(res.Task.DueDate)
			s.notifyLinkedHabit(ctx, userID, uuid.NullUUID{UUID: *res.Task.HabitID, Valid: true}, d, res.Task.DueAt, "completed")
		}
	}

	if s.pool == nil {
		res, err := s.completeWithQuerier(ctx, s.queries, userID, taskID)
		if err == nil {
			afterComplete(res)
		}
		return res, err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	qtx := sqlc.New(tx)
	res, err := s.completeWithQuerier(ctx, qtx, userID, taskID)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	afterComplete(res)
	return res, nil
}

func (s *Service) completeWithQuerier(ctx context.Context, q sqlc.Querier, userID, taskID uuid.UUID) (*CompleteTaskResult, error) {
	completed, err := q.CompleteTask(ctx, sqlc.CompleteTaskParams{
		ID:     taskID,
		UserID: userID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrTaskNotFound
		}
		return nil, err
	}

	cancelledCount, err := q.CancelFuturePlannedWorkSessionsByTask(ctx, sqlc.CancelFuturePlannedWorkSessionsByTaskParams{
		TaskID: taskID,
		UserID: userID,
	})
	if err != nil {
		return nil, err
	}
	s.syncLinkedChecklistsOnTaskStatus(ctx, q, userID, taskID, "completed")

	var dto TaskDTO
	row, rowErr := q.GetTaskByID(ctx, sqlc.GetTaskByIDParams{ID: completed.ID, UserID: userID})
	if rowErr == nil {
		dto = TaskFromGetRow(row)
	} else {
		dto = TaskFromModel(completed, nil, nil, 0, 0, 0)
	}

	return &CompleteTaskResult{
		Task:                    dto,
		CancelledFutureSessions: cancelledCount,
	}, nil
}

func (s *Service) Reopen(ctx context.Context, userID, taskID uuid.UUID, targetStatus string) (*TaskDTO, error) {
	status := strings.TrimSpace(targetStatus)
	if status == "" {
		status = "todo"
	}
	if status != "todo" && status != "in_progress" {
		return nil, &ValidationError{
			Fields: []response.FieldError{{Field: "status", Message: "Status reopen harus todo atau in_progress."}},
		}
	}

	reopened, err := s.queries.ReopenTask(ctx, sqlc.ReopenTaskParams{
		ID:     taskID,
		UserID: userID,
		Status: status,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrTaskNotFound
		}
		return nil, err
	}
	s.syncLinkedChecklistsOnTaskStatus(ctx, s.queries, userID, taskID, reopened.Status)
	s.notifyLinkedHabit(ctx, userID, reopened.HabitID, reopened.DueDate, reopened.DueAt, reopened.Status)

	row, err := s.queries.GetTaskByID(ctx, sqlc.GetTaskByIDParams{ID: reopened.ID, UserID: userID})
	if err != nil {
		dto := TaskFromModel(reopened, nil, nil, 0, 0, 0)
		return &dto, nil
	}
	dto := TaskFromGetRow(row)
	return &dto, nil
}

// SyncFromHabit propagates a habit's daily status (pending/in_progress/completed) to linked tasks
// for dateStr without triggering HabitSyncHook again.
func (s *Service) SyncFromHabit(ctx context.Context, userID, habitID uuid.UUID, dateStr, habitStatus string) error {
	linked, err := s.queries.ListLinkedTasksByHabit(ctx, sqlc.ListLinkedTasksByHabitParams{
		HabitID: habitID,
		UserID:  userID,
	})
	if err != nil || len(linked) == 0 {
		return err
	}

	mappedStatus := "todo"
	switch habitStatus {
	case "completed":
		mappedStatus = "completed"
	case "in_progress":
		mappedStatus = "in_progress"
	case "pending":
		mappedStatus = "todo"
	}

	todayStr := s.userTodayDate(ctx, userID).Format("2006-01-02")
	parsedOccDate, _ := time.Parse("2006-01-02", dateStr)

	for _, t := range linked {
		activeDate := s.taskActiveDateString(ctx, userID, t.DueDate, t.DueAt)
		rule, errRule := s.queries.GetRecurrenceRuleByTaskID(ctx, sqlc.GetRecurrenceRuleByTaskIDParams{
			TaskID: uuid.NullUUID{UUID: t.ID, Valid: true},
			UserID: userID,
		})
		hasRule := errRule == nil

		if hasRule && parsedOccDate.Year() > 1 {
			exType := "modified"
			if mappedStatus == "completed" {
				exType = "completed"
			}
			exID, errID := uuidutil.NewV7()
			if errID == nil {
				_, _ = s.queries.UpsertRecurrenceException(ctx, sqlc.UpsertRecurrenceExceptionParams{
					ID:             exID,
					RuleID:         rule.ID,
					UserID:         userID,
					OccurrenceDate: pgtype.Date{Time: parsedOccDate, Valid: true},
					ExceptionType:  exType,
					OverrideStatus: &mappedStatus,
				})
			}
		}

		// Sync the concrete task row when date matches activeDate (or task has no fixed date and habit date is today).
		hasExplicitDate := t.DueDate.Valid || t.DueAt != nil
		shouldUpdateBase := activeDate == dateStr || (!hasExplicitDate && dateStr == todayStr)
		if !shouldUpdateBase {
			continue
		}

		if mappedStatus == "completed" {
			if _, errC := s.queries.CompleteTask(ctx, sqlc.CompleteTaskParams{ID: t.ID, UserID: userID}); errC == nil {
				_, _ = s.queries.CancelFuturePlannedWorkSessionsByTask(ctx, sqlc.CancelFuturePlannedWorkSessionsByTaskParams{
					TaskID: t.ID,
					UserID: userID,
				})
				s.syncLinkedChecklistsOnTaskStatus(ctx, s.queries, userID, t.ID, "completed")
				if s.reminderCanceller != nil {
					s.reminderCanceller.CancelForTask(ctx, userID, t.ID)
				}
			}
		} else {
			if _, errR := s.queries.ReopenTask(ctx, sqlc.ReopenTaskParams{
				ID:     t.ID,
				UserID: userID,
				Status: mappedStatus,
			}); errR == nil {
				s.syncLinkedChecklistsOnTaskStatus(ctx, s.queries, userID, t.ID, mappedStatus)
			}
		}
	}
	return nil
}

func (s *Service) ListSessions(ctx context.Context, userID, taskID uuid.UUID) ([]WorkSessionDTO, error) {
	if _, err := s.queries.GetTaskByID(ctx, sqlc.GetTaskByIDParams{ID: taskID, UserID: userID}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrTaskNotFound
		}
		return nil, err
	}

	rows, err := s.queries.ListWorkSessionsByTask(ctx, sqlc.ListWorkSessionsByTaskParams{
		TaskID: taskID,
		UserID: userID,
	})
	if err != nil {
		return nil, err
	}

	out := make([]WorkSessionDTO, 0, len(rows))
	for _, r := range rows {
		out = append(out, ToWorkSessionDTO(r))
	}
	return out, nil
}

func ValidateWorkSessionWindow(startAt, endAt time.Time, status string) (string, []response.FieldError) {
	var errs []response.FieldError
	if startAt.IsZero() {
		errs = append(errs, response.FieldError{Field: "start_at", Message: "Waktu mulai sesi kerja wajib diisi."})
	}
	if endAt.IsZero() {
		errs = append(errs, response.FieldError{Field: "end_at", Message: "Waktu selesai sesi kerja wajib diisi."})
	}
	if !startAt.IsZero() && !endAt.IsZero() && !endAt.After(startAt) {
		errs = append(errs, response.FieldError{Field: "end_at", Message: "Waktu selesai harus setelah waktu mulai."})
	}

	st := strings.TrimSpace(status)
	if st == "" {
		st = "planned"
	} else if !isValidWorkSessionStatus(st) {
		errs = append(errs, response.FieldError{Field: "status", Message: "Status sesi kerja harus planned, completed, atau cancelled."})
	}

	return st, errs
}

func (s *Service) findOverlapWarnings(ctx context.Context, userID, excludeSessionID uuid.UUID, startAt, endAt time.Time, status string) ([]OverlapWarningDTO, error) {
	if status == "cancelled" {
		return []OverlapWarningDTO{}, nil
	}
	overlaps, err := s.queries.FindOverlappingWorkSessions(ctx, sqlc.FindOverlappingWorkSessionsParams{
		UserID:    userID,
		ExcludeID: excludeSessionID,
		StartAt:   startAt,
		EndAt:     endAt,
	})
	if err != nil {
		return nil, err
	}

	warnings := make([]OverlapWarningDTO, 0, len(overlaps))
	for _, ov := range overlaps {
		warnings = append(warnings, OverlapWarningDTO{
			SessionID: ov.ID,
			TaskID:    ov.TaskID,
			TaskTitle: ov.TaskTitle,
			StartAt:   ov.StartAt,
			EndAt:     ov.EndAt,
			Message:   fmt.Sprintf("Jadwal sesi ini tumpang tindih dengan sesi tugas \"%s\".", ov.TaskTitle),
		})
	}
	return warnings, nil
}

func (s *Service) CreateSession(ctx context.Context, userID, taskID uuid.UUID, req CreateWorkSessionRequest) (*WorkSessionResult, error) {
	if _, err := s.queries.GetTaskByID(ctx, sqlc.GetTaskByIDParams{ID: taskID, UserID: userID}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrTaskNotFound
		}
		return nil, err
	}

	status, errs := ValidateWorkSessionWindow(req.StartAt, req.EndAt, req.Status)
	if len(errs) > 0 {
		return nil, &ValidationError{Fields: errs}
	}

	sessionID, err := uuidutil.NewV7()
	if err != nil {
		return nil, err
	}

	warnings, err := s.findOverlapWarnings(ctx, userID, sessionID, req.StartAt, req.EndAt, status)
	if err != nil {
		return nil, err
	}

	created, err := s.queries.CreateWorkSession(ctx, sqlc.CreateWorkSessionParams{
		ID:      sessionID,
		TaskID:  taskID,
		UserID:  userID,
		StartAt: req.StartAt.UTC(),
		EndAt:   req.EndAt.UTC(),
		Status:  status,
		Notes:   sanitizeOptText(req.Notes),
	})
	if err != nil {
		return nil, err
	}

	return &WorkSessionResult{
		Session:  ToWorkSessionDTO(created),
		Warnings: warnings,
	}, nil
}

func (s *Service) UpdateSession(ctx context.Context, userID, sessionID uuid.UUID, req UpdateWorkSessionRequest) (*WorkSessionResult, error) {
	existing, err := s.queries.GetWorkSessionByID(ctx, sqlc.GetWorkSessionByIDParams{
		ID:     sessionID,
		UserID: userID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrWorkSessionNotFound
		}
		return nil, err
	}

	startAt := existing.StartAt
	if req.StartAt.Set && req.StartAt.Value != nil {
		startAt = *req.StartAt.Value
	}
	endAt := existing.EndAt
	if req.EndAt.Set && req.EndAt.Value != nil {
		endAt = *req.EndAt.Value
	}
	status := existing.Status
	if req.Status.Set && req.Status.Value != nil {
		status = *req.Status.Value
	}
	notes := existing.Notes
	if req.Notes.Set {
		notes = sanitizeOptText(req.Notes.Value)
	}

	validatedStatus, errs := ValidateWorkSessionWindow(startAt, endAt, status)
	if len(errs) > 0 {
		return nil, &ValidationError{Fields: errs}
	}

	warnings, err := s.findOverlapWarnings(ctx, userID, sessionID, startAt, endAt, validatedStatus)
	if err != nil {
		return nil, err
	}

	updated, err := s.queries.UpdateWorkSession(ctx, sqlc.UpdateWorkSessionParams{
		ID:      sessionID,
		UserID:  userID,
		StartAt: startAt.UTC(),
		EndAt:   endAt.UTC(),
		Status:  validatedStatus,
		Notes:   notes,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrWorkSessionNotFound
		}
		return nil, err
	}

	return &WorkSessionResult{
		Session:  ToWorkSessionDTO(updated),
		Warnings: warnings,
	}, nil
}

func (s *Service) DeleteSession(ctx context.Context, userID, sessionID uuid.UUID) error {
	affected, err := s.queries.DeleteWorkSession(ctx, sqlc.DeleteWorkSessionParams{
		ID:     sessionID,
		UserID: userID,
	})
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrWorkSessionNotFound
	}
	return nil
}

func (s *Service) CreateChecklistItem(ctx context.Context, userID, taskID uuid.UUID, req CreateChecklistItemRequest) (*ChecklistItemDTO, error) {
	trimmed := strings.TrimSpace(req.Title)
	if trimmed == "" {
		return nil, &ValidationError{
			Fields: []response.FieldError{{Field: "title", Message: "Judul subtask wajib diisi."}},
		}
	}
	if len([]rune(trimmed)) > 255 {
		return nil, &ValidationError{
			Fields: []response.FieldError{{Field: "title", Message: "Judul subtask maksimal 255 karakter."}},
		}
	}

	itemID, err := uuidutil.NewV7()
	if err != nil {
		return nil, err
	}

	var pos int32
	if req.Position != nil {
		pos = *req.Position
	}

	created, err := s.queries.CreateChecklistItem(ctx, sqlc.CreateChecklistItemParams{
		ID:          itemID,
		TaskID:      taskID,
		Title:       trimmed,
		IsCompleted: req.IsCompleted,
		Position:    pos,
		UserID:      userID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrTaskNotFound
		}
		return nil, err
	}

	dto := ToChecklistItemDTO(created)
	return &dto, nil
}

func (s *Service) UpdateChecklistItem(ctx context.Context, userID, itemID uuid.UUID, req UpdateChecklistItemRequest) (*ChecklistItemDTO, error) {
	existing, err := s.queries.GetChecklistItemByID(ctx, sqlc.GetChecklistItemByIDParams{
		ID:     itemID,
		UserID: userID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrChecklistNotFound
		}
		return nil, err
	}

	title := existing.Title
	if req.Title.Set {
		if req.Title.Value == nil || strings.TrimSpace(*req.Title.Value) == "" {
			return nil, &ValidationError{
				Fields: []response.FieldError{{Field: "title", Message: "Judul subtask wajib diisi."}},
			}
		}
		title = strings.TrimSpace(*req.Title.Value)
	}

	isCompleted := existing.IsCompleted
	if req.IsCompleted.Set && req.IsCompleted.Value != nil {
		isCompleted = *req.IsCompleted.Value
	}

	position := existing.Position
	if req.Position.Set && req.Position.Value != nil {
		position = *req.Position.Value
	}

	updated, err := s.queries.UpdateChecklistItem(ctx, sqlc.UpdateChecklistItemParams{
		ID:          itemID,
		UserID:      userID,
		Title:       title,
		IsCompleted: isCompleted,
		Position:    position,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrChecklistNotFound
		}
		return nil, err
	}

	dto := ToChecklistItemDTO(updated)
	return &dto, nil
}

func (s *Service) DeleteChecklistItem(ctx context.Context, userID, itemID uuid.UUID) error {
	affected, err := s.queries.DeleteChecklistItem(ctx, sqlc.DeleteChecklistItemParams{
		ID:     itemID,
		UserID: userID,
	})
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrChecklistNotFound
	}
	return nil
}

func (s *Service) verifyGoalAndMilestone(ctx context.Context, userID uuid.UUID, goalID, milestoneID *uuid.UUID) (uuid.NullUUID, uuid.NullUUID, []response.FieldError, error) {
	var errs []response.FieldError
	var goalNull, msNull uuid.NullUUID

	if milestoneID != nil && goalID == nil {
		errs = append(errs, response.FieldError{Field: "milestone_id", Message: "Pilih Goal terlebih dahulu sebelum memilih Milestone."})
	}

	if goalID != nil {
		if _, err := s.queries.GetGoalByID(ctx, sqlc.GetGoalByIDParams{ID: *goalID, UserID: userID}); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				errs = append(errs, response.FieldError{Field: "goal_id", Message: "Goal tidak ditemukan."})
			} else {
				return goalNull, msNull, nil, err
			}
		} else {
			goalNull = uuid.NullUUID{UUID: *goalID, Valid: true}
		}
	}

	if milestoneID != nil && goalNull.Valid {
		ms, err := s.queries.GetMilestoneByID(ctx, sqlc.GetMilestoneByIDParams{ID: *milestoneID, UserID: userID})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				errs = append(errs, response.FieldError{Field: "milestone_id", Message: "Milestone tidak ditemukan."})
			} else {
				return goalNull, msNull, nil, err
			}
		} else if ms.GoalID != *goalID {
			errs = append(errs, response.FieldError{Field: "milestone_id", Message: "Milestone harus milik Goal yang dipilih."})
		} else {
			msNull = uuid.NullUUID{UUID: *milestoneID, Valid: true}
		}
	}

	return goalNull, msNull, errs, nil
}

func (s *Service) syncLinkedChecklistsOnTaskStatus(ctx context.Context, q sqlc.Querier, userID, taskID uuid.UUID, taskStatus string) {
	if taskStatus == "cancelled" {
		reason := "task_cancelled"
		_ = q.AutoUnlinkMonthlyChecklistsByTask(ctx, sqlc.AutoUnlinkMonthlyChecklistsByTaskParams{
			LinkedTaskID:   uuid.NullUUID{UUID: taskID, Valid: true},
			UserID:         userID,
			UnlinkedReason: &reason,
		})
		return
	}

	var checkStatus string
	switch taskStatus {
	case "completed":
		checkStatus = "completed"
	case "in_progress":
		checkStatus = "in_progress"
	default:
		checkStatus = "pending"
	}
	_ = q.SyncMonthlyChecklistsByTaskStatus(ctx, sqlc.SyncMonthlyChecklistsByTaskStatusParams{
		LinkedTaskID: uuid.NullUUID{UUID: taskID, Valid: true},
		UserID:       userID,
		Status:       checkStatus,
	})
}

func (s *Service) ConvertToGoal(ctx context.Context, userID, taskID uuid.UUID, req ConvertToGoalRequest) (*ConvertToGoalResultDTO, error) {
	execConvert := func(q sqlc.Querier) (*ConvertToGoalResultDTO, error) {
		taskRow, err := q.GetTaskByID(ctx, sqlc.GetTaskByIDParams{ID: taskID, UserID: userID})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, ErrTaskNotFound
			}
			return nil, err
		}

		title := taskRow.Title
		if req.Title != nil && strings.TrimSpace(*req.Title) != "" {
			title = strings.TrimSpace(*req.Title)
		}
		if len([]rune(title)) > 200 {
			title = string([]rune(title)[:200])
		}

		goalType := strings.ToLower(strings.TrimSpace(req.GoalType))
		if goalType == "" {
			goalType = "custom"
		}
		if goalType != "yearly" && goalType != "semester" && goalType != "monthly" && goalType != "weekly" && goalType != "custom" {
			return nil, &ValidationError{
				Fields: []response.FieldError{{Field: "goal_type", Message: "Jenis goal tidak valid."}},
			}
		}

		mode := strings.ToLower(strings.TrimSpace(req.ProgressMode))
		if mode == "" {
			mode = "milestone"
		}
		if mode != "milestone" && mode != "numeric" && mode != "manual" {
			return nil, &ValidationError{
				Fields: []response.FieldError{{Field: "progress_mode", Message: "Mode progres tidak valid."}},
			}
		}

		targetDate := taskRow.DueDate
		if req.TargetDate != nil {
			parsed, errD := parsePGDate(req.TargetDate)
			if errD != nil {
				return nil, &ValidationError{
					Fields: []response.FieldError{{Field: "target_date", Message: "Format tanggal target harus YYYY-MM-DD."}},
				}
			}
			targetDate = parsed
		}

		goalID, err := uuidutil.NewV7()
		if err != nil {
			return nil, err
		}

		createdGoal, err := q.CreateGoal(ctx, sqlc.CreateGoalParams{
			ID:           goalID,
			UserID:       userID,
			CategoryID:   taskRow.CategoryID,
			Title:        title,
			Description:  taskRow.Description,
			GoalType:     goalType,
			TargetDate:   targetDate,
			Status:       "not_started",
			ProgressMode: mode,
		})
		if err != nil {
			return nil, err
		}

		if _, err := q.ArchiveTask(ctx, sqlc.ArchiveTaskParams{ID: taskID, UserID: userID, Archived: true}); err != nil {
			return nil, err
		}
		if _, err := q.SoftDeleteTask(ctx, sqlc.SoftDeleteTaskParams{ID: taskID, UserID: userID}); err != nil {
			return nil, err
		}
		reason := "task_deleted"
		_ = q.AutoUnlinkMonthlyChecklistsByTask(ctx, sqlc.AutoUnlinkMonthlyChecklistsByTaskParams{
			LinkedTaskID:   uuid.NullUUID{UUID: taskID, Valid: true},
			UserID:         userID,
			UnlinkedReason: &reason,
		})

		return &ConvertToGoalResultDTO{
			GoalID:       createdGoal.ID,
			Title:        createdGoal.Title,
			GoalType:     createdGoal.GoalType,
			ProgressMode: createdGoal.ProgressMode,
			Status:       createdGoal.Status,
		}, nil
	}

	if s.pool != nil {
		tx, errTx := s.pool.Begin(ctx)
		if errTx != nil {
			return nil, errTx
		}
		defer func() { _ = tx.Rollback(ctx) }()
		res, err := execConvert(sqlc.New(tx))
		if err != nil {
			return nil, err
		}
		if errCommit := tx.Commit(ctx); errCommit != nil {
			return nil, errCommit
		}
		if s.reminderCanceller != nil {
			s.reminderCanceller.CancelForTask(ctx, userID, taskID)
		}
		return res, nil
	}
	res, err := execConvert(s.queries)
	if err == nil && s.reminderCanceller != nil {
		s.reminderCanceller.CancelForTask(ctx, userID, taskID)
	}
	return res, err
}

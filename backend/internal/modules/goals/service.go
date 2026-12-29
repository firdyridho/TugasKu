package goals

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/firdyridho/pleriva/backend/internal/db/sqlc"
	"github.com/firdyridho/pleriva/backend/internal/shared/response"
	uuidutil "github.com/firdyridho/pleriva/backend/internal/shared/uuid"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

var (
	ErrGoalNotFound      = errors.New("goal not found")
	ErrMilestoneNotFound = errors.New("milestone not found")
)

type ValidationError struct {
	Fields []response.FieldError
}

func (v *ValidationError) Error() string {
	return "validation failed"
}

type Service struct {
	queries sqlc.Querier
}

func NewService(queries sqlc.Querier) *Service {
	return &Service{queries: queries}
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

func isValidGoalType(t string) bool {
	return t == "yearly" || t == "semester" || t == "monthly" || t == "weekly" || t == "custom"
}

func isValidGoalStatus(s string) bool {
	return s == "not_started" || s == "in_progress" || s == "completed" || s == "on_hold" || s == "cancelled"
}

func isValidProgressMode(m string) bool {
	return m == "milestone" || m == "numeric" || m == "manual"
}

func isValidMilestoneStatus(s string) bool {
	return s == "pending" || s == "completed" || s == "cancelled" || s == "archived"
}

func parseOptPGDate(raw *string) (pgtype.Date, error) {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return pgtype.Date{Valid: false}, nil
	}
	parsed, err := time.Parse("2006-01-02", strings.TrimSpace(*raw))
	if err != nil {
		return pgtype.Date{}, err
	}
	return pgtype.Date{Time: parsed, Valid: true}, nil
}

func ValidateGoalSpec(title, goalType, status, progressMode string, startDate, targetDate pgtype.Date, currentVal float64, targetVal *float64, manual int16) []response.FieldError {
	var errs []response.FieldError
	trimmed := strings.TrimSpace(title)
	if trimmed == "" {
		errs = append(errs, response.FieldError{Field: "title", Message: "Judul goal wajib diisi."})
	} else if len([]rune(trimmed)) > 200 {
		errs = append(errs, response.FieldError{Field: "title", Message: "Judul goal maksimal 200 karakter."})
	}
	if !isValidGoalType(goalType) {
		errs = append(errs, response.FieldError{Field: "goal_type", Message: "Jenis goal tidak valid."})
	}
	if !isValidGoalStatus(status) {
		errs = append(errs, response.FieldError{Field: "status", Message: "Status goal tidak valid."})
	}
	if !isValidProgressMode(progressMode) {
		errs = append(errs, response.FieldError{Field: "progress_mode", Message: "Mode progres harus milestone, numeric, atau manual."})
	}
	if startDate.Valid && targetDate.Valid && targetDate.Time.Before(startDate.Time) {
		errs = append(errs, response.FieldError{Field: "target_date", Message: "Tanggal target tidak boleh sebelum tanggal mulai."})
	}
	if currentVal < 0 {
		errs = append(errs, response.FieldError{Field: "current_value", Message: "Nilai saat ini tidak boleh negatif."})
	}
	if progressMode == "numeric" {
		if targetVal == nil || *targetVal <= 0 {
			errs = append(errs, response.FieldError{Field: "target_value", Message: "Target numerik (> 0) wajib diisi untuk mode numeric."})
		}
	} else if targetVal != nil && *targetVal <= 0 {
		errs = append(errs, response.FieldError{Field: "target_value", Message: "Target numerik harus lebih dari 0."})
	}
	if manual < 0 || manual > 100 {
		errs = append(errs, response.FieldError{Field: "manual_progress", Message: "Progres manual harus antara 0 sampai 100%."})
	}
	return errs
}

func (s *Service) verifyParentGoal(ctx context.Context, userID uuid.UUID, selfID uuid.UUID, existingChildCount int64, parentID *uuid.UUID) (uuid.NullUUID, *response.FieldError, error) {
	if parentID == nil {
		return uuid.NullUUID{Valid: false}, nil, nil
	}
	if selfID != uuid.Nil && *parentID == selfID {
		return uuid.NullUUID{}, &response.FieldError{Field: "parent_goal_id", Message: "Goal tidak boleh menjadi induk bagi dirinya sendiri."}, nil
	}
	if existingChildCount > 0 {
		return uuid.NullUUID{}, &response.FieldError{Field: "parent_goal_id", Message: "Goal yang sudah memiliki sub-goal tidak dapat dijadikan sub-goal (maksimal 2 tingkat)."}, nil
	}
	parent, err := s.queries.GetGoalByID(ctx, sqlc.GetGoalByIDParams{ID: *parentID, UserID: userID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return uuid.NullUUID{}, &response.FieldError{Field: "parent_goal_id", Message: "Parent goal tidak ditemukan."}, nil
		}
		return uuid.NullUUID{}, nil, err
	}
	if parent.ParentGoalID.Valid {
		return uuid.NullUUID{}, &response.FieldError{Field: "parent_goal_id", Message: "Hierarki goal dibatasi maksimal 2 tingkat (Parent -> Child)."}, nil
	}
	return uuid.NullUUID{UUID: *parentID, Valid: true}, nil, nil
}

func (s *Service) verifyCategoryOwnership(ctx context.Context, userID uuid.UUID, catID *uuid.UUID) (uuid.NullUUID, *response.FieldError, error) {
	if catID == nil {
		return uuid.NullUUID{Valid: false}, nil, nil
	}
	if _, err := s.queries.GetCategoryByID(ctx, sqlc.GetCategoryByIDParams{ID: *catID, UserID: userID}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return uuid.NullUUID{}, &response.FieldError{Field: "category_id", Message: "Kategori tidak ditemukan."}, nil
		}
		return uuid.NullUUID{}, nil, err
	}
	return uuid.NullUUID{UUID: *catID, Valid: true}, nil, nil
}

func (s *Service) List(ctx context.Context, userID uuid.UUID, includeArchived bool, statusFilter, goalType, search string) ([]GoalDTO, error) {
	var statusPtr, typePtr, searchPtr *string
	if v := strings.ToLower(strings.TrimSpace(statusFilter)); v != "" && v != "all" {
		statusPtr = &v
	}
	if v := strings.ToLower(strings.TrimSpace(goalType)); v != "" && v != "all" {
		typePtr = &v
	}
	if v := strings.TrimSpace(search); v != "" {
		searchPtr = &v
	}

	rows, err := s.queries.ListGoalsByUser(ctx, sqlc.ListGoalsByUserParams{
		UserID:          userID,
		IncludeArchived: &includeArchived,
		StatusFilter:    statusPtr,
		GoalTypeFilter:  typePtr,
		SearchQuery:     searchPtr,
	})
	if err != nil {
		return nil, err
	}
	out := make([]GoalDTO, 0, len(rows))
	for _, r := range rows {
		out = append(out, GoalFromRow(r))
	}
	return out, nil
}

func (s *Service) Create(ctx context.Context, userID uuid.UUID, req CreateGoalRequest) (*GoalDTO, error) {
	goalType := strings.ToLower(strings.TrimSpace(req.GoalType))
	if goalType == "" {
		goalType = "custom"
	}
	status := strings.ToLower(strings.TrimSpace(req.Status))
	if status == "" {
		status = "not_started"
	}
	mode := strings.ToLower(strings.TrimSpace(req.ProgressMode))
	if mode == "" {
		mode = "milestone"
	}

	var errs []response.FieldError
	startDate, errS := parseOptPGDate(req.StartDate)
	if errS != nil {
		errs = append(errs, response.FieldError{Field: "start_date", Message: "Format start_date harus YYYY-MM-DD."})
	}
	targetDate, errT := parseOptPGDate(req.TargetDate)
	if errT != nil {
		errs = append(errs, response.FieldError{Field: "target_date", Message: "Format target_date harus YYYY-MM-DD."})
	}

	curVal := 0.0
	if req.CurrentValue != nil {
		curVal = *req.CurrentValue
	}
	var manual int16
	if req.ManualProgress != nil {
		manual = *req.ManualProgress
	}

	errs = append(errs, ValidateGoalSpec(req.Title, goalType, status, mode, startDate, targetDate, curVal, req.TargetValue, manual)...)

	parentNull, parentErr, err := s.verifyParentGoal(ctx, userID, uuid.Nil, 0, req.ParentGoalID)
	if err != nil {
		return nil, err
	}
	if parentErr != nil {
		errs = append(errs, *parentErr)
	}

	catNull, catErr, err := s.verifyCategoryOwnership(ctx, userID, req.CategoryID)
	if err != nil {
		return nil, err
	}
	if catErr != nil {
		errs = append(errs, *catErr)
	}

	if len(errs) > 0 {
		return nil, &ValidationError{Fields: errs}
	}

	id, err := uuidutil.NewV7()
	if err != nil {
		return nil, err
	}
	created, err := s.queries.CreateGoal(ctx, sqlc.CreateGoalParams{
		ID:             id,
		UserID:         userID,
		ParentGoalID:   parentNull,
		CategoryID:     catNull,
		Title:          strings.TrimSpace(req.Title),
		Description:    sanitizeOptText(req.Description),
		GoalType:       goalType,
		StartDate:      startDate,
		TargetDate:     targetDate,
		Status:         status,
		ProgressMode:   mode,
		CurrentValue:   curVal,
		TargetValue:    req.TargetValue,
		ManualProgress: manual,
	})
	if err != nil {
		return nil, err
	}

	row, err := s.queries.GetGoalByID(ctx, sqlc.GetGoalByIDParams{ID: created.ID, UserID: userID})
	if err != nil {
		return nil, err
	}
	dto := GoalFromRow(row)
	return &dto, nil
}

func (s *Service) GetDetail(ctx context.Context, userID, goalID uuid.UUID) (*GoalDetailDTO, error) {
	row, err := s.queries.GetGoalByID(ctx, sqlc.GetGoalByIDParams{ID: goalID, UserID: userID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrGoalNotFound
		}
		return nil, err
	}

	msRows, err := s.queries.ListMilestonesByGoal(ctx, sqlc.ListMilestonesByGoalParams{GoalID: goalID, UserID: userID})
	if err != nil {
		return nil, err
	}
	milestones := make([]MilestoneDTO, 0, len(msRows))
	for _, m := range msRows {
		milestones = append(milestones, MilestoneFromModel(m))
	}

	childRows, err := s.queries.ListChildGoals(ctx, sqlc.ListChildGoalsParams{
		ParentGoalID: uuid.NullUUID{UUID: goalID, Valid: true},
		UserID:       userID,
	})
	if err != nil {
		return nil, err
	}
	children := make([]GoalDTO, 0, len(childRows))
	for _, c := range childRows {
		children = append(children, GoalFromRow(c))
	}

	allMode := "active"
	taskRows, err := s.queries.ListTasksByUser(ctx, sqlc.ListTasksByUserParams{
		UserID:       userID,
		Limit:        100,
		Offset:       0,
		ArchivedMode: &allMode,
		GoalFilter:   uuid.NullUUID{UUID: goalID, Valid: true},
	})
	if err != nil {
		return nil, err
	}
	linkedTasks := make([]LinkedTaskSummaryDTO, 0, len(taskRows))
	for _, t := range taskRows {
		linkedTasks = append(linkedTasks, LinkedTaskSummaryDTO{
			ID:             t.ID,
			Title:          t.Title,
			Status:         t.Status,
			Priority:       t.Priority,
			MilestoneID:    nullUUIDPtr(t.MilestoneID),
			MilestoneTitle: t.MilestoneTitle,
			DueDate:        pgDatePtr(t.DueDate),
			DueAt:          t.DueAt,
		})
	}

	return &GoalDetailDTO{
		GoalDTO:     GoalFromRow(row),
		Milestones:  milestones,
		ChildGoals:  children,
		LinkedTasks: linkedTasks,
	}, nil
}

func (s *Service) Update(ctx context.Context, userID, goalID uuid.UUID, req UpdateGoalRequest) (*GoalDTO, error) {
	existing, err := s.queries.GetGoalByID(ctx, sqlc.GetGoalByIDParams{ID: goalID, UserID: userID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrGoalNotFound
		}
		return nil, err
	}

	var errs []response.FieldError
	title := existing.Title
	if req.Title.Set {
		if req.Title.Value == nil {
			title = ""
		} else {
			title = *req.Title.Value
		}
	}
	desc := existing.Description
	if req.Description.Set {
		desc = sanitizeOptText(req.Description.Value)
	}
	goalType := existing.GoalType
	if req.GoalType.Set && req.GoalType.Value != nil {
		goalType = strings.ToLower(strings.TrimSpace(*req.GoalType.Value))
	}
	status := existing.Status
	if req.Status.Set && req.Status.Value != nil {
		status = strings.ToLower(strings.TrimSpace(*req.Status.Value))
	}
	mode := existing.ProgressMode
	if req.ProgressMode.Set && req.ProgressMode.Value != nil {
		mode = strings.ToLower(strings.TrimSpace(*req.ProgressMode.Value))
	}
	startDate := existing.StartDate
	if req.StartDate.Set {
		parsed, errD := parseOptPGDate(req.StartDate.Value)
		if errD != nil {
			errs = append(errs, response.FieldError{Field: "start_date", Message: "Format start_date harus YYYY-MM-DD."})
		} else {
			startDate = parsed
		}
	}
	targetDate := existing.TargetDate
	if req.TargetDate.Set {
		parsed, errD := parseOptPGDate(req.TargetDate.Value)
		if errD != nil {
			errs = append(errs, response.FieldError{Field: "target_date", Message: "Format target_date harus YYYY-MM-DD."})
		} else {
			targetDate = parsed
		}
	}
	curVal := existing.CurrentValue
	if req.CurrentValue.Set && req.CurrentValue.Value != nil {
		curVal = *req.CurrentValue.Value
	}
	targetVal := existing.TargetValue
	if req.TargetValue.Set {
		targetVal = req.TargetValue.Value
	}
	manual := existing.ManualProgress
	if req.ManualProgress.Set && req.ManualProgress.Value != nil {
		manual = *req.ManualProgress.Value
	}

	parentNull := existing.ParentGoalID
	if req.ParentGoalID.Set {
		var pErr *response.FieldError
		parentNull, pErr, err = s.verifyParentGoal(ctx, userID, goalID, existing.ChildCount, req.ParentGoalID.Value)
		if err != nil {
			return nil, err
		}
		if pErr != nil {
			errs = append(errs, *pErr)
		}
	}

	catNull := existing.CategoryID
	if req.CategoryID.Set {
		var cErr *response.FieldError
		catNull, cErr, err = s.verifyCategoryOwnership(ctx, userID, req.CategoryID.Value)
		if err != nil {
			return nil, err
		}
		if cErr != nil {
			errs = append(errs, *cErr)
		}
	}

	errs = append(errs, ValidateGoalSpec(title, goalType, status, mode, startDate, targetDate, curVal, targetVal, manual)...)
	if len(errs) > 0 {
		return nil, &ValidationError{Fields: errs}
	}

	if _, err := s.queries.UpdateGoal(ctx, sqlc.UpdateGoalParams{
		ID:             goalID,
		UserID:         userID,
		ParentGoalID:   parentNull,
		CategoryID:     catNull,
		Title:          strings.TrimSpace(title),
		Description:    desc,
		GoalType:       goalType,
		StartDate:      startDate,
		TargetDate:     targetDate,
		Status:         status,
		ProgressMode:   mode,
		CurrentValue:   curVal,
		TargetValue:    targetVal,
		ManualProgress: manual,
	}); err != nil {
		return nil, err
	}

	row, err := s.queries.GetGoalByID(ctx, sqlc.GetGoalByIDParams{ID: goalID, UserID: userID})
	if err != nil {
		return nil, err
	}
	dto := GoalFromRow(row)
	return &dto, nil
}

func (s *Service) Archive(ctx context.Context, userID, goalID uuid.UUID, archived bool) (*GoalDTO, error) {
	if _, err := s.queries.ArchiveGoal(ctx, sqlc.ArchiveGoalParams{ID: goalID, UserID: userID, Archived: archived}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrGoalNotFound
		}
		return nil, err
	}
	row, err := s.queries.GetGoalByID(ctx, sqlc.GetGoalByIDParams{ID: goalID, UserID: userID})
	if err != nil {
		return nil, err
	}
	dto := GoalFromRow(row)
	return &dto, nil
}

func (s *Service) Delete(ctx context.Context, userID, goalID uuid.UUID) error {
	rows, err := s.queries.SoftDeleteGoal(ctx, sqlc.SoftDeleteGoalParams{ID: goalID, UserID: userID})
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrGoalNotFound
	}
	return nil
}

// Milestones

func (s *Service) CreateMilestone(ctx context.Context, userID, goalID uuid.UUID, req CreateMilestoneRequest) (*MilestoneDTO, error) {
	if _, err := s.queries.GetGoalByID(ctx, sqlc.GetGoalByIDParams{ID: goalID, UserID: userID}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrGoalNotFound
		}
		return nil, err
	}

	var errs []response.FieldError
	title := strings.TrimSpace(req.Title)
	if title == "" {
		errs = append(errs, response.FieldError{Field: "title", Message: "Judul milestone wajib diisi."})
	} else if len([]rune(title)) > 200 {
		errs = append(errs, response.FieldError{Field: "title", Message: "Judul milestone maksimal 200 karakter."})
	}

	status := strings.ToLower(strings.TrimSpace(req.Status))
	if status == "" {
		status = "pending"
	} else if !isValidMilestoneStatus(status) {
		errs = append(errs, response.FieldError{Field: "status", Message: "Status milestone tidak valid."})
	}

	targetDate, errD := parseOptPGDate(req.TargetDate)
	if errD != nil {
		errs = append(errs, response.FieldError{Field: "target_date", Message: "Format tanggal milestone harus YYYY-MM-DD."})
	}
	if len(errs) > 0 {
		return nil, &ValidationError{Fields: errs}
	}

	id, err := uuidutil.NewV7()
	if err != nil {
		return nil, err
	}
	var pos int32
	if req.Position != nil {
		pos = *req.Position
	}
	created, err := s.queries.CreateGoalMilestone(ctx, sqlc.CreateGoalMilestoneParams{
		ID:         id,
		UserID:     userID,
		GoalID:     goalID,
		Title:      title,
		TargetDate: targetDate,
		Status:     status,
		Position:   pos,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrGoalNotFound
		}
		return nil, err
	}
	dto := MilestoneFromModel(created)
	return &dto, nil
}

func (s *Service) UpdateMilestone(ctx context.Context, userID, milestoneID uuid.UUID, req UpdateMilestoneRequest) (*MilestoneDTO, error) {
	existing, err := s.queries.GetMilestoneByID(ctx, sqlc.GetMilestoneByIDParams{ID: milestoneID, UserID: userID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrMilestoneNotFound
		}
		return nil, err
	}

	var errs []response.FieldError
	title := existing.Title
	if req.Title.Set {
		if req.Title.Value == nil || strings.TrimSpace(*req.Title.Value) == "" {
			errs = append(errs, response.FieldError{Field: "title", Message: "Judul milestone wajib diisi."})
		} else if len([]rune(strings.TrimSpace(*req.Title.Value))) > 200 {
			errs = append(errs, response.FieldError{Field: "title", Message: "Judul milestone maksimal 200 karakter."})
		} else {
			title = strings.TrimSpace(*req.Title.Value)
		}
	}

	targetDate := existing.TargetDate
	if req.TargetDate.Set {
		parsed, errD := parseOptPGDate(req.TargetDate.Value)
		if errD != nil {
			errs = append(errs, response.FieldError{Field: "target_date", Message: "Format tanggal milestone harus YYYY-MM-DD."})
		} else {
			targetDate = parsed
		}
	}

	status := existing.Status
	if req.Status.Set {
		if req.Status.Value == nil || !isValidMilestoneStatus(strings.ToLower(strings.TrimSpace(*req.Status.Value))) {
			errs = append(errs, response.FieldError{Field: "status", Message: "Status milestone tidak valid."})
		} else {
			status = strings.ToLower(strings.TrimSpace(*req.Status.Value))
		}
	}

	pos := existing.Position
	if req.Position.Set && req.Position.Value != nil {
		pos = *req.Position.Value
	}

	if len(errs) > 0 {
		return nil, &ValidationError{Fields: errs}
	}

	updated, err := s.queries.UpdateGoalMilestone(ctx, sqlc.UpdateGoalMilestoneParams{
		ID:         milestoneID,
		UserID:     userID,
		Title:      title,
		TargetDate: targetDate,
		Status:     status,
		Position:   pos,
	})
	if err != nil {
		return nil, err
	}
	dto := MilestoneFromModel(updated)
	return &dto, nil
}

func (s *Service) DeleteMilestone(ctx context.Context, userID, milestoneID uuid.UUID) error {
	rows, err := s.queries.DeleteGoalMilestone(ctx, sqlc.DeleteGoalMilestoneParams{ID: milestoneID, UserID: userID})
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrMilestoneNotFound
	}
	return nil
}

package monthly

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
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrSectionNotFound   = errors.New("monthly section not found")
	ErrGoalNotFound      = errors.New("monthly goal not found")
	ErrChecklistNotFound = errors.New("monthly checklist item not found")
)

type ValidationError struct {
	Fields []response.FieldError
}

func (v *ValidationError) Error() string {
	return "validation failed"
}

type Service struct {
	pool    *pgxpool.Pool
	queries sqlc.Querier
}

func NewService(pool *pgxpool.Pool, queries sqlc.Querier) *Service {
	return &Service{pool: pool, queries: queries}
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

func ValidateYearMonth(year int, month int) (int16, int16, []response.FieldError) {
	var errs []response.FieldError
	if year < 2000 || year > 2100 {
		errs = append(errs, response.FieldError{Field: "year", Message: "Tahun harus antara 2000 dan 2100."})
	}
	if month < 1 || month > 12 {
		errs = append(errs, response.FieldError{Field: "month", Message: "Bulan harus antara 1 dan 12."})
	}
	return int16(year), int16(month), errs
}

func isValidGoalStatus(s string) bool {
	return s == "active" || s == "completed" || s == "archived" || s == "cancelled"
}

func isValidChecklistStatus(s string) bool {
	return s == "pending" || s == "in_progress" || s == "completed" || s == "cancelled" || s == "archived"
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

// ensurePlan creates the monthly_plans row lazily ONLY when first content is added.
func (s *Service) ensurePlan(ctx context.Context, q sqlc.Querier, userID uuid.UUID, year, month int16, initialFocus *string) (sqlc.MonthlyPlan, error) {
	plan, err := q.GetMonthlyPlanByYearMonth(ctx, sqlc.GetMonthlyPlanByYearMonthParams{
		UserID: userID,
		Year:   year,
		Month:  month,
	})
	if err == nil {
		return plan, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return sqlc.MonthlyPlan{}, err
	}

	id, err := uuidutil.NewV7()
	if err != nil {
		return sqlc.MonthlyPlan{}, err
	}
	return q.UpsertMonthlyPlan(ctx, sqlc.UpsertMonthlyPlanParams{
		ID:        id,
		UserID:    userID,
		Year:      year,
		Month:     month,
		MainFocus: initialFocus,
	})
}

func (s *Service) GetPlan(ctx context.Context, userID uuid.UUID, year, month int) (*MonthlyPlanDTO, error) {
	y, m, errs := ValidateYearMonth(year, month)
	if len(errs) > 0 {
		return nil, &ValidationError{Fields: errs}
	}

	plan, err := s.queries.GetMonthlyPlanByYearMonth(ctx, sqlc.GetMonthlyPlanByYearMonthParams{
		UserID: userID,
		Year:   y,
		Month:  m,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// Lazy Creation: return clean empty view without writing to PostgreSQL.
			return &MonthlyPlanDTO{
				Year:     y,
				Month:    m,
				Exists:   false,
				Sections: []MonthlySectionDTO{},
				Goals:    []MonthlyGoalDTO{},
			}, nil
		}
		return nil, err
	}

	return s.hydratePlan(ctx, userID, plan)
}

func (s *Service) hydratePlan(ctx context.Context, userID uuid.UUID, plan sqlc.MonthlyPlan) (*MonthlyPlanDTO, error) {
	secRows, err := s.queries.ListMonthlyPlanSections(ctx, sqlc.ListMonthlyPlanSectionsParams{
		MonthlyPlanID: plan.ID,
		UserID:        userID,
	})
	if err != nil {
		return nil, err
	}
	sections := make([]MonthlySectionDTO, 0, len(secRows))
	for _, sec := range secRows {
		sections = append(sections, MonthlySectionDTO{
			ID:            sec.ID,
			MonthlyPlanID: sec.MonthlyPlanID,
			Title:         sec.Title,
			Position:      sec.Position,
		})
	}

	goalRows, err := s.queries.ListMonthlyGoalsByPlan(ctx, sqlc.ListMonthlyGoalsByPlanParams{
		MonthlyPlanID: plan.ID,
		UserID:        userID,
	})
	if err != nil {
		return nil, err
	}

	itemRows, err := s.queries.ListMonthlyChecklistItemsByPlan(ctx, sqlc.ListMonthlyChecklistItemsByPlanParams{
		MonthlyPlanID: plan.ID,
		UserID:        userID,
	})
	if err != nil {
		return nil, err
	}

	itemsByGoal := make(map[uuid.UUID][]MonthlyChecklistItemDTO)
	for _, it := range itemRows {
		itemsByGoal[it.MonthlyGoalID] = append(itemsByGoal[it.MonthlyGoalID], ChecklistFromRow(it))
	}

	goals := make([]MonthlyGoalDTO, 0, len(goalRows))
	for _, g := range goalRows {
		goals = append(goals, GoalFromRow(g, itemsByGoal[g.ID]))
	}

	created := plan.CreatedAt
	updated := plan.UpdatedAt
	return &MonthlyPlanDTO{
		ID:        plan.ID,
		Year:      plan.Year,
		Month:     plan.Month,
		MainFocus: plan.MainFocus,
		Exists:    true,
		Sections:  sections,
		Goals:     goals,
		CreatedAt: &created,
		UpdatedAt: &updated,
	}, nil
}

func (s *Service) UpdatePlan(ctx context.Context, userID uuid.UUID, year, month int, req UpdateMonthlyPlanRequest) (*MonthlyPlanDTO, error) {
	y, m, errs := ValidateYearMonth(year, month)
	if len(errs) > 0 {
		return nil, &ValidationError{Fields: errs}
	}

	var focus *string
	if req.MainFocus.Set {
		focus = sanitizeOptText(req.MainFocus.Value)
	}

	plan, err := s.ensurePlan(ctx, s.queries, userID, y, m, focus)
	if err != nil {
		return nil, err
	}

	if req.MainFocus.Set {
		updated, errUpd := s.queries.UpdateMonthlyPlanFocus(ctx, sqlc.UpdateMonthlyPlanFocusParams{
			UserID:    userID,
			Year:      y,
			Month:     m,
			MainFocus: focus,
		})
		if errUpd != nil {
			return nil, errUpd
		}
		plan = updated
	}

	return s.hydratePlan(ctx, userID, plan)
}

// Sections

func (s *Service) ListSections(ctx context.Context, userID uuid.UUID, year, month int) ([]MonthlySectionDTO, error) {
	y, m, errs := ValidateYearMonth(year, month)
	if len(errs) > 0 {
		return nil, &ValidationError{Fields: errs}
	}
	plan, err := s.queries.GetMonthlyPlanByYearMonth(ctx, sqlc.GetMonthlyPlanByYearMonthParams{UserID: userID, Year: y, Month: m})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return []MonthlySectionDTO{}, nil
		}
		return nil, err
	}
	rows, err := s.queries.ListMonthlyPlanSections(ctx, sqlc.ListMonthlyPlanSectionsParams{MonthlyPlanID: plan.ID, UserID: userID})
	if err != nil {
		return nil, err
	}
	out := make([]MonthlySectionDTO, 0, len(rows))
	for _, r := range rows {
		out = append(out, MonthlySectionDTO{ID: r.ID, MonthlyPlanID: r.MonthlyPlanID, Title: r.Title, Position: r.Position})
	}
	return out, nil
}

func (s *Service) CreateSection(ctx context.Context, userID uuid.UUID, year, month int, req CreateSectionRequest) (*MonthlySectionDTO, error) {
	y, m, errs := ValidateYearMonth(year, month)
	title := strings.TrimSpace(req.Title)
	if title == "" {
		errs = append(errs, response.FieldError{Field: "title", Message: "Judul bagian rencana bulanan wajib diisi."})
	} else if len([]rune(title)) > 120 {
		errs = append(errs, response.FieldError{Field: "title", Message: "Judul bagian maksimal 120 karakter."})
	}
	if len(errs) > 0 {
		return nil, &ValidationError{Fields: errs}
	}

	plan, err := s.ensurePlan(ctx, s.queries, userID, y, m, nil)
	if err != nil {
		return nil, err
	}

	id, err := uuidutil.NewV7()
	if err != nil {
		return nil, err
	}
	var pos int32
	if req.Position != nil {
		pos = *req.Position
	}
	created, err := s.queries.CreateMonthlyPlanSection(ctx, sqlc.CreateMonthlyPlanSectionParams{
		ID:            id,
		MonthlyPlanID: plan.ID,
		Title:         title,
		Position:      pos,
		UserID:        userID,
	})
	if err != nil {
		return nil, err
	}
	return &MonthlySectionDTO{
		ID:            created.ID,
		MonthlyPlanID: created.MonthlyPlanID,
		Title:         created.Title,
		Position:      created.Position,
	}, nil
}

func (s *Service) UpdateSection(ctx context.Context, userID, sectionID uuid.UUID, req UpdateSectionRequest) (*MonthlySectionDTO, error) {
	existing, err := s.queries.GetMonthlyPlanSectionByID(ctx, sqlc.GetMonthlyPlanSectionByIDParams{ID: sectionID, UserID: userID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrSectionNotFound
		}
		return nil, err
	}

	title := existing.Title
	if req.Title.Set {
		if req.Title.Value == nil || strings.TrimSpace(*req.Title.Value) == "" {
			return nil, &ValidationError{
				Fields: []response.FieldError{{Field: "title", Message: "Judul bagian wajib diisi."}},
			}
		}
		title = strings.TrimSpace(*req.Title.Value)
		if len([]rune(title)) > 120 {
			return nil, &ValidationError{
				Fields: []response.FieldError{{Field: "title", Message: "Judul bagian maksimal 120 karakter."}},
			}
		}
	}
	pos := existing.Position
	if req.Position.Set && req.Position.Value != nil {
		pos = *req.Position.Value
	}

	updated, err := s.queries.UpdateMonthlyPlanSection(ctx, sqlc.UpdateMonthlyPlanSectionParams{
		ID:       sectionID,
		UserID:   userID,
		Title:    title,
		Position: pos,
	})
	if err != nil {
		return nil, err
	}
	return &MonthlySectionDTO{ID: updated.ID, MonthlyPlanID: updated.MonthlyPlanID, Title: updated.Title, Position: updated.Position}, nil
}

func (s *Service) DeleteSection(ctx context.Context, userID, sectionID uuid.UUID) error {
	rows, err := s.queries.DeleteMonthlyPlanSection(ctx, sqlc.DeleteMonthlyPlanSectionParams{ID: sectionID, UserID: userID})
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrSectionNotFound
	}
	return nil
}

// Monthly Goals

func (s *Service) CreateGoal(ctx context.Context, userID uuid.UUID, year, month int, req CreateMonthlyGoalRequest) (*MonthlyGoalDTO, error) {
	y, m, errs := ValidateYearMonth(year, month)
	title := strings.TrimSpace(req.Title)
	if title == "" {
		errs = append(errs, response.FieldError{Field: "title", Message: "Judul target bulanan wajib diisi."})
	} else if len([]rune(title)) > 200 {
		errs = append(errs, response.FieldError{Field: "title", Message: "Judul target bulanan maksimal 200 karakter."})
	}

	status := strings.ToLower(strings.TrimSpace(req.Status))
	if status == "" {
		status = "active"
	} else if !isValidGoalStatus(status) {
		errs = append(errs, response.FieldError{Field: "status", Message: "Status target bulanan tidak valid."})
	}

	targetDate, errD := parseOptPGDate(req.TargetDate)
	if errD != nil {
		errs = append(errs, response.FieldError{Field: "target_date", Message: "Format target_date harus YYYY-MM-DD."})
	}

	var globalNull uuid.NullUUID
	if req.GlobalGoalID != nil {
		if _, errG := s.queries.GetGoalByID(ctx, sqlc.GetGoalByIDParams{ID: *req.GlobalGoalID, UserID: userID}); errG != nil {
			if errors.Is(errG, pgx.ErrNoRows) {
				errs = append(errs, response.FieldError{Field: "global_goal_id", Message: "Goal global tidak ditemukan."})
			} else {
				return nil, errG
			}
		} else {
			globalNull = uuid.NullUUID{UUID: *req.GlobalGoalID, Valid: true}
		}
	}

	if len(errs) > 0 {
		return nil, &ValidationError{Fields: errs}
	}

	plan, err := s.ensurePlan(ctx, s.queries, userID, y, m, nil)
	if err != nil {
		return nil, err
	}

	var secNull uuid.NullUUID
	if req.SectionID != nil {
		sec, errS := s.queries.GetMonthlyPlanSectionByID(ctx, sqlc.GetMonthlyPlanSectionByIDParams{ID: *req.SectionID, UserID: userID})
		if errS != nil || sec.MonthlyPlanID != plan.ID {
			return nil, &ValidationError{
				Fields: []response.FieldError{{Field: "section_id", Message: "Bagian rencana tidak valid untuk bulan ini."}},
			}
		}
		secNull = uuid.NullUUID{UUID: *req.SectionID, Valid: true}
	}

	id, err := uuidutil.NewV7()
	if err != nil {
		return nil, err
	}
	created, err := s.queries.CreateMonthlyGoal(ctx, sqlc.CreateMonthlyGoalParams{
		ID:            id,
		MonthlyPlanID: plan.ID,
		SectionID:     secNull,
		UserID:        userID,
		GlobalGoalID:  globalNull,
		Title:         title,
		Notes:         sanitizeOptText(req.Notes),
		TargetDate:    targetDate,
		Status:        status,
	})
	if err != nil {
		return nil, err
	}

	row, err := s.queries.GetMonthlyGoalByID(ctx, sqlc.GetMonthlyGoalByIDParams{ID: created.ID, UserID: userID})
	if err != nil {
		return nil, err
	}
	dto := GoalFromRow(row, []MonthlyChecklistItemDTO{})
	return &dto, nil
}

func (s *Service) UpdateGoal(ctx context.Context, userID, mgID uuid.UUID, req UpdateMonthlyGoalRequest) (*MonthlyGoalDTO, error) {
	existing, err := s.queries.GetMonthlyGoalByID(ctx, sqlc.GetMonthlyGoalByIDParams{ID: mgID, UserID: userID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrGoalNotFound
		}
		return nil, err
	}

	var errs []response.FieldError
	title := existing.Title
	if req.Title.Set {
		if req.Title.Value == nil || strings.TrimSpace(*req.Title.Value) == "" {
			errs = append(errs, response.FieldError{Field: "title", Message: "Judul target bulanan wajib diisi."})
		} else if len([]rune(strings.TrimSpace(*req.Title.Value))) > 200 {
			errs = append(errs, response.FieldError{Field: "title", Message: "Judul target bulanan maksimal 200 karakter."})
		} else {
			title = strings.TrimSpace(*req.Title.Value)
		}
	}

	notes := existing.Notes
	if req.Notes.Set {
		notes = sanitizeOptText(req.Notes.Value)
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

	status := existing.Status
	if req.Status.Set {
		if req.Status.Value == nil || !isValidGoalStatus(strings.ToLower(strings.TrimSpace(*req.Status.Value))) {
			errs = append(errs, response.FieldError{Field: "status", Message: "Status target bulanan tidak valid."})
		} else {
			status = strings.ToLower(strings.TrimSpace(*req.Status.Value))
		}
	}

	secNull := existing.SectionID
	if req.SectionID.Set {
		if req.SectionID.Value == nil {
			secNull = uuid.NullUUID{Valid: false}
		} else {
			sec, errS := s.queries.GetMonthlyPlanSectionByID(ctx, sqlc.GetMonthlyPlanSectionByIDParams{ID: *req.SectionID.Value, UserID: userID})
			if errS != nil || sec.MonthlyPlanID != existing.MonthlyPlanID {
				errs = append(errs, response.FieldError{Field: "section_id", Message: "Bagian rencana tidak ditemukan."})
			} else {
				secNull = uuid.NullUUID{UUID: *req.SectionID.Value, Valid: true}
			}
		}
	}

	globalNull := existing.GlobalGoalID
	if req.GlobalGoalID.Set {
		if req.GlobalGoalID.Value == nil {
			globalNull = uuid.NullUUID{Valid: false}
		} else {
			if _, errG := s.queries.GetGoalByID(ctx, sqlc.GetGoalByIDParams{ID: *req.GlobalGoalID.Value, UserID: userID}); errG != nil {
				if errors.Is(errG, pgx.ErrNoRows) {
					errs = append(errs, response.FieldError{Field: "global_goal_id", Message: "Goal global tidak ditemukan."})
				} else {
					return nil, errG
				}
			} else {
				globalNull = uuid.NullUUID{UUID: *req.GlobalGoalID.Value, Valid: true}
			}
		}
	}

	if len(errs) > 0 {
		return nil, &ValidationError{Fields: errs}
	}

	if _, err := s.queries.UpdateMonthlyGoal(ctx, sqlc.UpdateMonthlyGoalParams{
		ID:           mgID,
		UserID:       userID,
		SectionID:    secNull,
		GlobalGoalID: globalNull,
		Title:        title,
		Notes:        notes,
		TargetDate:   targetDate,
		Status:       status,
	}); err != nil {
		return nil, err
	}

	row, err := s.queries.GetMonthlyGoalByID(ctx, sqlc.GetMonthlyGoalByIDParams{ID: mgID, UserID: userID})
	if err != nil {
		return nil, err
	}
	itemsRows, err := s.queries.ListMonthlyChecklistItemsByGoal(ctx, sqlc.ListMonthlyChecklistItemsByGoalParams{MonthlyGoalID: mgID, UserID: userID})
	if err != nil {
		return nil, err
	}
	items := make([]MonthlyChecklistItemDTO, 0, len(itemsRows))
	for _, it := range itemsRows {
		items = append(items, ChecklistFromRow(it))
	}
	dto := GoalFromRow(row, items)
	return &dto, nil
}

func (s *Service) DeleteGoal(ctx context.Context, userID, mgID uuid.UUID) error {
	rows, err := s.queries.SoftDeleteMonthlyGoal(ctx, sqlc.SoftDeleteMonthlyGoalParams{ID: mgID, UserID: userID})
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrGoalNotFound
	}
	return nil
}

// CarryForward explicitly clones a monthly goal and selected checklist items into a target month inside a transaction.
// Never copies linked_task_id per PRD §7.4.
func (s *Service) CarryForward(ctx context.Context, userID, mgID uuid.UUID, req CarryForwardRequest) (*MonthlyGoalDTO, error) {
	y, m, errs := ValidateYearMonth(int(req.TargetYear), int(req.TargetMonth))
	if len(errs) > 0 {
		return nil, &ValidationError{Fields: errs}
	}

	execCarry := func(q sqlc.Querier) (*MonthlyGoalDTO, error) {
		src, err := q.GetMonthlyGoalByID(ctx, sqlc.GetMonthlyGoalByIDParams{ID: mgID, UserID: userID})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, ErrGoalNotFound
			}
			return nil, err
		}

		targetPlan, err := s.ensurePlan(ctx, q, userID, y, m, nil)
		if err != nil {
			return nil, err
		}

		if targetPlan.ID == src.MonthlyPlanID {
			return nil, &ValidationError{
				Fields: []response.FieldError{{Field: "target_month", Message: "Pilih bulan tujuan yang berbeda untuk Carry Forward."}},
			}
		}

		title := src.Title
		if req.Title != nil && strings.TrimSpace(*req.Title) != "" {
			title = strings.TrimSpace(*req.Title)
		}

		newGoalID, err := uuidutil.NewV7()
		if err != nil {
			return nil, err
		}

		if _, err := q.CreateMonthlyGoal(ctx, sqlc.CreateMonthlyGoalParams{
			ID:                  newGoalID,
			MonthlyPlanID:       targetPlan.ID,
			SectionID:           uuid.NullUUID{Valid: false},
			UserID:              userID,
			GlobalGoalID:        src.GlobalGoalID,
			OriginMonthlyGoalID: uuid.NullUUID{UUID: src.ID, Valid: true},
			Title:               title,
			Notes:               src.Notes,
			TargetDate:          pgtype.Date{Valid: false},
			Status:              "active",
		}); err != nil {
			return nil, err
		}

		srcItems, err := q.ListMonthlyChecklistItemsByGoal(ctx, sqlc.ListMonthlyChecklistItemsByGoalParams{
			MonthlyGoalID: src.ID,
			UserID:        userID,
		})
		if err != nil {
			return nil, err
		}

		selectedSet := make(map[uuid.UUID]bool, len(req.ChecklistItemIDs))
		for _, id := range req.ChecklistItemIDs {
			selectedSet[id] = true
		}

		clonedItems := make([]MonthlyChecklistItemDTO, 0)
		var pos int32
		for _, item := range srcItems {
			if !selectedSet[item.ID] {
				continue
			}
			newItemID, errID := uuidutil.NewV7()
			if errID != nil {
				return nil, errID
			}
			if _, errCreate := q.CreateMonthlyChecklistItem(ctx, sqlc.CreateMonthlyChecklistItemParams{
				ID:             newItemID,
				UserID:         userID,
				MonthlyGoalID:  newGoalID,
				LinkedTaskID:   uuid.NullUUID{Valid: false}, // Explicitly NEVER clone task link
				Title:          item.Title,
				Status:         "pending",
				UnlinkedReason: nil,
				Position:       pos,
			}); errCreate != nil {
				return nil, errCreate
			}
			pos++
			rowItem, errGet := q.GetMonthlyChecklistItemByID(ctx, sqlc.GetMonthlyChecklistItemByIDParams{ID: newItemID, UserID: userID})
			if errGet == nil {
				clonedItems = append(clonedItems, ChecklistFromRow(rowItem))
			}
		}

		rowGoal, err := q.GetMonthlyGoalByID(ctx, sqlc.GetMonthlyGoalByIDParams{ID: newGoalID, UserID: userID})
		if err != nil {
			return nil, err
		}
		dto := GoalFromRow(rowGoal, clonedItems)
		return &dto, nil
	}

	if s.pool != nil {
		tx, errTx := s.pool.Begin(ctx)
		if errTx != nil {
			return nil, errTx
		}
		defer func() { _ = tx.Rollback(ctx) }()
		res, err := execCarry(sqlc.New(tx))
		if err != nil {
			return nil, err
		}
		if errCommit := tx.Commit(ctx); errCommit != nil {
			return nil, errCommit
		}
		return res, nil
	}
	return execCarry(s.queries)
}

// Checklists

func (s *Service) CreateChecklist(ctx context.Context, userID, mgID uuid.UUID, req CreateChecklistRequest) (*MonthlyChecklistItemDTO, error) {
	if _, err := s.queries.GetMonthlyGoalByID(ctx, sqlc.GetMonthlyGoalByIDParams{ID: mgID, UserID: userID}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrGoalNotFound
		}
		return nil, err
	}

	title := strings.TrimSpace(req.Title)
	if title == "" {
		return nil, &ValidationError{
			Fields: []response.FieldError{{Field: "title", Message: "Judul item checklist wajib diisi."}},
		}
	}
	if len([]rune(title)) > 255 {
		return nil, &ValidationError{
			Fields: []response.FieldError{{Field: "title", Message: "Judul item checklist maksimal 255 karakter."}},
		}
	}

	status := strings.ToLower(strings.TrimSpace(req.Status))
	if status == "" {
		status = "pending"
	} else if !isValidChecklistStatus(status) {
		return nil, &ValidationError{
			Fields: []response.FieldError{{Field: "status", Message: "Status checklist tidak valid."}},
		}
	}

	id, err := uuidutil.NewV7()
	if err != nil {
		return nil, err
	}
	var pos int32
	if req.Position != nil {
		pos = *req.Position
	}
	created, err := s.queries.CreateMonthlyChecklistItem(ctx, sqlc.CreateMonthlyChecklistItemParams{
		ID:            id,
		UserID:        userID,
		MonthlyGoalID: mgID,
		Title:         title,
		Status:        status,
		Position:      pos,
	})
	if err != nil {
		return nil, err
	}
	row, err := s.queries.GetMonthlyChecklistItemByID(ctx, sqlc.GetMonthlyChecklistItemByIDParams{ID: created.ID, UserID: userID})
	if err != nil {
		return nil, err
	}
	dto := ChecklistFromRow(row)
	return &dto, nil
}

func (s *Service) UpdateChecklist(ctx context.Context, userID, itemID uuid.UUID, req UpdateChecklistRequest) (*MonthlyChecklistItemDTO, error) {
	execUpdate := func(q sqlc.Querier) (*MonthlyChecklistItemDTO, error) {
		existing, err := q.GetMonthlyChecklistItemByID(ctx, sqlc.GetMonthlyChecklistItemByIDParams{ID: itemID, UserID: userID})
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
					Fields: []response.FieldError{{Field: "title", Message: "Judul checklist wajib diisi."}},
				}
			}
			title = strings.TrimSpace(*req.Title.Value)
		}

		status := existing.Status
		statusChanged := false
		if req.Status.Set {
			if req.Status.Value == nil || !isValidChecklistStatus(strings.ToLower(strings.TrimSpace(*req.Status.Value))) {
				return nil, &ValidationError{
					Fields: []response.FieldError{{Field: "status", Message: "Status checklist tidak valid."}},
				}
			}
			next := strings.ToLower(strings.TrimSpace(*req.Status.Value))
			statusChanged = next != status
			status = next
		}

		pos := existing.Position
		if req.Position.Set && req.Position.Value != nil {
			pos = *req.Position.Value
		}

		if _, err := q.UpdateMonthlyChecklistItem(ctx, sqlc.UpdateMonthlyChecklistItemParams{
			ID:             itemID,
			UserID:         userID,
			Title:          title,
			Status:         status,
			Position:       pos,
			LinkedTaskID:   existing.LinkedTaskID,
			UnlinkedReason: existing.UnlinkedReason,
		}); err != nil {
			return nil, err
		}

		// Sync status back to linked task when active status updated
		if statusChanged && existing.LinkedTaskID.Valid && (status == "pending" || status == "in_progress" || status == "completed") {
			taskID := existing.LinkedTaskID.UUID
			switch status {
			case "completed":
				if _, errC := q.CompleteTask(ctx, sqlc.CompleteTaskParams{ID: taskID, UserID: userID}); errC == nil {
					_, _ = q.CancelFuturePlannedWorkSessionsByTask(ctx, sqlc.CancelFuturePlannedWorkSessionsByTaskParams{TaskID: taskID, UserID: userID})
				}
			case "pending", "in_progress":
				if existing.LinkedTaskStatus != nil && *existing.LinkedTaskStatus == "completed" {
					_, _ = q.ReopenTask(ctx, sqlc.ReopenTaskParams{ID: taskID, UserID: userID, Status: MapChecklistStatusToTask(status)})
				} else if tRow, errT := q.GetTaskByID(ctx, sqlc.GetTaskByIDParams{ID: taskID, UserID: userID}); errT == nil {
					_, _ = q.UpdateTask(ctx, sqlc.UpdateTaskParams{
						ID:                 tRow.ID,
						UserID:             userID,
						CategoryID:         tRow.CategoryID,
						GoalID:             tRow.GoalID,
						MilestoneID:        tRow.MilestoneID,
						HabitID:            tRow.HabitID,
						Title:              tRow.Title,
						Description:        tRow.Description,
						Notes:              tRow.Notes,
						SubmissionLocation: tRow.SubmissionLocation,
						Priority:           tRow.Priority,
						Status:             MapChecklistStatusToTask(status),
						DueDate:            tRow.DueDate,
						DueAt:              tRow.DueAt,
						StartTime:          tRow.StartTime,
						EndTime:            tRow.EndTime,
						CompletedAt:        nil,
					})
				}
			}
		}

		row, err := q.GetMonthlyChecklistItemByID(ctx, sqlc.GetMonthlyChecklistItemByIDParams{ID: itemID, UserID: userID})
		if err != nil {
			return nil, err
		}
		dto := ChecklistFromRow(row)
		return &dto, nil
	}

	if s.pool != nil {
		tx, errTx := s.pool.Begin(ctx)
		if errTx != nil {
			return nil, errTx
		}
		defer func() { _ = tx.Rollback(ctx) }()
		res, err := execUpdate(sqlc.New(tx))
		if err != nil {
			return nil, err
		}
		if errCommit := tx.Commit(ctx); errCommit != nil {
			return nil, errCommit
		}
		return res, nil
	}
	return execUpdate(s.queries)
}

func (s *Service) DeleteChecklist(ctx context.Context, userID, itemID uuid.UUID) error {
	rows, err := s.queries.DeleteMonthlyChecklistItem(ctx, sqlc.DeleteMonthlyChecklistItemParams{ID: itemID, UserID: userID})
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrChecklistNotFound
	}
	return nil
}

func (s *Service) ConvertChecklistToTask(ctx context.Context, userID, itemID uuid.UUID) (*ConvertChecklistResultDTO, error) {
	execConvert := func(q sqlc.Querier) (*ConvertChecklistResultDTO, error) {
		item, err := q.GetMonthlyChecklistItemByID(ctx, sqlc.GetMonthlyChecklistItemByIDParams{ID: itemID, UserID: userID})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, ErrChecklistNotFound
			}
			return nil, err
		}
		if item.LinkedTaskID.Valid {
			return nil, &ValidationError{
				Fields: []response.FieldError{{Field: "linked_task_id", Message: "Item checklist ini sudah tertaut ke sebuah tugas."}},
			}
		}

		mg, err := q.GetMonthlyGoalByID(ctx, sqlc.GetMonthlyGoalByIDParams{ID: item.MonthlyGoalID, UserID: userID})
		if err != nil {
			return nil, err
		}

		var catID uuid.NullUUID
		if mg.GlobalGoalID.Valid {
			if globalG, errG := q.GetGoalByID(ctx, sqlc.GetGoalByIDParams{ID: mg.GlobalGoalID.UUID, UserID: userID}); errG == nil {
				catID = globalG.CategoryID
			}
		}

		taskStatus := MapChecklistStatusToTask(item.Status)
		var completedAt *time.Time
		if taskStatus == "completed" {
			now := time.Now().UTC()
			completedAt = &now
		}

		taskID, err := uuidutil.NewV7()
		if err != nil {
			return nil, err
		}
		createdTask, err := q.CreateTask(ctx, sqlc.CreateTaskParams{
			ID:          taskID,
			UserID:      userID,
			CategoryID:  catID,
			GoalID:      mg.GlobalGoalID,
			Title:       item.Title,
			Priority:    "medium",
			Status:      taskStatus,
			DueDate:     mg.TargetDate,
			CompletedAt: completedAt,
		})
		if err != nil {
			return nil, err
		}

		if _, err := q.UpdateMonthlyChecklistItem(ctx, sqlc.UpdateMonthlyChecklistItemParams{
			ID:             item.ID,
			UserID:         userID,
			Title:          item.Title,
			Status:         item.Status,
			Position:       item.Position,
			LinkedTaskID:   uuid.NullUUID{UUID: createdTask.ID, Valid: true},
			UnlinkedReason: nil,
		}); err != nil {
			return nil, err
		}

		row, err := q.GetMonthlyChecklistItemByID(ctx, sqlc.GetMonthlyChecklistItemByIDParams{ID: item.ID, UserID: userID})
		if err != nil {
			return nil, err
		}
		return &ConvertChecklistResultDTO{
			ChecklistItem: ChecklistFromRow(row),
			TaskID:        createdTask.ID,
			TaskTitle:     createdTask.Title,
			TaskStatus:    createdTask.Status,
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
		return res, nil
	}
	return execConvert(s.queries)
}

func (s *Service) LinkChecklistToTask(ctx context.Context, userID, itemID uuid.UUID, taskID *uuid.UUID) (*MonthlyChecklistItemDTO, error) {
	existing, err := s.queries.GetMonthlyChecklistItemByID(ctx, sqlc.GetMonthlyChecklistItemByIDParams{ID: itemID, UserID: userID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrChecklistNotFound
		}
		return nil, err
	}

	linkedNull := uuid.NullUUID{Valid: false}
	status := existing.Status
	var reason *string

	if taskID != nil {
		taskRow, errT := s.queries.GetTaskByID(ctx, sqlc.GetTaskByIDParams{ID: *taskID, UserID: userID})
		if errT != nil {
			if errors.Is(errT, pgx.ErrNoRows) {
				return nil, &ValidationError{
					Fields: []response.FieldError{{Field: "task_id", Message: "Tugas tidak ditemukan."}},
				}
			}
			return nil, errT
		}
		if taskRow.Status == "cancelled" {
			return nil, &ValidationError{
				Fields: []response.FieldError{{Field: "task_id", Message: "Tugas yang dibatalkan tidak dapat ditautkan."}},
			}
		}
		linkedNull = uuid.NullUUID{UUID: *taskID, Valid: true}
		status = MapTaskStatusToChecklist(taskRow.Status)
		reason = nil
	}

	if _, err := s.queries.UpdateMonthlyChecklistItem(ctx, sqlc.UpdateMonthlyChecklistItemParams{
		ID:             itemID,
		UserID:         userID,
		Title:          existing.Title,
		Status:         status,
		Position:       existing.Position,
		LinkedTaskID:   linkedNull,
		UnlinkedReason: reason,
	}); err != nil {
		return nil, err
	}

	row, err := s.queries.GetMonthlyChecklistItemByID(ctx, sqlc.GetMonthlyChecklistItemByIDParams{ID: itemID, UserID: userID})
	if err != nil {
		return nil, err
	}
	dto := ChecklistFromRow(row)
	return &dto, nil
}

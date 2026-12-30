package recurrence

import (
	"context"
	"encoding/json"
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
	ErrRuleNotFound    = errors.New("recurrence rule not found")
	ErrParentMissing   = errors.New("parent item has no base schedule date")
)

type ValidationError struct {
	Fields []response.FieldError
}

func (v *ValidationError) Error() string {
	return "validation failed"
}

type HabitSyncHook interface {
	SyncFromTask(ctx context.Context, userID, habitID uuid.UUID, dateStr, taskStatus string) error
}

type Service struct {
	pool          *pgxpool.Pool
	queries       sqlc.Querier
	habitSyncHook HabitSyncHook
}

func NewService(pool *pgxpool.Pool, queries sqlc.Querier) *Service {
	return &Service{pool: pool, queries: queries}
}

func (s *Service) SetHabitSyncHook(hook HabitSyncHook) {
	s.habitSyncHook = hook
}
type Optional[T any] struct {
	Set   bool
	Value *T
}

func (o *Optional[T]) UnmarshalJSON(data []byte) error {
	o.Set = true
	if strings.TrimSpace(string(data)) == "null" {
		o.Value = nil
		return nil
	}
	var v T
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	o.Value = &v
	return nil
}

type RuleInput struct {
	Frequency      string   `json:"frequency"`
	IntervalCount  *int32   `json:"interval_count"`
	Weekdays       []string `json:"weekdays"`
	DayOfMonth     *int16   `json:"day_of_month"`
	EndType        string   `json:"end_type"`
	UntilDate      *string  `json:"until_date"`
	MaxOccurrences *int32   `json:"max_occurrences"`
}

type RuleDTO struct {
	ID              uuid.UUID  `json:"id"`
	TaskID          *uuid.UUID `json:"task_id,omitempty"`
	PersonalEventID *uuid.UUID `json:"personal_event_id,omitempty"`
	Frequency       string     `json:"frequency"`
	IntervalCount   int32      `json:"interval_count"`
	Weekdays        []string   `json:"weekdays"`
	DayOfMonth      *int16     `json:"day_of_month"`
	EndType         string     `json:"end_type"`
	UntilDate       *string    `json:"until_date"`
	MaxOccurrences  *int32     `json:"max_occurrences"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type ExceptionDTO struct {
	ID              uuid.UUID  `json:"id"`
	RuleID          uuid.UUID  `json:"rule_id"`
	OccurrenceDate  string     `json:"occurrence_date"`
	ExceptionType   string     `json:"exception_type"`
	OverrideTitle   *string    `json:"override_title"`
	OverrideDate    *string    `json:"override_date"`
	OverrideStartAt *time.Time `json:"override_start_at"`
	OverrideEndAt   *time.Time `json:"override_end_at"`
	OverrideStatus  *string    `json:"override_status"`
	Notes           *string    `json:"notes"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type OccurrenceOverride struct {
	Title   *string    `json:"title"`
	Date    *string    `json:"date"`
	StartAt *time.Time `json:"start_at"`
	EndAt   *time.Time `json:"end_at"`
	Status  *string    `json:"status"`
	Notes   *string    `json:"notes"`
}

type OccurrenceActionRequest struct {
	Scope    string              `json:"scope"`  // this_only | this_and_following
	Action   string              `json:"action"` // skip | complete | modify
	Override *OccurrenceOverride `json:"override"`
}

type OccurrenceActionResult struct {
	Scope           string        `json:"scope"`
	Action          string        `json:"action"`
	OccurrenceDate  string        `json:"occurrence_date"`
	Exception       *ExceptionDTO `json:"exception,omitempty"`
	TruncatedRuleID *uuid.UUID    `json:"truncated_rule_id,omitempty"`
	NewRuleID       *uuid.UUID    `json:"new_rule_id,omitempty"`
	NewEntityID     *uuid.UUID    `json:"new_entity_id,omitempty"`
}

func isValidFrequency(f string) bool {
	return f == "daily" || f == "weekly" || f == "monthly"
}

func isValidEndType(e string) bool {
	return e == "never" || e == "until_date" || e == "count"
}

func isValidWeekday(w string) bool {
	switch w {
	case "monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday":
		return true
	default:
		return false
	}
}

func isValidOverrideStatus(s string) bool {
	return s == "todo" || s == "in_progress" || s == "completed" || s == "cancelled"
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

func ValidateAndNormalizeRuleInput(req RuleInput) (
	freq string,
	interval int32,
	weekdaysJSON []byte,
	dayOfMonth *int16,
	endType string,
	untilDate pgtype.Date,
	maxOccurrences *int32,
	errs []response.FieldError,
) {
	freq = strings.ToLower(strings.TrimSpace(req.Frequency))
	if !isValidFrequency(freq) {
		errs = append(errs, response.FieldError{Field: "frequency", Message: "Frekuensi harus daily, weekly, atau monthly."})
	}

	interval = 1
	if req.IntervalCount != nil {
		if *req.IntervalCount < 1 || *req.IntervalCount > 365 {
			errs = append(errs, response.FieldError{Field: "interval_count", Message: "Interval pengulangan harus antara 1 dan 365."})
		} else {
			interval = *req.IntervalCount
		}
	}

	cleanWeekdays := make([]string, 0, len(req.Weekdays))
	seenWd := make(map[string]bool, len(req.Weekdays))
	for _, rawWd := range req.Weekdays {
		wd := strings.ToLower(strings.TrimSpace(rawWd))
		if wd == "" {
			continue
		}
		if !isValidWeekday(wd) {
			errs = append(errs, response.FieldError{Field: "weekdays", Message: "Nama hari pengulangan tidak valid."})
			break
		}
		if !seenWd[wd] {
			seenWd[wd] = true
			cleanWeekdays = append(cleanWeekdays, wd)
		}
	}
	if freq != "weekly" {
		cleanWeekdays = []string{}
	}
	weekdaysJSON, _ = json.Marshal(cleanWeekdays)

	if freq == "monthly" && req.DayOfMonth != nil {
		if *req.DayOfMonth < 1 || *req.DayOfMonth > 31 {
			errs = append(errs, response.FieldError{Field: "day_of_month", Message: "Tanggal bulanan harus antara 1 dan 31."})
		} else {
			v := *req.DayOfMonth
			dayOfMonth = &v
		}
	}

	endType = strings.ToLower(strings.TrimSpace(req.EndType))
	if endType == "" {
		endType = "never"
	}
	if !isValidEndType(endType) {
		errs = append(errs, response.FieldError{Field: "end_type", Message: "Jenis akhir pengulangan harus never, until_date, atau count."})
	} else {
		switch endType {
		case "never":
			untilDate = pgtype.Date{Valid: false}
			maxOccurrences = nil
		case "until_date":
			if req.UntilDate == nil || strings.TrimSpace(*req.UntilDate) == "" {
				errs = append(errs, response.FieldError{Field: "until_date", Message: "Tanggal akhir wajib diisi untuk akhir tanggal tertentu."})
			} else {
				parsed, err := time.Parse("2006-01-02", strings.TrimSpace(*req.UntilDate))
				if err != nil {
					errs = append(errs, response.FieldError{Field: "until_date", Message: "Format until_date harus YYYY-MM-DD."})
				} else {
					untilDate = pgtype.Date{Time: parsed, Valid: true}
				}
			}
		case "count":
			if req.MaxOccurrences == nil || *req.MaxOccurrences < 1 {
				errs = append(errs, response.FieldError{Field: "max_occurrences", Message: "Jumlah kemunculan maksimal minimal 1."})
			} else {
				v := *req.MaxOccurrences
				maxOccurrences = &v
			}
		}
	}

	return freq, interval, weekdaysJSON, dayOfMonth, endType, untilDate, maxOccurrences, errs
}

func ToRuleDTO(r sqlc.RecurrenceRule) RuleDTO {
	var taskID, eventID *uuid.UUID
	if r.TaskID.Valid {
		v := r.TaskID.UUID
		taskID = &v
	}
	if r.PersonalEventID.Valid {
		v := r.PersonalEventID.UUID
		eventID = &v
	}
	var weekdays []string
	if len(r.Weekdays) > 0 {
		_ = json.Unmarshal(r.Weekdays, &weekdays)
	}
	if weekdays == nil {
		weekdays = []string{}
	}
	var until *string
	if r.UntilDate.Valid {
		s := r.UntilDate.Time.Format("2006-01-02")
		until = &s
	}
	return RuleDTO{
		ID:              r.ID,
		TaskID:          taskID,
		PersonalEventID: eventID,
		Frequency:       r.Frequency,
		IntervalCount:   r.IntervalCount,
		Weekdays:        weekdays,
		DayOfMonth:      r.DayOfMonth,
		EndType:         r.EndType,
		UntilDate:       until,
		MaxOccurrences:  r.MaxOccurrences,
		CreatedAt:       r.CreatedAt,
		UpdatedAt:       r.UpdatedAt,
	}
}

func toExceptionDTO(e sqlc.RecurrenceException) ExceptionDTO {
	occStr := ""
	if e.OccurrenceDate.Valid {
		occStr = e.OccurrenceDate.Time.Format("2006-01-02")
	}
	var ovDate *string
	if e.OverrideDate.Valid {
		s := e.OverrideDate.Time.Format("2006-01-02")
		ovDate = &s
	}
	return ExceptionDTO{
		ID:              e.ID,
		RuleID:          e.RuleID,
		OccurrenceDate:  occStr,
		ExceptionType:   e.ExceptionType,
		OverrideTitle:   e.OverrideTitle,
		OverrideDate:    ovDate,
		OverrideStartAt: e.OverrideStartAt,
		OverrideEndAt:   e.OverrideEndAt,
		OverrideStatus:  e.OverrideStatus,
		Notes:           e.Notes,
		CreatedAt:       e.CreatedAt,
		UpdatedAt:       e.UpdatedAt,
	}
}

// UpsertTaskRule creates or replaces the recurrence rule on a task inside the provided querier.
func UpsertTaskRule(ctx context.Context, q sqlc.Querier, userID, taskID uuid.UUID, input RuleInput) (*RuleDTO, error) {
	freq, interval, weekdaysJSON, dom, endType, untilDate, maxOcc, errs := ValidateAndNormalizeRuleInput(input)
	if len(errs) > 0 {
		return nil, &ValidationError{Fields: errs}
	}

	existing, err := q.GetRecurrenceRuleByTaskID(ctx, sqlc.GetRecurrenceRuleByTaskIDParams{
		TaskID: uuid.NullUUID{UUID: taskID, Valid: true},
		UserID: userID,
	})
	if err == nil {
		updated, errU := q.UpdateRecurrenceRule(ctx, sqlc.UpdateRecurrenceRuleParams{
			ID:             existing.ID,
			UserID:         userID,
			Frequency:      freq,
			IntervalCount:  interval,
			Weekdays:       weekdaysJSON,
			DayOfMonth:     dom,
			EndType:        endType,
			UntilDate:      untilDate,
			MaxOccurrences: maxOcc,
		})
		if errU != nil {
			return nil, errU
		}
		dto := ToRuleDTO(updated)
		return &dto, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	newID, err := uuidutil.NewV7()
	if err != nil {
		return nil, err
	}
	created, err := q.CreateRecurrenceRule(ctx, sqlc.CreateRecurrenceRuleParams{
		ID:             newID,
		UserID:         userID,
		TaskID:         uuid.NullUUID{UUID: taskID, Valid: true},
		Frequency:      freq,
		IntervalCount:  interval,
		Weekdays:       weekdaysJSON,
		DayOfMonth:     dom,
		EndType:        endType,
		UntilDate:      untilDate,
		MaxOccurrences: maxOcc,
	})
	if err != nil {
		return nil, err
	}
	dto := ToRuleDTO(created)
	return &dto, nil
}

// UpsertPersonalEventRule creates or replaces the recurrence rule on a personal event inside the provided querier.
func UpsertPersonalEventRule(ctx context.Context, q sqlc.Querier, userID, eventID uuid.UUID, input RuleInput) (*RuleDTO, error) {
	freq, interval, weekdaysJSON, dom, endType, untilDate, maxOcc, errs := ValidateAndNormalizeRuleInput(input)
	if len(errs) > 0 {
		return nil, &ValidationError{Fields: errs}
	}

	existing, err := q.GetRecurrenceRuleByPersonalEventID(ctx, sqlc.GetRecurrenceRuleByPersonalEventIDParams{
		PersonalEventID: uuid.NullUUID{UUID: eventID, Valid: true},
		UserID:          userID,
	})
	if err == nil {
		updated, errU := q.UpdateRecurrenceRule(ctx, sqlc.UpdateRecurrenceRuleParams{
			ID:             existing.ID,
			UserID:         userID,
			Frequency:      freq,
			IntervalCount:  interval,
			Weekdays:       weekdaysJSON,
			DayOfMonth:     dom,
			EndType:        endType,
			UntilDate:      untilDate,
			MaxOccurrences: maxOcc,
		})
		if errU != nil {
			return nil, errU
		}
		dto := ToRuleDTO(updated)
		return &dto, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	newID, err := uuidutil.NewV7()
	if err != nil {
		return nil, err
	}
	created, err := q.CreateRecurrenceRule(ctx, sqlc.CreateRecurrenceRuleParams{
		ID:              newID,
		UserID:          userID,
		PersonalEventID: uuid.NullUUID{UUID: eventID, Valid: true},
		Frequency:       freq,
		IntervalCount:   interval,
		Weekdays:        weekdaysJSON,
		DayOfMonth:      dom,
		EndType:         endType,
		UntilDate:       untilDate,
		MaxOccurrences:  maxOcc,
	})
	if err != nil {
		return nil, err
	}
	dto := ToRuleDTO(created)
	return &dto, nil
}

func (s *Service) UpdateRule(ctx context.Context, userID, ruleID uuid.UUID, req RuleInput) (*RuleDTO, error) {
	if _, err := s.queries.GetRecurrenceRuleByID(ctx, sqlc.GetRecurrenceRuleByIDParams{
		ID:     ruleID,
		UserID: userID,
	}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRuleNotFound
		}
		return nil, err
	}

	freq, interval, weekdaysJSON, dom, endType, untilDate, maxOcc, errs := ValidateAndNormalizeRuleInput(req)
	if len(errs) > 0 {
		return nil, &ValidationError{Fields: errs}
	}

	updated, err := s.queries.UpdateRecurrenceRule(ctx, sqlc.UpdateRecurrenceRuleParams{
		ID:             ruleID,
		UserID:         userID,
		Frequency:      freq,
		IntervalCount:  interval,
		Weekdays:       weekdaysJSON,
		DayOfMonth:     dom,
		EndType:        endType,
		UntilDate:      untilDate,
		MaxOccurrences: maxOcc,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRuleNotFound
		}
		return nil, err
	}
	dto := ToRuleDTO(updated)
	return &dto, nil
}

func (s *Service) DeleteRule(ctx context.Context, userID, ruleID uuid.UUID) error {
	affected, err := s.queries.SoftDeleteRecurrenceRule(ctx, sqlc.SoftDeleteRecurrenceRuleParams{
		ID:     ruleID,
		UserID: userID,
	})
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrRuleNotFound
	}
	return nil
}

func (s *Service) loadUserLocation(ctx context.Context, userID uuid.UUID) *time.Location {
	tz := "Asia/Jakarta"
	if prefs, err := s.queries.GetUserPreferences(ctx, userID); err == nil && strings.TrimSpace(prefs.Timezone) != "" {
		tz = prefs.Timezone
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		return time.FixedZone("WIB", 7*3600)
	}
	return loc
}

func (s *Service) HandleOccurrenceAction(
	ctx context.Context,
	userID, ruleID uuid.UUID,
	dateStr string,
	req OccurrenceActionRequest,
) (*OccurrenceActionResult, error) {
	var errs []response.FieldError

	occTime, errDate := time.Parse("2006-01-02", strings.TrimSpace(dateStr))
	if errDate != nil {
		errs = append(errs, response.FieldError{Field: "date", Message: "Format tanggal kejadian harus YYYY-MM-DD."})
	}

	scope := strings.ToLower(strings.TrimSpace(req.Scope))
	if scope != "this_only" && scope != "this_and_following" {
		errs = append(errs, response.FieldError{Field: "scope", Message: "Scope harus this_only atau this_and_following."})
	}

	action := strings.ToLower(strings.TrimSpace(req.Action))
	if action != "skip" && action != "complete" && action != "modify" {
		errs = append(errs, response.FieldError{Field: "action", Message: "Action harus skip, complete, atau modify."})
	}

	var ovDate pgtype.Date
	var ovTitle, ovStatus, ovNotes *string
	var ovStart, ovEnd *time.Time
	if req.Override != nil {
		if req.Override.Title != nil {
			t := strings.TrimSpace(*req.Override.Title)
			if t == "" {
				errs = append(errs, response.FieldError{Field: "override.title", Message: "Judul pengganti tidak boleh kosong."})
			} else if len([]rune(t)) > 255 {
				errs = append(errs, response.FieldError{Field: "override.title", Message: "Judul pengganti maksimal 255 karakter."})
			} else {
				ovTitle = &t
			}
		}
		if req.Override.Date != nil && strings.TrimSpace(*req.Override.Date) != "" {
			parsed, err := time.Parse("2006-01-02", strings.TrimSpace(*req.Override.Date))
			if err != nil {
				errs = append(errs, response.FieldError{Field: "override.date", Message: "Format override.date harus YYYY-MM-DD."})
			} else {
				ovDate = pgtype.Date{Time: parsed, Valid: true}
			}
		}
		if req.Override.Status != nil && strings.TrimSpace(*req.Override.Status) != "" {
			st := strings.ToLower(strings.TrimSpace(*req.Override.Status))
			if !isValidOverrideStatus(st) {
				errs = append(errs, response.FieldError{Field: "override.status", Message: "Status override tidak valid."})
			} else {
				ovStatus = &st
			}
		}
		ovNotes = sanitizeOptText(req.Override.Notes)
		ovStart = req.Override.StartAt
		ovEnd = req.Override.EndAt
		if ovStart != nil && ovEnd != nil && !ovEnd.After(*ovStart) {
			errs = append(errs, response.FieldError{Field: "override.end_at", Message: "Waktu selesai harus setelah waktu mulai."})
		}
	}

	if len(errs) > 0 {
		return nil, &ValidationError{Fields: errs}
	}

	execAction := func(q sqlc.Querier) (*OccurrenceActionResult, error) {
		rule, err := q.GetRecurrenceRuleByID(ctx, sqlc.GetRecurrenceRuleByIDParams{
			ID:     ruleID,
			UserID: userID,
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, ErrRuleNotFound
			}
			return nil, err
		}

		occDatePG := pgtype.Date{Time: occTime, Valid: true}
		occStr := occTime.Format("2006-01-02")

		if scope == "this_only" {
			var exType string
			switch action {
			case "skip":
				exType = "skipped"
			case "complete":
				exType = "completed"
				if ovStatus == nil {
					done := "completed"
					ovStatus = &done
				}
			case "modify":
				exType = "modified"
			}

			exID, err := uuidutil.NewV7()
			if err != nil {
				return nil, err
			}
			upserted, err := q.UpsertRecurrenceException(ctx, sqlc.UpsertRecurrenceExceptionParams{
				ID:              exID,
				RuleID:          rule.ID,
				UserID:          userID,
				OccurrenceDate:  occDatePG,
				ExceptionType:   exType,
				OverrideTitle:   ovTitle,
				OverrideDate:    ovDate,
				OverrideStartAt: ovStart,
				OverrideEndAt:   ovEnd,
				OverrideStatus:  ovStatus,
				Notes:           ovNotes,
			})
			if err != nil {
				return nil, err
			}
			dto := toExceptionDTO(upserted)
			if s.habitSyncHook != nil && rule.TaskID.Valid && ovStatus != nil {
				if taskRow, errT := q.GetTaskByID(ctx, sqlc.GetTaskByIDParams{ID: rule.TaskID.UUID, UserID: userID}); errT == nil && taskRow.HabitID.Valid {
					_ = s.habitSyncHook.SyncFromTask(ctx, userID, taskRow.HabitID.UUID, occStr, *ovStatus)
				}
			}
			return &OccurrenceActionResult{
				Scope:          scope,
				Action:         action,
				OccurrenceDate: occStr,
				Exception:      &dto,
			}, nil
		}

		// scope == "this_and_following": truncate old rule, clean future exceptions, optionally split new entity + rule.
		loc := s.loadUserLocation(ctx, userID)
		_ = q.DeleteRecurrenceExceptionsFromDate(ctx, sqlc.DeleteRecurrenceExceptionsFromDateParams{
			RuleID:         rule.ID,
			UserID:         userID,
			OccurrenceDate: occDatePG,
		})

		prevDay := occTime.AddDate(0, 0, -1)
		prevPG := pgtype.Date{Time: prevDay, Valid: true}

		var anchorDate time.Time
		if rule.TaskID.Valid {
			taskRow, errT := q.GetTaskByID(ctx, sqlc.GetTaskByIDParams{ID: rule.TaskID.UUID, UserID: userID})
			if errT != nil {
				return nil, ErrRuleNotFound
			}
			if taskRow.DueDate.Valid {
				anchorDate = dateOnly(taskRow.DueDate.Time, loc)
			} else if taskRow.DueAt != nil {
				anchorDate = dateOnly(taskRow.DueAt.In(loc), loc)
			} else {
				return nil, ErrParentMissing
			}

			if !dateOnly(occTime, loc).After(anchorDate) {
				// Occurrence is on or before anchor: stop/update directly without creating empty history rule.
				if action == "skip" {
					_, _ = q.SoftDeleteRecurrenceRule(ctx, sqlc.SoftDeleteRecurrenceRuleParams{ID: rule.ID, UserID: userID})
					return &OccurrenceActionResult{
						Scope:           scope,
						Action:          action,
						OccurrenceDate:  occStr,
						TruncatedRuleID: &rule.ID,
					}, nil
				}
			}

			// Truncate old rule to until_date = occurrence_date - 1
			if dateOnly(occTime, loc).After(anchorDate) {
				if _, errU := q.UpdateRecurrenceRule(ctx, sqlc.UpdateRecurrenceRuleParams{
					ID:             rule.ID,
					UserID:         userID,
					Frequency:      rule.Frequency,
					IntervalCount:  rule.IntervalCount,
					Weekdays:       rule.Weekdays,
					DayOfMonth:     rule.DayOfMonth,
					EndType:        "until_date",
					UntilDate:      prevPG,
					MaxOccurrences: nil,
				}); errU != nil {
					return nil, errU
				}
			} else {
				_, _ = q.SoftDeleteRecurrenceRule(ctx, sqlc.SoftDeleteRecurrenceRuleParams{ID: rule.ID, UserID: userID})
			}

			if action == "skip" {
				return &OccurrenceActionResult{
					Scope:           scope,
					Action:          action,
					OccurrenceDate:  occStr,
					TruncatedRuleID: &rule.ID,
				}, nil
			}

			// Create split task starting on effective date
			newTaskID, errID := uuidutil.NewV7()
			if errID != nil {
				return nil, errID
			}
			newTitle := taskRow.Title
			if ovTitle != nil {
				newTitle = *ovTitle
			}
			newStatus := taskRow.Status
			if action == "complete" {
				newStatus = "completed"
			} else if ovStatus != nil {
				newStatus = *ovStatus
			}
			var completedAt *time.Time
			if newStatus == "completed" {
				nowUTC := time.Now().UTC()
				completedAt = &nowUTC
			}

			startDay := occTime
			if ovDate.Valid {
				startDay = ovDate.Time
			}
			var newDueDate pgtype.Date
			var newDueAt *time.Time
			if ovStart != nil {
				tUTC := ovStart.UTC()
				newDueAt = &tUTC
			} else if taskRow.DueAt != nil {
				baseLocal := taskRow.DueAt.In(loc)
				combined := time.Date(startDay.Year(), startDay.Month(), startDay.Day(), baseLocal.Hour(), baseLocal.Minute(), baseLocal.Second(), 0, loc).UTC()
				newDueAt = &combined
			} else {
				newDueDate = pgtype.Date{Time: startDay, Valid: true}
			}

			newNotes := taskRow.Notes
			if ovNotes != nil {
				newNotes = ovNotes
			}

			createdTask, errC := q.CreateTask(ctx, sqlc.CreateTaskParams{
				ID:                 newTaskID,
				UserID:             userID,
				CategoryID:         taskRow.CategoryID,
				CourseID:           taskRow.CourseID,
				OrgID:              taskRow.OrgID,
				GoalID:             taskRow.GoalID,
				MilestoneID:        taskRow.MilestoneID,
				HabitID:            taskRow.HabitID,
				Title:              newTitle,
				Description:        taskRow.Description,
				Notes:              newNotes,
				SubmissionLocation: taskRow.SubmissionLocation,
				Priority:           taskRow.Priority,
				Status:             newStatus,
				DueDate:            newDueDate,
				DueAt:              newDueAt,
				StartTime:          taskRow.StartTime,
				EndTime:            taskRow.EndTime,
				CompletedAt:        completedAt,
			})
			if errC != nil {
				return nil, errC
			}

			newRuleID, errR := uuidutil.NewV7()
			if errR != nil {
				return nil, errR
			}
			newRule, errCR := q.CreateRecurrenceRule(ctx, sqlc.CreateRecurrenceRuleParams{
				ID:             newRuleID,
				UserID:         userID,
				TaskID:         uuid.NullUUID{UUID: createdTask.ID, Valid: true},
				Frequency:      rule.Frequency,
				IntervalCount:  rule.IntervalCount,
				Weekdays:       rule.Weekdays,
				DayOfMonth:     rule.DayOfMonth,
				EndType:        rule.EndType,
				UntilDate:      rule.UntilDate,
				MaxOccurrences: rule.MaxOccurrences,
			})
			if errCR != nil {
				return nil, errCR
			}
			return &OccurrenceActionResult{
				Scope:           scope,
				Action:          action,
				OccurrenceDate:  occStr,
				TruncatedRuleID: &rule.ID,
				NewRuleID:       &newRule.ID,
				NewEntityID:     &createdTask.ID,
			}, nil
		}

		// Personal Event split
		evRow, errE := q.GetPersonalEventByID(ctx, sqlc.GetPersonalEventByIDParams{ID: rule.PersonalEventID.UUID, UserID: userID})
		if errE != nil {
			return nil, ErrRuleNotFound
		}
		if evRow.IsAllDay && evRow.EventDate.Valid {
			anchorDate = dateOnly(evRow.EventDate.Time, loc)
		} else if evRow.StartAt != nil {
			anchorDate = dateOnly(evRow.StartAt.In(loc), loc)
		} else {
			return nil, ErrParentMissing
		}

		if dateOnly(occTime, loc).After(anchorDate) {
			if _, errU := q.UpdateRecurrenceRule(ctx, sqlc.UpdateRecurrenceRuleParams{
				ID:             rule.ID,
				UserID:         userID,
				Frequency:      rule.Frequency,
				IntervalCount:  rule.IntervalCount,
				Weekdays:       rule.Weekdays,
				DayOfMonth:     rule.DayOfMonth,
				EndType:        "until_date",
				UntilDate:      prevPG,
				MaxOccurrences: nil,
			}); errU != nil {
				return nil, errU
			}
		} else {
			_, _ = q.SoftDeleteRecurrenceRule(ctx, sqlc.SoftDeleteRecurrenceRuleParams{ID: rule.ID, UserID: userID})
		}

		if action == "skip" {
			return &OccurrenceActionResult{
				Scope:           scope,
				Action:          action,
				OccurrenceDate:  occStr,
				TruncatedRuleID: &rule.ID,
			}, nil
		}

		newEventID, errID := uuidutil.NewV7()
		if errID != nil {
			return nil, errID
		}
		newTitle := evRow.Title
		if ovTitle != nil {
			newTitle = *ovTitle
		}
		startDay := occTime
		if ovDate.Valid {
			startDay = ovDate.Time
		}

		var newEventDate pgtype.Date
		var newStartAt, newEndAt *time.Time
		if ovStart != nil && ovEnd != nil {
			sUTC, eUTC := ovStart.UTC(), ovEnd.UTC()
			newStartAt = &sUTC
			newEndAt = &eUTC
		} else if evRow.IsAllDay {
			newEventDate = pgtype.Date{Time: startDay, Valid: true}
		} else if evRow.StartAt != nil && evRow.EndAt != nil {
			dur := evRow.EndAt.Sub(*evRow.StartAt)
			baseLocal := evRow.StartAt.In(loc)
			sUTC := time.Date(startDay.Year(), startDay.Month(), startDay.Day(), baseLocal.Hour(), baseLocal.Minute(), baseLocal.Second(), 0, loc).UTC()
			eUTC := sUTC.Add(dur)
			newStartAt = &sUTC
			newEndAt = &eUTC
		}

		createdEv, errCE := q.CreatePersonalEvent(ctx, sqlc.CreatePersonalEventParams{
			ID:          newEventID,
			UserID:      userID,
			CategoryID:  evRow.CategoryID,
			Title:       newTitle,
			Description: evRow.Description,
			Location:    evRow.Location,
			IsAllDay:    newStartAt == nil,
			EventDate:   newEventDate,
			StartAt:     newStartAt,
			EndAt:       newEndAt,
		})
		if errCE != nil {
			return nil, errCE
		}

		newRuleID, errR := uuidutil.NewV7()
		if errR != nil {
			return nil, errR
		}
		newRule, errCR := q.CreateRecurrenceRule(ctx, sqlc.CreateRecurrenceRuleParams{
			ID:              newRuleID,
			UserID:          userID,
			PersonalEventID: uuid.NullUUID{UUID: createdEv.ID, Valid: true},
			Frequency:       rule.Frequency,
			IntervalCount:   rule.IntervalCount,
			Weekdays:        rule.Weekdays,
			DayOfMonth:      rule.DayOfMonth,
			EndType:         rule.EndType,
			UntilDate:       rule.UntilDate,
			MaxOccurrences:  rule.MaxOccurrences,
		})
		if errCR != nil {
			return nil, errCR
		}

		return &OccurrenceActionResult{
			Scope:           scope,
			Action:          action,
			OccurrenceDate:  occStr,
			TruncatedRuleID: &rule.ID,
			NewRuleID:       &newRule.ID,
			NewEntityID:     &createdEv.ID,
		}, nil
	}

	if s.pool == nil {
		return execAction(s.queries)
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	res, err := execAction(sqlc.New(tx))
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return res, nil
}

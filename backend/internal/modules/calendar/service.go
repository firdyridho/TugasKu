package calendar

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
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

const (
	defaultColorPersonal = "#738C78"
	defaultColorKuliah   = "#7773A3"
	defaultColorOrg      = "#51847C"
	defaultColorGoal     = "#A9824C"
	maxCalendarRangeDays = 93
)

var ErrPersonalEventNotFound = errors.New("personal event not found")

type ValidationError struct {
	Fields []response.FieldError
}

func (v *ValidationError) Error() string {
	return "validation failed"
}

type ReminderCanceller interface {
	CancelForPersonalEvent(ctx context.Context, userID, eventID uuid.UUID)
}

type Service struct {
	pool              *pgxpool.Pool
	queries           sqlc.Querier
	reminderCanceller ReminderCanceller
}

func NewService(pool *pgxpool.Pool, queries sqlc.Querier) *Service {
	return &Service{pool: pool, queries: queries}
}

func (s *Service) SetReminderCanceller(rc ReminderCanceller) {
	s.reminderCanceller = rc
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

func nullUUIDPtr(n uuid.NullUUID) *uuid.UUID {
	if !n.Valid {
		return nil
	}
	id := n.UUID
	return &id
}

func dateToStringPtr(d pgtype.Date) *string {
	if !d.Valid {
		return nil
	}
	s := d.Time.Format("2006-01-02")
	return &s
}

func formatPGTimeHHMM(t pgtype.Time) string {
	if !t.Valid || t.Microseconds < 0 {
		return "00:00"
	}
	totalSeconds := t.Microseconds / 1_000_000
	hours := totalSeconds / 3600
	minutes := (totalSeconds % 3600) / 60
	return fmt.Sprintf("%02d:%02d", hours, minutes)
}

func combineLocalDateTime(date time.Time, pgTime pgtype.Time, loc *time.Location) time.Time {
	totalSeconds := pgTime.Microseconds / 1_000_000
	hours := int(totalSeconds / 3600)
	minutes := int((totalSeconds % 3600) / 60)
	seconds := int(totalSeconds % 60)
	return time.Date(date.Year(), date.Month(), date.Day(), hours, minutes, seconds, 0, loc)
}

func weekdayName(t time.Time) string {
	switch t.Weekday() {
	case time.Monday:
		return "monday"
	case time.Tuesday:
		return "tuesday"
	case time.Wednesday:
		return "wednesday"
	case time.Thursday:
		return "thursday"
	case time.Friday:
		return "friday"
	case time.Saturday:
		return "saturday"
	default:
		return "sunday"
	}
}

func isValidView(v string) bool {
	return v == "day" || v == "week" || v == "month"
}

func (s *Service) LoadUserLocation(ctx context.Context, userID uuid.UUID) (*time.Location, string) {
	tzName := "Asia/Jakarta"
	prefs, err := s.queries.GetUserPreferences(ctx, userID)
	if err == nil && strings.TrimSpace(prefs.Timezone) != "" {
		tzName = prefs.Timezone
	}
	loc, err := time.LoadLocation(tzName)
	if err != nil {
		loc = time.FixedZone("WIB", 7*3600)
		tzName = "Asia/Jakarta"
	}
	return loc, tzName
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

// ValidatePersonalEventTiming enforces the strict DB timing constraint in Go before writing.
func ValidatePersonalEventTiming(isAllDay bool, eventDate *string, startAtStr, endAtStr *string) (pgtype.Date, *time.Time, *time.Time, []response.FieldError) {
	var errs []response.FieldError
	var pgDate pgtype.Date

	if isAllDay {
		if eventDate == nil || strings.TrimSpace(*eventDate) == "" {
			errs = append(errs, response.FieldError{Field: "event_date", Message: "Tanggal acara wajib diisi untuk acara seharian."})
			return pgDate, nil, nil, errs
		}
		parsed, err := time.Parse("2006-01-02", strings.TrimSpace(*eventDate))
		if err != nil {
			errs = append(errs, response.FieldError{Field: "event_date", Message: "Format tanggal harus YYYY-MM-DD."})
			return pgDate, nil, nil, errs
		}
		pgDate = pgtype.Date{Time: parsed, Valid: true}
		return pgDate, nil, nil, errs
	}

	if startAtStr == nil || strings.TrimSpace(*startAtStr) == "" {
		errs = append(errs, response.FieldError{Field: "start_at", Message: "Waktu mulai wajib diisi."})
	}
	if endAtStr == nil || strings.TrimSpace(*endAtStr) == "" {
		errs = append(errs, response.FieldError{Field: "end_at", Message: "Waktu selesai wajib diisi."})
	}
	if len(errs) > 0 {
		return pgDate, nil, nil, errs
	}

	startAt, errStart := time.Parse(time.RFC3339, strings.TrimSpace(*startAtStr))
	if errStart != nil {
		errs = append(errs, response.FieldError{Field: "start_at", Message: "Format start_at harus ISO-8601 (RFC3339)."})
	}
	endAt, errEnd := time.Parse(time.RFC3339, strings.TrimSpace(*endAtStr))
	if errEnd != nil {
		errs = append(errs, response.FieldError{Field: "end_at", Message: "Format end_at harus ISO-8601 (RFC3339)."})
	}
	if errStart == nil && errEnd == nil && !endAt.After(startAt) {
		errs = append(errs, response.FieldError{Field: "end_at", Message: "Waktu selesai harus lebih lambat dari waktu mulai."})
	}
	if len(errs) > 0 {
		return pgDate, nil, nil, errs
	}
	sUTC := startAt.UTC()
	eUTC := endAt.UTC()
	return pgDate, &sUTC, &eUTC, nil
}

func personalEventToDTO(row sqlc.PersonalEventRow) PersonalEventDTO {
	return PersonalEventDTO{
		ID:               row.ID,
		CategoryID:       nullUUIDPtr(row.CategoryID),
		CategoryName:     row.CategoryName,
		CategoryColorHex: row.CategoryColorHex,
		Title:            row.Title,
		Description:      row.Description,
		Location:         row.Location,
		IsAllDay:         row.IsAllDay,
		EventDate:        dateToStringPtr(row.EventDate),
		StartAt:          row.StartAt,
		EndAt:            row.EndAt,
		CreatedAt:        row.CreatedAt,
		UpdatedAt:        row.UpdatedAt,
	}
}

func (s *Service) GetPreferences(ctx context.Context, userID uuid.UUID) (*CalendarPreferencesDTO, error) {
	row, err := s.queries.GetUserCalendarPreferences(ctx, userID)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
		row, err = s.queries.UpsertUserCalendarPreferences(ctx, sqlc.UpsertUserCalendarPreferencesParams{
			UserID:             userID,
			DefaultViewMobile:  "month",
			DefaultViewDesktop: "week",
			SavedFilters:       []byte("{}"),
		})
		if err != nil {
			return nil, err
		}
	}

	var filters CalendarFilters
	if len(row.SavedFilters) > 0 {
		_ = json.Unmarshal(row.SavedFilters, &filters)
	}
	return &CalendarPreferencesDTO{
		DefaultViewMobile:  row.DefaultViewMobile,
		DefaultViewDesktop: row.DefaultViewDesktop,
		SavedFilters:       filters,
		UpdatedAt:          row.UpdatedAt,
	}, nil
}

func (s *Service) UpdatePreferences(ctx context.Context, userID uuid.UUID, req UpdateCalendarPreferencesRequest) (*CalendarPreferencesDTO, error) {
	current, err := s.GetPreferences(ctx, userID)
	if err != nil {
		return nil, err
	}

	mobile := current.DefaultViewMobile
	desktop := current.DefaultViewDesktop
	filters := current.SavedFilters

	var errs []response.FieldError
	if req.DefaultViewMobile != nil {
		v := strings.ToLower(strings.TrimSpace(*req.DefaultViewMobile))
		if !isValidView(v) {
			errs = append(errs, response.FieldError{Field: "default_view_mobile", Message: "Tampilan default harus day, week, atau month."})
		} else {
			mobile = v
		}
	}
	if req.DefaultViewDesktop != nil {
		v := strings.ToLower(strings.TrimSpace(*req.DefaultViewDesktop))
		if !isValidView(v) {
			errs = append(errs, response.FieldError{Field: "default_view_desktop", Message: "Tampilan default harus day, week, atau month."})
		} else {
			desktop = v
		}
	}
	if len(errs) > 0 {
		return nil, &ValidationError{Fields: errs}
	}

	if req.SavedFilters != nil {
		filters = *req.SavedFilters
	}

	filterBytes, err := json.Marshal(filters)
	if err != nil {
		return nil, err
	}

	updated, err := s.queries.UpsertUserCalendarPreferences(ctx, sqlc.UpsertUserCalendarPreferencesParams{
		UserID:             userID,
		DefaultViewMobile:  mobile,
		DefaultViewDesktop: desktop,
		SavedFilters:       filterBytes,
	})
	if err != nil {
		return nil, err
	}

	return &CalendarPreferencesDTO{
		DefaultViewMobile:  updated.DefaultViewMobile,
		DefaultViewDesktop: updated.DefaultViewDesktop,
		SavedFilters:       filters,
		UpdatedAt:          updated.UpdatedAt,
	}, nil
}

func (s *Service) ListPersonalEvents(ctx context.Context, userID uuid.UUID, startStr, endStr string) ([]PersonalEventDTO, error) {
	var params sqlc.ListPersonalEventsByUserParams
	params.UserID = userID

	if startStr != "" && endStr != "" {
		loc, _ := s.LoadUserLocation(ctx, userID)
		sDate, err1 := time.ParseInLocation("2006-01-02", startStr, loc)
		eDate, err2 := time.ParseInLocation("2006-01-02", endStr, loc)
		if err1 == nil && err2 == nil && !eDate.Before(sDate) {
			params.StartDate = pgtype.Date{Time: sDate, Valid: true}
			params.EndDate = pgtype.Date{Time: eDate, Valid: true}
			stUTC := sDate.UTC()
			etUTC := time.Date(eDate.Year(), eDate.Month(), eDate.Day(), 23, 59, 59, 0, loc).UTC()
			params.StartTs = &stUTC
			params.EndTs = &etUTC
		}
	}

	rows, err := s.queries.ListPersonalEventsByUser(ctx, params)
	if err != nil {
		return nil, err
	}
	ruleByEvent := make(map[uuid.UUID]*recurrence.RuleDTO)
	if rules, errR := s.queries.ListRecurrenceRulesByUser(ctx, userID); errR == nil {
		for _, r := range rules {
			if r.PersonalEventID.Valid {
				dto := recurrence.ToRuleDTO(r)
				ruleByEvent[r.PersonalEventID.UUID] = &dto
			}
		}
	}
	out := make([]PersonalEventDTO, 0, len(rows))
	for _, r := range rows {
		dto := personalEventToDTO(r)
		if rule, ok := ruleByEvent[dto.ID]; ok {
			dto.RecurrenceRule = rule
		}
		out = append(out, dto)
	}
	return out, nil
}

func (s *Service) CreatePersonalEvent(ctx context.Context, userID uuid.UUID, req CreatePersonalEventRequest) (*PersonalEventDTO, error) {
	var errs []response.FieldError
	title := strings.TrimSpace(req.Title)
	if title == "" {
		errs = append(errs, response.FieldError{Field: "title", Message: "Judul acara wajib diisi."})
	} else if len([]rune(title)) > 200 {
		errs = append(errs, response.FieldError{Field: "title", Message: "Judul acara maksimal 200 karakter."})
	}

	pgDate, startAt, endAt, timingErrs := ValidatePersonalEventTiming(req.IsAllDay, req.EventDate, req.StartAt, req.EndAt)
	errs = append(errs, timingErrs...)

	catID, catErr, err := s.verifyCategoryOwnership(ctx, userID, req.CategoryID)
	if err != nil {
		return nil, err
	}
	if catErr != nil {
		errs = append(errs, *catErr)
	}
	if req.Recurrence != nil {
		_, _, _, _, _, _, _, rErrs := recurrence.ValidateAndNormalizeRuleInput(*req.Recurrence)
		errs = append(errs, rErrs...)
	}
	if len(errs) > 0 {
		return nil, &ValidationError{Fields: errs}
	}

	id, err := uuidutil.NewV7()
	if err != nil {
		return nil, err
	}

	var ruleDTO *recurrence.RuleDTO
	execCreate := func(q sqlc.Querier) error {
		if _, errC := q.CreatePersonalEvent(ctx, sqlc.CreatePersonalEventParams{
			ID:          id,
			UserID:      userID,
			CategoryID:  catID,
			Title:       title,
			Description: sanitizeOptText(req.Description),
			Location:    sanitizeOptText(req.Location),
			IsAllDay:    req.IsAllDay,
			EventDate:   pgDate,
			StartAt:     startAt,
			EndAt:       endAt,
		}); errC != nil {
			return errC
		}
		if req.Recurrence != nil {
			var errR error
			ruleDTO, errR = recurrence.UpsertPersonalEventRule(ctx, q, userID, id, *req.Recurrence)
			if errR != nil {
				return errR
			}
		}
		return nil
	}

	if s.pool != nil && req.Recurrence != nil {
		tx, errTx := s.pool.Begin(ctx)
		if errTx != nil {
			return nil, errTx
		}
		defer func() { _ = tx.Rollback(ctx) }()
		if errExec := execCreate(sqlc.New(tx)); errExec != nil {
			return nil, errExec
		}
		if errCommit := tx.Commit(ctx); errCommit != nil {
			return nil, errCommit
		}
	} else {
		if errExec := execCreate(s.queries); errExec != nil {
			return nil, errExec
		}
	}

	row, err := s.queries.GetPersonalEventByID(ctx, sqlc.GetPersonalEventByIDParams{ID: id, UserID: userID})
	if err != nil {
		return nil, err
	}
	dto := personalEventToDTO(row)
	dto.RecurrenceRule = ruleDTO
	return &dto, nil
}

func (s *Service) UpdatePersonalEvent(ctx context.Context, userID, eventID uuid.UUID, req UpdatePersonalEventRequest) (*PersonalEventDTO, error) {
	existing, err := s.queries.GetPersonalEventByID(ctx, sqlc.GetPersonalEventByIDParams{ID: eventID, UserID: userID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPersonalEventNotFound
		}
		return nil, err
	}

	var errs []response.FieldError
	title := existing.Title
	if req.Title != nil {
		t := strings.TrimSpace(*req.Title)
		if t == "" {
			errs = append(errs, response.FieldError{Field: "title", Message: "Judul acara wajib diisi."})
		} else if len([]rune(t)) > 200 {
			errs = append(errs, response.FieldError{Field: "title", Message: "Judul acara maksimal 200 karakter."})
		} else {
			title = t
		}
	}

	catID := existing.CategoryID
	if req.ClearCat {
		catID = uuid.NullUUID{Valid: false}
	} else if req.CategoryID != nil {
		var catErr *response.FieldError
		catID, catErr, err = s.verifyCategoryOwnership(ctx, userID, req.CategoryID)
		if err != nil {
			return nil, err
		}
		if catErr != nil {
			errs = append(errs, *catErr)
		}
	}

	desc := existing.Description
	if req.Description != nil {
		desc = sanitizeOptText(req.Description)
	}
	locText := existing.Location
	if req.Location != nil {
		locText = sanitizeOptText(req.Location)
	}

	isAllDay := existing.IsAllDay
	if req.IsAllDay != nil {
		isAllDay = *req.IsAllDay
	}

	eventDateStr := dateToStringPtr(existing.EventDate)
	if req.EventDate != nil {
		eventDateStr = req.EventDate
	}

	var startAtStr, endAtStr *string
	if existing.StartAt != nil {
		sStr := existing.StartAt.UTC().Format(time.RFC3339)
		startAtStr = &sStr
	}
	if existing.EndAt != nil {
		eStr := existing.EndAt.UTC().Format(time.RFC3339)
		endAtStr = &eStr
	}
	if req.StartAt != nil {
		startAtStr = req.StartAt
	}
	if req.EndAt != nil {
		endAtStr = req.EndAt
	}

	pgDate, startAt, endAt, timingErrs := ValidatePersonalEventTiming(isAllDay, eventDateStr, startAtStr, endAtStr)
	errs = append(errs, timingErrs...)
	if req.Recurrence.Set && req.Recurrence.Value != nil {
		_, _, _, _, _, _, _, rErrs := recurrence.ValidateAndNormalizeRuleInput(*req.Recurrence.Value)
		errs = append(errs, rErrs...)
	}
	if len(errs) > 0 {
		return nil, &ValidationError{Fields: errs}
	}

	var ruleDTO *recurrence.RuleDTO
	execUpdate := func(q sqlc.Querier) error {
		if _, errU := q.UpdatePersonalEvent(ctx, sqlc.UpdatePersonalEventParams{
			ID:          eventID,
			UserID:      userID,
			CategoryID:  catID,
			Title:       title,
			Description: desc,
			Location:    locText,
			IsAllDay:    isAllDay,
			EventDate:   pgDate,
			StartAt:     startAt,
			EndAt:       endAt,
		}); errU != nil {
			return errU
		}
		if req.Recurrence.Set {
			if req.Recurrence.Value == nil {
				_, _ = q.SoftDeleteRecurrenceRuleByPersonalEventID(ctx, sqlc.SoftDeleteRecurrenceRuleByPersonalEventIDParams{
					PersonalEventID: uuid.NullUUID{UUID: eventID, Valid: true},
					UserID:          userID,
				})
			} else {
				var errR error
				ruleDTO, errR = recurrence.UpsertPersonalEventRule(ctx, q, userID, eventID, *req.Recurrence.Value)
				if errR != nil {
					return errR
				}
			}
		} else if existingRule, errR := q.GetRecurrenceRuleByPersonalEventID(ctx, sqlc.GetRecurrenceRuleByPersonalEventIDParams{
			PersonalEventID: uuid.NullUUID{UUID: eventID, Valid: true},
			UserID:          userID,
		}); errR == nil {
			dto := recurrence.ToRuleDTO(existingRule)
			ruleDTO = &dto
		}
		return nil
	}

	if s.pool != nil && req.Recurrence.Set {
		tx, errTx := s.pool.Begin(ctx)
		if errTx != nil {
			return nil, errTx
		}
		defer func() { _ = tx.Rollback(ctx) }()
		if errExec := execUpdate(sqlc.New(tx)); errExec != nil {
			return nil, errExec
		}
		if errCommit := tx.Commit(ctx); errCommit != nil {
			return nil, errCommit
		}
	} else {
		if errExec := execUpdate(s.queries); errExec != nil {
			return nil, errExec
		}
	}

	updated, err := s.queries.GetPersonalEventByID(ctx, sqlc.GetPersonalEventByIDParams{ID: eventID, UserID: userID})
	if err != nil {
		return nil, err
	}
	dto := personalEventToDTO(updated)
	dto.RecurrenceRule = ruleDTO
	return &dto, nil
}

func (s *Service) DeletePersonalEvent(ctx context.Context, userID, eventID uuid.UUID) error {
	affected, err := s.queries.SoftDeletePersonalEvent(ctx, sqlc.SoftDeletePersonalEventParams{
		ID:     eventID,
		UserID: userID,
	})
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrPersonalEventNotFound
	}
	if s.reminderCanceller != nil {
		s.reminderCanceller.CancelForPersonalEvent(ctx, userID, eventID)
	}
	return nil
}

// Aggregate collects calendar events across all 7 Pleriva sources without duplication,
// then applies multi-select filtering (OR within a group, AND across groups).
func (s *Service) Aggregate(ctx context.Context, userID uuid.UUID, startDateStr, endDateStr string, filter CalendarFilters) ([]CalendarItemDTO, error) {
	loc, _ := s.LoadUserLocation(ctx, userID)

	nowLocal := time.Now().In(loc)
	var startDate, endDate time.Time
	if strings.TrimSpace(startDateStr) == "" || strings.TrimSpace(endDateStr) == "" {
		startDate = time.Date(nowLocal.Year(), nowLocal.Month(), 1, 0, 0, 0, 0, loc)
		endDate = startDate.AddDate(0, 1, -1)
	} else {
		var err1, err2 error
		startDate, err1 = time.ParseInLocation("2006-01-02", strings.TrimSpace(startDateStr), loc)
		endDate, err2 = time.ParseInLocation("2006-01-02", strings.TrimSpace(endDateStr), loc)
		if err1 != nil || err2 != nil {
			return nil, &ValidationError{Fields: []response.FieldError{{Field: "range", Message: "Format start dan end harus YYYY-MM-DD."}}}
		}
		if endDate.Before(startDate) {
			return nil, &ValidationError{Fields: []response.FieldError{{Field: "end", Message: "Tanggal akhir tidak boleh lebih awal dari tanggal mulai."}}}
		}
		if endDate.Sub(startDate).Hours()/24 > maxCalendarRangeDays {
			return nil, &ValidationError{Fields: []response.FieldError{{Field: "range", Message: "Rentang kalender maksimal 93 hari per permintaan."}}}
		}
	}

	startUTC := startDate.UTC()
	endLocal := time.Date(endDate.Year(), endDate.Month(), endDate.Day(), 23, 59, 59, 0, loc)
	endUTC := endLocal.UTC()
	pgStartDate := pgtype.Date{Time: startDate, Valid: true}
	pgEndDate := pgtype.Date{Time: endDate, Valid: true}

	// Lookup starter Kuliah & Organisasi categories for consistent Category Calendar filtering
	var kuliahCatID, orgCatID *uuid.UUID
	kuliahColor := defaultColorKuliah
	orgColor := defaultColorOrg
	var kuliahCatName = "Kuliah"
	var orgCatName = "Organisasi"

	includeArchivedCats := false
	cats, err := s.queries.ListCategoriesByUser(ctx, sqlc.ListCategoriesByUserParams{
		UserID:          userID,
		IncludeArchived: &includeArchivedCats,
	})
	if err == nil {
		for _, c := range cats {
			slug := ""
			if c.Slug != nil {
				slug = strings.ToLower(*c.Slug)
			}
			nameLower := strings.ToLower(c.Name)
			if slug == "kuliah" || nameLower == "kuliah" {
				id := c.ID
				kuliahCatID = &id
				kuliahColor = c.ColorHex
				kuliahCatName = c.Name
			} else if slug == "organisasi" || nameLower == "organisasi" {
				id := c.ID
				orgCatID = &id
				orgColor = c.ColorHex
				orgCatName = c.Name
			}
		}
	}

	items := make([]CalendarItemDTO, 0, 64)

	// 1A. Task Work Sessions
	sessions, err := s.queries.ListCalendarWorkSessions(ctx, sqlc.ListCalendarWorkSessionsParams{
		UserID:  userID,
		StartAt: startUTC,
		EndAt:   endUTC,
	})
	if err != nil {
		return nil, err
	}
	for _, ws := range sessions {
		sLocal := ws.StartAt.In(loc)
		eLocal := ws.EndAt.In(loc)
		sHM := sLocal.Format("15:04")
		eHM := eLocal.Format("15:04")
		color := defaultColorPersonal
		if ws.CategoryColorHex != nil {
			color = *ws.CategoryColorHex
		}
		var sub *string
		if ws.CourseTitle != nil {
			sub = ws.CourseTitle
		} else if ws.OrgName != nil {
			sub = ws.OrgName
		} else {
			txt := "Sesi Kerja"
			sub = &txt
		}
		items = append(items, CalendarItemDTO{
			ID:           "ws:" + ws.ID.String(),
			SourceID:     ws.TaskID,
			SourceType:   "task",
			ActivityType: "work_session",
			Title:        ws.TaskTitle,
			Subtitle:     sub,
			Description:  ws.Notes,
			Date:         sLocal.Format("2006-01-02"),
			StartAt:      &ws.StartAt,
			EndAt:        &ws.EndAt,
			StartTime:    &sHM,
			EndTime:      &eHM,
			IsAllDay:     false,
			Status:       ws.Status,
			CategoryID:   nullUUIDPtr(ws.CategoryID),
			CategoryName: ws.CategoryName,
			ColorHex:     color,
			Href:         "/tasks/" + ws.TaskID.String(),
		})
	}

	// Preload recurrence rules & exceptions for recurring Tasks and Personal Events (prevents base duplication)
	recurringTasks, err := s.queries.ListRecurringTasksForCalendar(ctx, userID)
	if err != nil {
		return nil, err
	}
	recurringTaskIDs := make(map[uuid.UUID]bool, len(recurringTasks))
	for _, rt := range recurringTasks {
		recurringTaskIDs[rt.ID] = true
	}

	recurringEvents, err := s.queries.ListRecurringPersonalEventsForCalendar(ctx, userID)
	if err != nil {
		return nil, err
	}
	recurringEventIDs := make(map[uuid.UUID]bool, len(recurringEvents))
	for _, re := range recurringEvents {
		recurringEventIDs[re.ID] = true
	}

	allExceptions, err := s.queries.ListRecurrenceExceptionsByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	exceptionsByRule := make(map[uuid.UUID][]sqlc.RecurrenceException)
	for _, ex := range allExceptions {
		exceptionsByRule[ex.RuleID] = append(exceptionsByRule[ex.RuleID], ex)
	}

	// 1B. Non-Recurring Task Deadline Markers
	deadlines, err := s.queries.ListCalendarTaskDeadlines(ctx, sqlc.ListCalendarTaskDeadlinesParams{
		UserID:    userID,
		StartDate: pgStartDate,
		EndDate:   pgEndDate,
		StartAt:   startUTC,
		EndAt:     endUTC,
	})
	if err != nil {
		return nil, err
	}
	for _, dl := range deadlines {
		if recurringTaskIDs[dl.ID] {
			continue
		}
		color := defaultColorPersonal
		if dl.CategoryColorHex != nil {
			color = *dl.CategoryColorHex
		}
		subTxt := "Deadline Tugas"
		if dl.CourseTitle != nil {
			subTxt = *dl.CourseTitle
		} else if dl.OrgName != nil {
			subTxt = *dl.OrgName
		}
		item := CalendarItemDTO{
			ID:           "dl:" + dl.ID.String(),
			SourceID:     dl.ID,
			SourceType:   "task",
			ActivityType: "deadline_marker",
			Title:        dl.Title,
			Subtitle:     &subTxt,
			Location:     dl.SubmissionLocation,
			Status:       dl.Status,
			CategoryID:   nullUUIDPtr(dl.CategoryID),
			CategoryName: dl.CategoryName,
			ColorHex:     color,
			Href:         "/tasks/" + dl.ID.String(),
		}
		if dl.StartTime.Valid && dl.EndTime.Valid {
			var dayLocal time.Time
			if dl.DueAt != nil {
				localDue := dl.DueAt.In(loc)
				dayLocal = time.Date(localDue.Year(), localDue.Month(), localDue.Day(), 0, 0, 0, 0, loc)
			} else if dl.DueDate.Valid {
				dayLocal = time.Date(dl.DueDate.Time.Year(), dl.DueDate.Time.Month(), dl.DueDate.Time.Day(), 0, 0, 0, 0, loc)
			}
			if !dayLocal.IsZero() {
				sLoc := combineLocalDateTime(dayLocal, dl.StartTime, loc)
				eLoc := combineLocalDateTime(dayLocal, dl.EndTime, loc)
				sUTC := sLoc.UTC()
				eUTC := eLoc.UTC()
				sHM := formatPGTimeHHMM(dl.StartTime)
				eHM := formatPGTimeHHMM(dl.EndTime)
				item.Date = dayLocal.Format("2006-01-02")
				item.StartAt = &sUTC
				item.EndAt = &eUTC
				item.StartTime = &sHM
				item.EndTime = &eHM
				item.IsAllDay = false
			}
		} else if dl.DueAt != nil {
			localDue := dl.DueAt.In(loc)
			hm := localDue.Format("15:04")
			item.Date = localDue.Format("2006-01-02")
			item.StartAt = dl.DueAt
			item.StartTime = &hm
			item.IsAllDay = false
		} else if dl.DueDate.Valid {
			item.Date = dl.DueDate.Time.Format("2006-01-02")
			item.IsAllDay = true
		}
		if item.Date != "" {
			items = append(items, item)
		}
	}

	// 1C. Recurring Task Deadlines (Series + Exception)
	for _, rt := range recurringTasks {
		var anchor time.Time
		if rt.DueAt != nil {
			anchor = rt.DueAt.In(loc)
		} else if rt.DueDate.Valid {
			anchor = rt.DueDate.Time
		} else {
			continue
		}
		ruleSpec := recurrence.RuleSpecFromModel(sqlc.RecurrenceRule{
			ID:             rt.RuleID,
			Frequency:      rt.Frequency,
			IntervalCount:  rt.IntervalCount,
			Weekdays:       rt.Weekdays,
			DayOfMonth:     rt.DayOfMonth,
			EndType:        rt.EndType,
			UntilDate:      rt.UntilDate,
			MaxOccurrences: rt.MaxOccurrences,
		}, loc)
		projected := recurrence.ProjectOccurrences(anchor, startDate, endDate, ruleSpec, exceptionsByRule[rt.RuleID], loc)
		for _, occ := range projected {
			color := defaultColorPersonal
			if rt.CategoryColorHex != nil {
				color = *rt.CategoryColorHex
			}
			subTxt := "Tugas Berulang"
			if rt.CourseTitle != nil {
				subTxt = *rt.CourseTitle
			} else if rt.OrgName != nil {
				subTxt = *rt.OrgName
			}
			title := rt.Title
			if occ.OverrideTitle != nil && strings.TrimSpace(*occ.OverrideTitle) != "" {
				title = *occ.OverrideTitle
			}
			status := rt.Status
			if occ.OverrideStatus != nil && strings.TrimSpace(*occ.OverrideStatus) != "" {
				status = *occ.OverrideStatus
			}
			ruleIDCopy := rt.RuleID
			occDateCopy := occ.OccurrenceDate
			item := CalendarItemDTO{
				ID:               fmt.Sprintf("dl:%s:%s", rt.ID.String(), occ.OccurrenceDate),
				SourceID:         rt.ID,
				SourceType:       "task",
				ActivityType:     "deadline_marker",
				Title:            title,
				Subtitle:         &subTxt,
				Location:         rt.SubmissionLocation,
				Date:             occ.EffectiveDate,
				Status:           status,
				CategoryID:       nullUUIDPtr(rt.CategoryID),
				CategoryName:     rt.CategoryName,
				ColorHex:         color,
				Href:             "/tasks/" + rt.ID.String(),
				IsRecurring:      true,
				RecurrenceRuleID: &ruleIDCopy,
				OccurrenceDate:   &occDateCopy,
			}
			if occ.OverrideStartAt != nil {
				sLocal := occ.OverrideStartAt.In(loc)
				hm := sLocal.Format("15:04")
				item.StartAt = occ.OverrideStartAt
				item.StartTime = &hm
				item.IsAllDay = false
			} else if rt.StartTime.Valid && rt.EndTime.Valid {
				effParsed, _ := time.ParseInLocation("2006-01-02", occ.EffectiveDate, loc)
				sLoc := combineLocalDateTime(effParsed, rt.StartTime, loc)
				eLoc := combineLocalDateTime(effParsed, rt.EndTime, loc)
				sUTC := sLoc.UTC()
				eUTC := eLoc.UTC()
				sHM := formatPGTimeHHMM(rt.StartTime)
				eHM := formatPGTimeHHMM(rt.EndTime)
				item.StartAt = &sUTC
				item.EndAt = &eUTC
				item.StartTime = &sHM
				item.EndTime = &eHM
				item.IsAllDay = false
			} else if rt.DueAt != nil {
				effParsed, _ := time.ParseInLocation("2006-01-02", occ.EffectiveDate, loc)
				baseLocal := rt.DueAt.In(loc)
				shifted := time.Date(effParsed.Year(), effParsed.Month(), effParsed.Day(), baseLocal.Hour(), baseLocal.Minute(), baseLocal.Second(), 0, loc)
				shiftedUTC := shifted.UTC()
				hm := shifted.Format("15:04")
				item.StartAt = &shiftedUTC
				item.StartTime = &hm
				item.IsAllDay = false
			} else {
				item.IsAllDay = true
			}
			items = append(items, item)
		}
	}

	// 2. Habits (ONLY daily & selected_days, excluding weekly_quota)
	habitItems, err := s.collectHabitOccurrences(ctx, userID, startDate, endDate, loc)
	if err != nil {
		return nil, err
	}
	items = append(items, habitItems...)

	// 3. Weekly Routines (expanded per matching day in range)
	routines, err := s.queries.ListWeeklyRoutinesByUser(ctx, sqlc.ListWeeklyRoutinesByUserParams{
		UserID: userID,
	})
	if err != nil {
		return nil, err
	}
	for d := startDate; !d.After(endDate); d = d.AddDate(0, 0, 1) {
		wd := weekdayName(d)
		dateStr := d.Format("2006-01-02")
		for _, wr := range routines {
			if wr.DayOfWeek != wd {
				continue
			}
			sLoc := combineLocalDateTime(d, wr.StartTime, loc)
			eLoc := combineLocalDateTime(d, wr.EndTime, loc)
			sUTC := sLoc.UTC()
			eUTC := eLoc.UTC()
			sHM := formatPGTimeHHMM(wr.StartTime)
			eHM := formatPGTimeHHMM(wr.EndTime)
			subTxt := "Rutinitas Mingguan"
			color := wr.ColorHex
			if strings.TrimSpace(color) == "" && wr.CategoryColorHex != nil {
				color = *wr.CategoryColorHex
			}
			if strings.TrimSpace(color) == "" {
				color = defaultColorPersonal
			}
			items = append(items, CalendarItemDTO{
				ID:           fmt.Sprintf("wr:%s:%s", wr.ID.String(), dateStr),
				SourceID:     wr.ID,
				SourceType:   "weekly_routine",
				ActivityType: "weekly_routine",
				Title:        wr.Title,
				Subtitle:     &subTxt,
				Description:  wr.Description,
				Location:     wr.Location,
				Date:         dateStr,
				StartAt:      &sUTC,
				EndAt:        &eUTC,
				StartTime:    &sHM,
				EndTime:      &eHM,
				IsAllDay:     false,
				Status:       "planned",
				CategoryID:   nullUUIDPtr(wr.CategoryID),
				CategoryName: wr.CategoryName,
				ColorHex:     color,
				Href:         "/routines",
			})
		}
	}

	// 4. Goals (Milestones + Goal Target Dates)
	milestones, err := s.queries.ListCalendarGoalMilestones(ctx, sqlc.ListCalendarGoalMilestonesParams{
		UserID:    userID,
		StartDate: pgStartDate,
		EndDate:   pgEndDate,
	})
	if err != nil {
		return nil, err
	}
	for _, m := range milestones {
		if !m.TargetDate.Valid {
			continue
		}
		color := defaultColorGoal
		if m.CategoryColorHex != nil {
			color = *m.CategoryColorHex
		}
		subTxt := "Milestone: " + m.GoalTitle
		items = append(items, CalendarItemDTO{
			ID:           "ms:" + m.ID.String(),
			SourceID:     m.GoalID,
			SourceType:   "goal",
			ActivityType: "milestone",
			Title:        m.Title,
			Subtitle:     &subTxt,
			Date:         m.TargetDate.Time.Format("2006-01-02"),
			IsAllDay:     true,
			Status:       m.Status,
			CategoryID:   nullUUIDPtr(m.CategoryID),
			CategoryName: m.CategoryName,
			ColorHex:     color,
			Href:         "/goals/" + m.GoalID.String(),
		})
	}

	goalTargets, err := s.queries.ListCalendarGoalTargets(ctx, sqlc.ListCalendarGoalTargetsParams{
		UserID:    userID,
		StartDate: pgStartDate,
		EndDate:   pgEndDate,
	})
	if err != nil {
		return nil, err
	}
	for _, g := range goalTargets {
		if !g.TargetDate.Valid {
			continue
		}
		color := defaultColorGoal
		if g.CategoryColorHex != nil {
			color = *g.CategoryColorHex
		}
		subTxt := "Target Goal"
		items = append(items, CalendarItemDTO{
			ID:           "gt:" + g.ID.String(),
			SourceID:     g.ID,
			SourceType:   "goal",
			ActivityType: "milestone",
			Title:        g.Title,
			Subtitle:     &subTxt,
			Date:         g.TargetDate.Time.Format("2006-01-02"),
			IsAllDay:     true,
			Status:       g.Status,
			CategoryID:   nullUUIDPtr(g.CategoryID),
			CategoryName: g.CategoryName,
			ColorHex:     color,
			Href:         "/goals/" + g.ID.String(),
		})
	}

	// 5A. Academic Class Sessions
	includeArchivedCourses := false
	courses, err := s.queries.ListCoursesByUser(ctx, sqlc.ListCoursesByUserParams{
		UserID:          userID,
		IncludeArchived: &includeArchivedCourses,
	})
	if err != nil {
		return nil, err
	}
	for d := startDate; !d.After(endDate); d = d.AddDate(0, 0, 1) {
		wd := weekdayName(d)
		dateStr := d.Format("2006-01-02")
		for _, cr := range courses {
			if cr.DayOfWeek != wd {
				continue
			}
			sLoc := combineLocalDateTime(d, cr.StartTime, loc)
			eLoc := combineLocalDateTime(d, cr.EndTime, loc)
			sUTC := sLoc.UTC()
			eUTC := eLoc.UTC()
			sHM := formatPGTimeHHMM(cr.StartTime)
			eHM := formatPGTimeHHMM(cr.EndTime)
			color := kuliahColor
			if cr.ColorHex != nil && strings.TrimSpace(*cr.ColorHex) != "" {
				color = *cr.ColorHex
			}
			subTxt := "Jadwal Kuliah"
			if cr.ClassCode != nil && strings.TrimSpace(*cr.ClassCode) != "" {
				subTxt = *cr.ClassCode
			}
			items = append(items, CalendarItemDTO{
				ID:           fmt.Sprintf("cs:%s:%s", cr.ID.String(), dateStr),
				SourceID:     cr.ID,
				SourceType:   "academic",
				ActivityType: "class_session",
				Title:        cr.Title,
				Subtitle:     &subTxt,
				Location:     cr.Room,
				Date:         dateStr,
				StartAt:      &sUTC,
				EndAt:        &eUTC,
				StartTime:    &sHM,
				EndTime:      &eHM,
				IsAllDay:     false,
				Status:       "planned",
				CategoryID:   kuliahCatID,
				CategoryName: &kuliahCatName,
				ColorHex:     color,
				Href:         "/courses/" + cr.ID.String(),
			})
		}
	}

	// 5B. Course Exams (UTS / UAS)
	exams, err := s.queries.ListCalendarCourseExams(ctx, sqlc.ListCalendarCourseExamsParams{
		UserID:  userID,
		StartAt: startUTC,
		EndAt:   endUTC,
	})
	if err != nil {
		return nil, err
	}
	for _, ex := range exams {
		if ex.ExamAt == nil {
			continue
		}
		exLocal := ex.ExamAt.In(loc)
		hm := exLocal.Format("15:04")
		color := kuliahColor
		if ex.CourseColorHex != nil && strings.TrimSpace(*ex.CourseColorHex) != "" {
			color = *ex.CourseColorHex
		}
		subTxt := strings.ToUpper(ex.ExamType) + " • " + ex.CourseTitle
		items = append(items, CalendarItemDTO{
			ID:           "ex:" + ex.ID.String(),
			SourceID:     ex.CourseID,
			SourceType:   "academic",
			ActivityType: "exam",
			Title:        ex.Title,
			Subtitle:     &subTxt,
			Description:  ex.Description,
			Location:     ex.CourseRoom,
			Date:         exLocal.Format("2006-01-02"),
			StartAt:      ex.ExamAt,
			StartTime:    &hm,
			IsAllDay:     false,
			Status:       "planned",
			CategoryID:   kuliahCatID,
			CategoryName: &kuliahCatName,
			ColorHex:     color,
			Href:         "/courses/" + ex.CourseID.String(),
		})
	}

	// 6. Organisation Agendas
	agendas, err := s.queries.ListCalendarOrgAgendas(ctx, sqlc.ListCalendarOrgAgendasParams{
		UserID:    userID,
		StartDate: pgStartDate,
		EndDate:   pgEndDate,
	})
	if err != nil {
		return nil, err
	}
	for _, ag := range agendas {
		if !ag.AgendaDate.Valid {
			continue
		}
		dateStr := ag.AgendaDate.Time.Format("2006-01-02")
		subTxt := ag.OrgName
		item := CalendarItemDTO{
			ID:           "oa:" + ag.ID.String(),
			SourceID:     ag.OrgID,
			SourceType:   "org_agenda",
			ActivityType: "org_agenda",
			Title:        ag.Title,
			Subtitle:     &subTxt,
			Description:  ag.Description,
			Location:     ag.Location,
			Date:         dateStr,
			IsAllDay:     !ag.StartTime.Valid,
			Status:       ag.Status,
			CategoryID:   orgCatID,
			CategoryName: &orgCatName,
			ColorHex:     orgColor,
			Href:         "/organisations/" + ag.OrgID.String(),
		}
		if ag.StartTime.Valid {
			sLoc := combineLocalDateTime(ag.AgendaDate.Time, ag.StartTime, loc)
			sUTC := sLoc.UTC()
			sHM := formatPGTimeHHMM(ag.StartTime)
			item.StartAt = &sUTC
			item.StartTime = &sHM
			if ag.EndTime.Valid {
				eLoc := combineLocalDateTime(ag.AgendaDate.Time, ag.EndTime, loc)
				eUTC := eLoc.UTC()
				eHM := formatPGTimeHHMM(ag.EndTime)
				item.EndAt = &eUTC
				item.EndTime = &eHM
			}
		}
		items = append(items, item)
	}

	// 7. Personal Events
	events, err := s.queries.ListPersonalEventsByUser(ctx, sqlc.ListPersonalEventsByUserParams{
		UserID:    userID,
		StartDate: pgStartDate,
		EndDate:   pgEndDate,
		StartTs:   &startUTC,
		EndTs:     &endUTC,
	})
	if err != nil {
		return nil, err
	}
	for _, ev := range events {
		if recurringEventIDs[ev.ID] {
			continue
		}
		color := defaultColorPersonal
		if ev.CategoryColorHex != nil {
			color = *ev.CategoryColorHex
		}
		subTxt := "Acara Pribadi"
		item := CalendarItemDTO{
			ID:           "pe:" + ev.ID.String(),
			SourceID:     ev.ID,
			SourceType:   "personal_event",
			ActivityType: "personal_event",
			Title:        ev.Title,
			Subtitle:     &subTxt,
			Description:  ev.Description,
			Location:     ev.Location,
			IsAllDay:     ev.IsAllDay,
			Status:       "planned",
			CategoryID:   nullUUIDPtr(ev.CategoryID),
			CategoryName: ev.CategoryName,
			ColorHex:     color,
		}
		if ev.IsAllDay && ev.EventDate.Valid {
			item.Date = ev.EventDate.Time.Format("2006-01-02")
		} else if ev.StartAt != nil {
			sLocal := ev.StartAt.In(loc)
			sHM := sLocal.Format("15:04")
			item.Date = sLocal.Format("2006-01-02")
			item.StartAt = ev.StartAt
			item.StartTime = &sHM
			if ev.EndAt != nil {
				eHM := ev.EndAt.In(loc).Format("15:04")
				item.EndAt = ev.EndAt
				item.EndTime = &eHM
			}
		}
		if item.Date != "" {
			item.Href = "/calendar/day/" + item.Date
			items = append(items, item)
		}
	}

	// 7B. Recurring Personal Events (Series + Exception)
	for _, ev := range recurringEvents {
		var anchor time.Time
		if ev.IsAllDay && ev.EventDate.Valid {
			anchor = ev.EventDate.Time
		} else if ev.StartAt != nil {
			anchor = ev.StartAt.In(loc)
		} else {
			continue
		}
		ruleSpec := recurrence.RuleSpecFromModel(sqlc.RecurrenceRule{
			ID:             ev.RuleID,
			Frequency:      ev.Frequency,
			IntervalCount:  ev.IntervalCount,
			Weekdays:       ev.Weekdays,
			DayOfMonth:     ev.DayOfMonth,
			EndType:        ev.EndType,
			UntilDate:      ev.UntilDate,
			MaxOccurrences: ev.MaxOccurrences,
		}, loc)
		projected := recurrence.ProjectOccurrences(anchor, startDate, endDate, ruleSpec, exceptionsByRule[ev.RuleID], loc)
		for _, occ := range projected {
			color := defaultColorPersonal
			if ev.CategoryColorHex != nil {
				color = *ev.CategoryColorHex
			}
			subTxt := "Acara Berulang"
			title := ev.Title
			if occ.OverrideTitle != nil && strings.TrimSpace(*occ.OverrideTitle) != "" {
				title = *occ.OverrideTitle
			}
			desc := ev.Description
			if occ.Notes != nil && strings.TrimSpace(*occ.Notes) != "" {
				desc = occ.Notes
			}
			status := "planned"
			if occ.OverrideStatus != nil && strings.TrimSpace(*occ.OverrideStatus) != "" {
				status = *occ.OverrideStatus
			}
			ruleIDCopy := ev.RuleID
			occDateCopy := occ.OccurrenceDate
			item := CalendarItemDTO{
				ID:               fmt.Sprintf("pe:%s:%s", ev.ID.String(), occ.OccurrenceDate),
				SourceID:         ev.ID,
				SourceType:       "personal_event",
				ActivityType:     "personal_event",
				Title:            title,
				Subtitle:         &subTxt,
				Description:      desc,
				Location:         ev.Location,
				Date:             occ.EffectiveDate,
				Status:           status,
				CategoryID:       nullUUIDPtr(ev.CategoryID),
				CategoryName:     ev.CategoryName,
				ColorHex:         color,
				Href:             "/calendar/day/" + occ.EffectiveDate,
				IsRecurring:      true,
				RecurrenceRuleID: &ruleIDCopy,
				OccurrenceDate:   &occDateCopy,
			}
			if occ.OverrideStartAt != nil {
				sLocal := occ.OverrideStartAt.In(loc)
				sHM := sLocal.Format("15:04")
				item.StartAt = occ.OverrideStartAt
				item.StartTime = &sHM
				item.IsAllDay = false
				if occ.OverrideEndAt != nil {
					eHM := occ.OverrideEndAt.In(loc).Format("15:04")
					item.EndAt = occ.OverrideEndAt
					item.EndTime = &eHM
				}
			} else if !ev.IsAllDay && ev.StartAt != nil {
				effParsed, _ := time.ParseInLocation("2006-01-02", occ.EffectiveDate, loc)
				baseLocal := ev.StartAt.In(loc)
				sLoc := time.Date(effParsed.Year(), effParsed.Month(), effParsed.Day(), baseLocal.Hour(), baseLocal.Minute(), baseLocal.Second(), 0, loc)
				sUTC := sLoc.UTC()
				sHM := sLoc.Format("15:04")
				item.StartAt = &sUTC
				item.StartTime = &sHM
				item.IsAllDay = false
				if ev.EndAt != nil {
					dur := ev.EndAt.Sub(*ev.StartAt)
					eUTC := sUTC.Add(dur)
					eHM := eUTC.In(loc).Format("15:04")
					item.EndAt = &eUTC
					item.EndTime = &eHM
				}
			} else {
				item.IsAllDay = true
			}
			items = append(items, item)
		}
	}

	filtered := FilterCalendarItems(items, filter)
	sort.Slice(filtered, func(i, j int) bool {
		if filtered[i].Date != filtered[j].Date {
			return filtered[i].Date < filtered[j].Date
		}
		if filtered[i].IsAllDay != filtered[j].IsAllDay {
			return filtered[i].IsAllDay
		}
		if filtered[i].StartAt != nil && filtered[j].StartAt != nil {
			if !filtered[i].StartAt.Equal(*filtered[j].StartAt) {
				return filtered[i].StartAt.Before(*filtered[j].StartAt)
			}
		}
		return filtered[i].Title < filtered[j].Title
	})
	return filtered, nil
}

func (s *Service) collectHabitOccurrences(ctx context.Context, userID uuid.UUID, startDate, endDate time.Time, loc *time.Location) ([]CalendarItemDTO, error) {
	includeArchived := false
	habits, err := s.queries.ListHabitsByUser(ctx, sqlc.ListHabitsByUserParams{
		UserID:          userID,
		IncludeArchived: &includeArchived,
	})
	if err != nil {
		return nil, err
	}
	if len(habits) == 0 {
		return nil, nil
	}

	days, err := s.queries.ListHabitScheduleDaysByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	dayMap := make(map[uuid.UUID]map[string]bool)
	for _, sd := range days {
		if _, ok := dayMap[sd.HabitID]; !ok {
			dayMap[sd.HabitID] = make(map[string]bool)
		}
		dayMap[sd.HabitID][sd.DayOfWeek] = sd.IsRestDay
	}

	logs, err := s.queries.ListHabitLogsByUser(ctx, sqlc.ListHabitLogsByUserParams{
		UserID:   userID,
		FromDate: pgtype.Date{Time: startDate, Valid: true},
	})
	if err != nil {
		return nil, err
	}
	logTotals := make(map[uuid.UUID]map[string]float64)
	for _, l := range logs {
		if !l.LogDate.Valid {
			continue
		}
		ds := l.LogDate.Time.Format("2006-01-02")
		if _, ok := logTotals[l.HabitID]; !ok {
			logTotals[l.HabitID] = make(map[string]float64)
		}
		logTotals[l.HabitID][ds] += l.Value
	}

	excs, err := s.queries.ListHabitExceptionsByUser(ctx, sqlc.ListHabitExceptionsByUserParams{
		UserID:   userID,
		FromDate: pgtype.Date{Time: startDate, Valid: true},
	})
	if err != nil {
		return nil, err
	}
	excMap := make(map[uuid.UUID]map[string]string)
	for _, ex := range excs {
		if !ex.ExceptionDate.Valid {
			continue
		}
		ds := ex.ExceptionDate.Time.Format("2006-01-02")
		if _, ok := excMap[ex.HabitID]; !ok {
			excMap[ex.HabitID] = make(map[string]string)
		}
		excMap[ex.HabitID][ds] = ex.ExceptionType
	}

	dailyStates, err := s.queries.ListHabitDailyStatesByUser(ctx, sqlc.ListHabitDailyStatesByUserParams{
		UserID:   userID,
		FromDate: pgtype.Date{Time: startDate, Valid: true},
	})
	if err != nil {
		return nil, err
	}
	stateMap := make(map[uuid.UUID]map[string]string)
	for _, st := range dailyStates {
		if !st.StateDate.Valid {
			continue
		}
		ds := st.StateDate.Time.Format("2006-01-02")
		if _, ok := stateMap[st.HabitID]; !ok {
			stateMap[st.HabitID] = make(map[string]string)
		}
		stateMap[st.HabitID][ds] = st.Status
	}

	out := make([]CalendarItemDTO, 0)
	for d := startDate; !d.After(endDate); d = d.AddDate(0, 0, 1) {
		wd := weekdayName(d)
		dateStr := d.Format("2006-01-02")
		for _, h := range habits {
			// STRICT PRD rule: exclude weekly_quota habits without fixed days.
			if h.ScheduleType == "weekly_quota" {
				continue
			}

			createdLocal := h.CreatedAt.In(loc)
			createdDay := time.Date(createdLocal.Year(), createdLocal.Month(), createdLocal.Day(), 0, 0, 0, 0, loc)
			if d.Before(createdDay) {
				continue
			}

			sched := dayMap[h.ID]
			if h.ScheduleType == "daily" {
				if isRest, exists := sched[wd]; exists && isRest {
					continue
				}
			} else if h.ScheduleType == "selected_days" {
				if isRest, exists := sched[wd]; !exists || isRest {
					continue
				}
			}

			status := "pending"
			if exType, hasEx := excMap[h.ID][dateStr]; hasEx {
				status = exType
			} else {
				val := logTotals[h.ID][dateStr]
				if h.HabitType == "binary" && val >= 1 {
					status = "completed"
				} else if h.HabitType == "measurable" && h.TargetValue != nil && *h.TargetValue > 0 && val >= *h.TargetValue {
					status = "completed"
				} else if stVal, hasSt := stateMap[h.ID][dateStr]; hasSt && stVal == "in_progress" {
					status = "in_progress"
				}
			}

			color := defaultColorPersonal
			if h.CategoryColorHex != nil {
				color = *h.CategoryColorHex
			}
			subTxt := "Kebiasaan"
			calItem := CalendarItemDTO{
				ID:           fmt.Sprintf("hb:%s:%s", h.ID.String(), dateStr),
				SourceID:     h.ID,
				SourceType:   "habit",
				ActivityType: "habit_occurrence",
				Title:        h.Title,
				Subtitle:     &subTxt,
				Date:         dateStr,
				IsAllDay:     true,
				Status:       status,
				CategoryID:   nullUUIDPtr(h.CategoryID),
				CategoryName: h.CategoryName,
				ColorHex:     color,
				Href:         "/habits",
			}
			if h.StartTime.Valid && h.EndTime.Valid {
				sLoc := combineLocalDateTime(d, h.StartTime, loc)
				eLoc := combineLocalDateTime(d, h.EndTime, loc)
				sUTC := sLoc.UTC()
				eUTC := eLoc.UTC()
				sHM := formatPGTimeHHMM(h.StartTime)
				eHM := formatPGTimeHHMM(h.EndTime)
				calItem.StartAt = &sUTC
				calItem.EndAt = &eUTC
				calItem.StartTime = &sHM
				calItem.EndTime = &eHM
				calItem.IsAllDay = false
			}
			out = append(out, calItem)
		}
	}
	return out, nil
}

// FilterCalendarItems implements OR within each non-empty filter group and AND across groups.
func FilterCalendarItems(items []CalendarItemDTO, f CalendarFilters) []CalendarItemDTO {
	if len(f.CategoryIDs) == 0 && len(f.SourceTypes) == 0 && len(f.ActivityTypes) == 0 && len(f.Statuses) == 0 {
		return items
	}

	catSet := toLowerSet(f.CategoryIDs)
	srcSet := toLowerSet(f.SourceTypes)
	actSet := toLowerSet(f.ActivityTypes)
	stSet := toLowerSet(f.Statuses)

	out := make([]CalendarItemDTO, 0, len(items))
	for _, it := range items {
		if len(catSet) > 0 {
			if it.CategoryID == nil {
				if !catSet["uncategorized"] {
					continue
				}
			} else if !catSet[strings.ToLower(it.CategoryID.String())] {
				continue
			}
		}
		if len(srcSet) > 0 && !srcSet[strings.ToLower(it.SourceType)] {
			continue
		}
		if len(actSet) > 0 && !actSet[strings.ToLower(it.ActivityType)] {
			continue
		}
		if len(stSet) > 0 && !stSet[strings.ToLower(it.Status)] {
			continue
		}
		out = append(out, it)
	}
	return out
}

func toLowerSet(vals []string) map[string]bool {
	m := make(map[string]bool, len(vals))
	for _, v := range vals {
		t := strings.ToLower(strings.TrimSpace(v))
		if t != "" {
			m[t] = true
		}
	}
	return m
}

package habits

import (
	"context"
	"errors"
	"fmt"
	"math"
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
	ErrHabitNotFound     = errors.New("habit not found")
	ErrLogNotFound       = errors.New("habit log not found")
	ErrExceptionNotFound = errors.New("habit exception not found")
)

type ValidationError struct {
	Fields []response.FieldError
}

func (v *ValidationError) Error() string {
	return "validation failed"
}

type TaskSyncHook interface {
	SyncFromHabit(ctx context.Context, userID, habitID uuid.UUID, dateStr, habitStatus string) error
}

type Service struct {
	pool         *pgxpool.Pool
	queries      sqlc.Querier
	taskSyncHook TaskSyncHook
}

func NewService(pool *pgxpool.Pool, queries sqlc.Querier) *Service {
	return &Service{pool: pool, queries: queries}
}

func (s *Service) SetTaskSyncHook(hook TaskSyncHook) {
	s.taskSyncHook = hook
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

func pgTimePtr(t pgtype.Time) *string {
	if !t.Valid || t.Microseconds < 0 {
		return nil
	}
	totalMins := t.Microseconds / 60_000_000
	h := totalMins / 60
	m := totalMins % 60
	s := fmt.Sprintf("%02d:%02d", h, m)
	return &s
}

func isValidDailyHabitStatus(s string) bool {
	return s == "pending" || s == "in_progress" || s == "completed"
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

func isValidHabitType(t string) bool {
	return t == "binary" || t == "measurable"
}

func isValidScheduleType(s string) bool {
	return s == "daily" || s == "selected_days" || s == "weekly_quota"
}

func isValidWeekday(d string) bool {
	switch d {
	case "monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday":
		return true
	default:
		return false
	}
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

func ValidateHabitSpec(title, habitType, scheduleType string, targetValue *float64, weeklyQuota *int32, scheduleDays []ScheduleDayDTO) (normalizedDays []ScheduleDayDTO, errs []response.FieldError) {
	trimmedTitle := strings.TrimSpace(title)
	if trimmedTitle == "" {
		errs = append(errs, response.FieldError{Field: "title", Message: "Nama kebiasaan wajib diisi."})
	} else if len([]rune(trimmedTitle)) > 200 {
		errs = append(errs, response.FieldError{Field: "title", Message: "Nama kebiasaan maksimal 200 karakter."})
	}

	if !isValidHabitType(habitType) {
		errs = append(errs, response.FieldError{Field: "habit_type", Message: "Tipe kebiasaan harus binary atau measurable."})
	}
	if !isValidScheduleType(scheduleType) {
		errs = append(errs, response.FieldError{Field: "schedule_type", Message: "Tipe jadwal harus daily, selected_days, atau weekly_quota."})
	}

	if habitType == "measurable" {
		if targetValue == nil || *targetValue <= 0 {
			errs = append(errs, response.FieldError{Field: "target_value", Message: "Target nilai (> 0) wajib diisi untuk kebiasaan terukur (measurable)."})
		}
	} else if targetValue != nil && *targetValue <= 0 {
		errs = append(errs, response.FieldError{Field: "target_value", Message: "Target nilai harus lebih besar dari 0."})
	}

	if scheduleType == "weekly_quota" {
		if weeklyQuota == nil || *weeklyQuota < 1 || *weeklyQuota > 7 {
			errs = append(errs, response.FieldError{Field: "weekly_quota", Message: "Kuota mingguan harus antara 1 sampai 7 hari."})
		}
	} else if weeklyQuota != nil && (*weeklyQuota < 1 || *weeklyQuota > 7) {
		errs = append(errs, response.FieldError{Field: "weekly_quota", Message: "Kuota mingguan harus antara 1 sampai 7 hari."})
	}

	seen := make(map[string]bool)
	for _, sd := range scheduleDays {
		d := strings.ToLower(strings.TrimSpace(sd.DayOfWeek))
		if !isValidWeekday(d) {
			errs = append(errs, response.FieldError{Field: "schedule_days", Message: "Hari jadwal harus monday sampai sunday."})
			break
		}
		if !seen[d] {
			seen[d] = true
			normalizedDays = append(normalizedDays, ScheduleDayDTO{DayOfWeek: d, IsRestDay: sd.IsRestDay})
		}
	}

	if scheduleType == "selected_days" {
		activeCount := 0
		for _, sd := range normalizedDays {
			if !sd.IsRestDay {
				activeCount++
			}
		}
		if activeCount == 0 {
			errs = append(errs, response.FieldError{Field: "schedule_days", Message: "Pilih minimal 1 hari aktif untuk jadwal hari tertentu."})
		}
	}

	return normalizedDays, errs
}

func (s *Service) resolveUserClock(ctx context.Context, userID uuid.UUID) (today time.Time, weekStart string) {
	tzName := "Asia/Jakarta"
	weekStart = "monday"
	if prefs, err := s.queries.GetUserPreferences(ctx, userID); err == nil {
		if strings.TrimSpace(prefs.Timezone) != "" {
			tzName = prefs.Timezone
		}
		if prefs.WeekStart == "sunday" || prefs.WeekStart == "monday" {
			weekStart = prefs.WeekStart
		}
	}
	loc, err := time.LoadLocation(tzName)
	if err != nil {
		loc = time.FixedZone("WIB", 7*3600)
	}
	now := time.Now().In(loc)
	today = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	return today, weekStart
}

func weekStartOf(d time.Time, weekStart string) time.Time {
	wd := int(d.Weekday()) // 0=Sun..6=Sat
	var diff int
	if weekStart == "sunday" {
		diff = wd
	} else {
		if wd == 0 {
			diff = 6
		} else {
			diff = wd - 1
		}
	}
	return d.AddDate(0, 0, -diff)
}

type HabitComputedMetrics struct {
	DailyStreak    int
	WeeklyStreak   int
	WeekUniqueDays int
	TodayValue     float64
	TodayPercent   int
	TodayCompleted bool
	TodayStatus    string
	TodayScheduled bool
	TodayException *HabitExceptionDTO
	RecentDays     []DailySummaryDTO
}

// ComputeHabitMetrics deterministically computes multi-log aggregates, daily/weekly streaks,
// rest/skip exceptions, and 30-day history from database records.
func ComputeHabitMetrics(
	habitType string,
	scheduleType string,
	targetValue *float64,
	weeklyQuota *int32,
	scheduleDays []ScheduleDayDTO,
	exceptions []sqlc.HabitScheduleException,
	logs []sqlc.HabitLog,
	today time.Time,
	weekStart string,
) HabitComputedMetrics {
	return ComputeHabitMetricsWithStates(habitType, scheduleType, targetValue, weeklyQuota, scheduleDays, exceptions, logs, nil, today, weekStart)
}

func ComputeHabitMetricsWithStates(
	habitType string,
	scheduleType string,
	targetValue *float64,
	weeklyQuota *int32,
	scheduleDays []ScheduleDayDTO,
	exceptions []sqlc.HabitScheduleException,
	logs []sqlc.HabitLog,
	dailyStates []sqlc.HabitDailyState,
	today time.Time,
	weekStart string,
) HabitComputedMetrics {
	target := 1.0
	if habitType == "measurable" && targetValue != nil && *targetValue > 0 {
		target = *targetValue
	}

	// Aggregate logs by date (allowing >100% actual sums cleanly)
	dailyTotals := make(map[string]float64)
	for _, l := range logs {
		if l.LogDate.Valid {
			key := l.LogDate.Time.Format("2006-01-02")
			dailyTotals[key] += l.Value
		}
	}

	// Index exceptions by date
	exMap := make(map[string]HabitExceptionDTO)
	for _, e := range exceptions {
		if e.ExceptionDate.Valid {
			dto := ExceptionFromModel(e)
			exMap[dto.ExceptionDate] = dto
		}
	}

	// Index schedule days
	dayCfg := make(map[string]ScheduleDayDTO, len(scheduleDays))
	selectedActiveCount := 0
	fixedRestCount := 0
	for _, d := range scheduleDays {
		dayCfg[d.DayOfWeek] = d
		if d.IsRestDay {
			fixedRestCount++
		} else {
			selectedActiveCount++
		}
	}

	isScheduledOnDate := func(d time.Time) (scheduled bool, ex *HabitExceptionDTO) {
		key := d.Format("2006-01-02")
		if found, ok := exMap[key]; ok {
			copyEx := found
			if found.ExceptionType == "rest_day" {
				return false, &copyEx
			}
			// skip_day means day was scheduled/skipped
			return true, &copyEx
		}

		wd := weekdayName(d)
		switch scheduleType {
		case "daily":
			if cfg, ok := dayCfg[wd]; ok && cfg.IsRestDay {
				return false, nil
			}
			return true, nil
		case "selected_days":
			if cfg, ok := dayCfg[wd]; ok && !cfg.IsRestDay {
				return true, nil
			}
			return false, nil
		case "weekly_quota":
			return true, nil
		default:
			return true, nil
		}
	}

	isDayMet := func(key string) bool {
		return dailyTotals[key] >= target-1e-9
	}

	// Daily streak calculation (for fixed/selected schedules; for weekly_quota we still compute consecutive active days as reference)
	dailyStreak := 0
	todayKey := today.Format("2006-01-02")
	todayMet := isDayMet(todayKey)
	todaySched, todayEx := isScheduledOnDate(today)
	todaySkipped := todayEx != nil && todayEx.ExceptionType == "skip_day"

	if scheduleType != "weekly_quota" {
		if !todaySkipped {
			startOffset := 1
			if todayMet {
				dailyStreak = 1
				startOffset = 1
			}
			// Walk backwards from yesterday up to 365 days
			for i := startOffset; i <= 365; i++ {
				cur := today.AddDate(0, 0, -i)
				key := cur.Format("2006-01-02")
				sched, ex := isScheduledOnDate(cur)
				if ex != nil && ex.ExceptionType == "skip_day" {
					break
				}
				if !sched {
					// Rest day or non-scheduled weekday preserves streak
					continue
				}
				if isDayMet(key) {
					dailyStreak++
				} else {
					break
				}
			}
		}
	}

	// Weekly streak calculation anchored by user weekStart ("monday"|"sunday")
	quotaTarget := 7
	if scheduleType == "weekly_quota" && weeklyQuota != nil && *weeklyQuota > 0 {
		quotaTarget = int(*weeklyQuota)
	} else if scheduleType == "selected_days" && selectedActiveCount > 0 {
		quotaTarget = selectedActiveCount
	} else if scheduleType == "daily" {
		quotaTarget = 7 - fixedRestCount
		if quotaTarget < 1 {
			quotaTarget = 1
		}
	}

	countUniqueMetInWeek := func(wStart time.Time) int {
		unique := 0
		for i := 0; i < 7; i++ {
			cur := wStart.AddDate(0, 0, i)
			if cur.After(today) {
				break
			}
			if isDayMet(cur.Format("2006-01-02")) {
				unique++
			}
		}
		return unique
	}

	curWeekStart := weekStartOf(today, weekStart)
	curWeekUnique := countUniqueMetInWeek(curWeekStart)

	weeklyStreak := 0
	weekOffset := 1
	if curWeekUnique >= quotaTarget {
		weeklyStreak = 1
	}
	for w := weekOffset; w <= 52; w++ {
		ws := curWeekStart.AddDate(0, 0, -7*w)
		if countUniqueMetInWeek(ws) >= quotaTarget {
			weeklyStreak++
		} else {
			break
		}
	}

	todayVal := dailyTotals[todayKey]
	todayPct := int(math.Round((todayVal / target) * 100))

	stateMap := make(map[string]string, len(dailyStates))
	for _, ds := range dailyStates {
		if ds.StateDate.Valid {
			stateMap[ds.StateDate.Time.Format("2006-01-02")] = ds.Status
		}
	}

	resolveStatusOnDate := func(key string, completed bool) string {
		if completed {
			return "completed"
		}
		if st, ok := stateMap[key]; ok && st == "in_progress" {
			return "in_progress"
		}
		return "pending"
	}

	// Build 31-day window [today-30, today] for UI retroactive editing
	recent := make([]DailySummaryDTO, 0, 31)
	for i := 30; i >= 0; i-- {
		cur := today.AddDate(0, 0, -i)
		key := cur.Format("2006-01-02")
		val := dailyTotals[key]
		pct := int(math.Round((val / target) * 100))
		sched, ex := isScheduledOnDate(cur)
		done := val >= target-1e-9
		entry := DailySummaryDTO{
			Date:        key,
			TotalValue:  val,
			Percent:     pct,
			IsCompleted: done,
			Status:      resolveStatusOnDate(key, done),
			IsScheduled: sched,
		}
		if ex != nil {
			idStr := ex.ID.String()
			typ := ex.ExceptionType
			entry.ExceptionID = &idStr
			entry.ExceptionType = &typ
		}
		recent = append(recent, entry)
	}

	return HabitComputedMetrics{
		DailyStreak:    dailyStreak,
		WeeklyStreak:   weeklyStreak,
		WeekUniqueDays: curWeekUnique,
		TodayValue:     todayVal,
		TodayPercent:   todayPct,
		TodayCompleted: todayMet,
		TodayStatus:    resolveStatusOnDate(todayKey, todayMet),
		TodayScheduled: todaySched,
		TodayException: todayEx,
		RecentDays:     recent,
	}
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

func buildHabitDTO(
	h sqlc.GetHabitByIDRow,
	days []ScheduleDayDTO,
	linked []LinkedHabitTaskDTO,
	m HabitComputedMetrics,
) HabitDTO {
	if days == nil {
		days = []ScheduleDayDTO{}
	}
	if linked == nil {
		linked = []LinkedHabitTaskDTO{}
	}
	return HabitDTO{
		ID:               h.ID,
		CategoryID:       nullUUIDPtr(h.CategoryID),
		CategoryName:     h.CategoryName,
		CategoryColorHex: h.CategoryColorHex,
		Title:            h.Title,
		HabitType:        h.HabitType,
		ScheduleType:     h.ScheduleType,
		TargetValue:      h.TargetValue,
		Unit:             h.Unit,
		WeeklyQuota:      h.WeeklyQuota,
		StartTime:        pgTimePtr(h.StartTime),
		EndTime:          pgTimePtr(h.EndTime),
		Notes:            h.Notes,
		ArchivedAt:       h.ArchivedAt,
		CreatedAt:        h.CreatedAt,
		UpdatedAt:        h.UpdatedAt,
		ScheduleDays:     days,
		LinkedTasks:      linked,
		DailyStreak:      m.DailyStreak,
		WeeklyStreak:     m.WeeklyStreak,
		WeekUniqueDays:   m.WeekUniqueDays,
		TodayValue:       m.TodayValue,
		TodayPercent:     m.TodayPercent,
		TodayCompleted:   m.TodayCompleted,
		TodayStatus:      m.TodayStatus,
		TodayScheduled:   m.TodayScheduled,
		TodayException:   m.TodayException,
	}
}

func toLinkedTaskDTO(r sqlc.LinkedHabitTaskRow) LinkedHabitTaskDTO {
	var duePtr *string
	if r.DueDate.Valid {
		s := r.DueDate.Time.Format("2006-01-02")
		duePtr = &s
	} else if r.DueAt != nil {
		s := r.DueAt.Format("2006-01-02")
		duePtr = &s
	}
	return LinkedHabitTaskDTO{
		ID:      r.ID,
		Title:   r.Title,
		Status:  r.Status,
		DueDate: duePtr,
	}
}

func (s *Service) List(ctx context.Context, userID uuid.UUID, includeArchived bool, search string) ([]HabitDTO, error) {
	var searchPtr *string
	if trimmed := strings.TrimSpace(search); trimmed != "" {
		searchPtr = &trimmed
	}

	habits, err := s.queries.ListHabitsByUser(ctx, sqlc.ListHabitsByUserParams{
		UserID:          userID,
		IncludeArchived: &includeArchived,
		SearchQuery:     searchPtr,
	})
	if err != nil {
		return nil, err
	}
	if len(habits) == 0 {
		return []HabitDTO{}, nil
	}

	today, weekStart := s.resolveUserClock(ctx, userID)
	fromDate := pgtype.Date{Time: today.AddDate(0, 0, -400), Valid: true}

	allDays, err := s.queries.ListHabitScheduleDaysByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	daysByHabit := make(map[uuid.UUID][]ScheduleDayDTO)
	for _, d := range allDays {
		daysByHabit[d.HabitID] = append(daysByHabit[d.HabitID], ScheduleDayDTO{
			DayOfWeek: d.DayOfWeek,
			IsRestDay: d.IsRestDay,
		})
	}

	allExceptions, err := s.queries.ListHabitExceptionsByUser(ctx, sqlc.ListHabitExceptionsByUserParams{
		UserID:   userID,
		FromDate: fromDate,
	})
	if err != nil {
		return nil, err
	}
	exByHabit := make(map[uuid.UUID][]sqlc.HabitScheduleException)
	for _, e := range allExceptions {
		exByHabit[e.HabitID] = append(exByHabit[e.HabitID], e)
	}

	allLogs, err := s.queries.ListHabitLogsByUser(ctx, sqlc.ListHabitLogsByUserParams{
		UserID:   userID,
		FromDate: fromDate,
	})
	if err != nil {
		return nil, err
	}
	logsByHabit := make(map[uuid.UUID][]sqlc.HabitLog)
	for _, l := range allLogs {
		logsByHabit[l.HabitID] = append(logsByHabit[l.HabitID], l)
	}

	allStates, err := s.queries.ListHabitDailyStatesByUser(ctx, sqlc.ListHabitDailyStatesByUserParams{
		UserID:   userID,
		FromDate: pgtype.Date{Time: today.AddDate(0, 0, -35), Valid: true},
	})
	if err != nil {
		return nil, err
	}
	statesByHabit := make(map[uuid.UUID][]sqlc.HabitDailyState)
	for _, st := range allStates {
		statesByHabit[st.HabitID] = append(statesByHabit[st.HabitID], st)
	}

	out := make([]HabitDTO, 0, len(habits))
	for _, h := range habits {
		days := daysByHabit[h.ID]
		linkedRows, _ := s.queries.ListLinkedTasksByHabit(ctx, sqlc.ListLinkedTasksByHabitParams{
			HabitID: h.ID,
			UserID:  userID,
		})
		linked := make([]LinkedHabitTaskDTO, 0, len(linkedRows))
		for _, lr := range linkedRows {
			linked = append(linked, toLinkedTaskDTO(lr))
		}
		metrics := ComputeHabitMetricsWithStates(
			h.HabitType,
			h.ScheduleType,
			h.TargetValue,
			h.WeeklyQuota,
			days,
			exByHabit[h.ID],
			logsByHabit[h.ID],
			statesByHabit[h.ID],
			today,
			weekStart,
		)
		out = append(out, buildHabitDTO(h, days, linked, metrics))
	}
	return out, nil
}

func (s *Service) GetDetail(ctx context.Context, userID, habitID uuid.UUID) (*HabitDetailDTO, error) {
	h, err := s.queries.GetHabitByID(ctx, sqlc.GetHabitByIDParams{ID: habitID, UserID: userID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrHabitNotFound
		}
		return nil, err
	}

	today, weekStart := s.resolveUserClock(ctx, userID)
	fromDate := pgtype.Date{Time: today.AddDate(0, 0, -400), Valid: true}

	dayRows, err := s.queries.ListHabitScheduleDaysByHabit(ctx, habitID)
	if err != nil {
		return nil, err
	}
	days := make([]ScheduleDayDTO, 0, len(dayRows))
	for _, d := range dayRows {
		days = append(days, ScheduleDayDTO{DayOfWeek: d.DayOfWeek, IsRestDay: d.IsRestDay})
	}

	exRows, err := s.queries.ListHabitExceptionsByHabit(ctx, habitID)
	if err != nil {
		return nil, err
	}

	logRows, err := s.queries.ListHabitLogsByHabit(ctx, sqlc.ListHabitLogsByHabitParams{
		HabitID:  habitID,
		UserID:   userID,
		FromDate: fromDate,
		ToDate:   pgtype.Date{Valid: false},
	})
	if err != nil {
		return nil, err
	}

	stateRows, err := s.queries.ListHabitDailyStatesByHabit(ctx, sqlc.ListHabitDailyStatesByHabitParams{
		HabitID:  habitID,
		UserID:   userID,
		FromDate: pgtype.Date{Time: today.AddDate(0, 0, -35), Valid: true},
	})
	if err != nil {
		return nil, err
	}

	linkedRows, _ := s.queries.ListLinkedTasksByHabit(ctx, sqlc.ListLinkedTasksByHabitParams{
		HabitID: habitID,
		UserID:  userID,
	})
	linked := make([]LinkedHabitTaskDTO, 0, len(linkedRows))
	for _, lr := range linkedRows {
		linked = append(linked, toLinkedTaskDTO(lr))
	}

	metrics := ComputeHabitMetricsWithStates(
		h.HabitType,
		h.ScheduleType,
		h.TargetValue,
		h.WeeklyQuota,
		days,
		exRows,
		logRows,
		stateRows,
		today,
		weekStart,
	)

	logsDTO := make([]HabitLogDTO, 0, len(logRows))
	for _, l := range logRows {
		if !l.LogDate.Valid || !l.LogDate.Time.Before(today.AddDate(0, 0, -30)) {
			logsDTO = append(logsDTO, LogFromModel(l))
		}
	}

	exDTO := make([]HabitExceptionDTO, 0, len(exRows))
	for _, e := range exRows {
		exDTO = append(exDTO, ExceptionFromModel(e))
	}

	return &HabitDetailDTO{
		HabitDTO:   buildHabitDTO(h, days, linked, metrics),
		RecentDays: metrics.RecentDays,
		Logs:       logsDTO,
		Exceptions: exDTO,
	}, nil
}

func (s *Service) saveScheduleDays(ctx context.Context, q sqlc.Querier, habitID uuid.UUID, days []ScheduleDayDTO) error {
	if err := q.DeleteHabitScheduleDays(ctx, habitID); err != nil {
		return err
	}
	for _, d := range days {
		if err := q.UpsertHabitScheduleDay(ctx, sqlc.UpsertHabitScheduleDayParams{
			HabitID:   habitID,
			DayOfWeek: d.DayOfWeek,
			IsRestDay: d.IsRestDay,
		}); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) Create(ctx context.Context, userID uuid.UUID, req CreateHabitRequest) (*HabitDetailDTO, error) {
	habitType := strings.ToLower(strings.TrimSpace(req.HabitType))
	scheduleType := strings.ToLower(strings.TrimSpace(req.ScheduleType))

	normalizedDays, errs := ValidateHabitSpec(req.Title, habitType, scheduleType, req.TargetValue, req.WeeklyQuota, req.ScheduleDays)
	catNull, catErr, err := s.verifyCategoryOwnership(ctx, userID, req.CategoryID)
	if err != nil {
		return nil, err
	}
	if catErr != nil {
		errs = append(errs, *catErr)
	}
	startTime, endTime, timeErrs := validateOptionalTimeWindow(req.StartTime, req.EndTime)
	errs = append(errs, timeErrs...)
	if req.LinkedTaskID != nil {
		if _, errT := s.queries.GetTaskByID(ctx, sqlc.GetTaskByIDParams{ID: *req.LinkedTaskID, UserID: userID}); errT != nil {
			errs = append(errs, response.FieldError{Field: "linked_task_id", Message: "Tugas yang akan ditautkan tidak ditemukan."})
		}
	}
	if len(errs) > 0 {
		return nil, &ValidationError{Fields: errs}
	}

	id, err := uuidutil.NewV7()
	if err != nil {
		return nil, err
	}

	execCreate := func(q sqlc.Querier) error {
		if _, err := q.CreateHabit(ctx, sqlc.CreateHabitParams{
			ID:           id,
			UserID:       userID,
			CategoryID:   catNull,
			Title:        strings.TrimSpace(req.Title),
			HabitType:    habitType,
			ScheduleType: scheduleType,
			TargetValue:  req.TargetValue,
			Unit:         sanitizeOptText(req.Unit),
			WeeklyQuota:  req.WeeklyQuota,
			StartTime:    startTime,
			EndTime:      endTime,
			Notes:        sanitizeOptText(req.Notes),
		}); err != nil {
			return err
		}
		if err := s.saveScheduleDays(ctx, q, id, normalizedDays); err != nil {
			return err
		}
		if req.LinkedTaskID != nil {
			_, errLink := q.SetTaskHabitLink(ctx, sqlc.SetTaskHabitLinkParams{
				ID:      *req.LinkedTaskID,
				UserID:  userID,
				HabitID: uuid.NullUUID{UUID: id, Valid: true},
			})
			return errLink
		}
		return nil
	}

	if s.pool != nil {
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

	return s.GetDetail(ctx, userID, id)
}

func (s *Service) Update(ctx context.Context, userID, habitID uuid.UUID, req UpdateHabitRequest) (*HabitDetailDTO, error) {
	existing, err := s.queries.GetHabitByID(ctx, sqlc.GetHabitByIDParams{ID: habitID, UserID: userID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrHabitNotFound
		}
		return nil, err
	}

	currentDaysRows, err := s.queries.ListHabitScheduleDaysByHabit(ctx, habitID)
	if err != nil {
		return nil, err
	}
	scheduleDays := make([]ScheduleDayDTO, 0, len(currentDaysRows))
	for _, d := range currentDaysRows {
		scheduleDays = append(scheduleDays, ScheduleDayDTO{DayOfWeek: d.DayOfWeek, IsRestDay: d.IsRestDay})
	}
	replaceDays := false
	if req.ScheduleDays != nil {
		scheduleDays = *req.ScheduleDays
		replaceDays = true
	}

	title := existing.Title
	if req.Title.Set {
		if req.Title.Value == nil {
			title = ""
		} else {
			title = *req.Title.Value
		}
	}
	habitType := existing.HabitType
	if req.HabitType.Set && req.HabitType.Value != nil {
		habitType = strings.ToLower(strings.TrimSpace(*req.HabitType.Value))
	}
	scheduleType := existing.ScheduleType
	if req.ScheduleType.Set && req.ScheduleType.Value != nil {
		scheduleType = strings.ToLower(strings.TrimSpace(*req.ScheduleType.Value))
	}
	targetValue := existing.TargetValue
	if req.TargetValue.Set {
		targetValue = req.TargetValue.Value
	}
	unit := existing.Unit
	if req.Unit.Set {
		unit = sanitizeOptText(req.Unit.Value)
	}
	weeklyQuota := existing.WeeklyQuota
	if req.WeeklyQuota.Set {
		weeklyQuota = req.WeeklyQuota.Value
	}
	notes := existing.Notes
	if req.Notes.Set {
		notes = sanitizeOptText(req.Notes.Value)
	}

	catNull := existing.CategoryID
	var errs []response.FieldError
	if req.CategoryID.Set {
		var catErr *response.FieldError
		catNull, catErr, err = s.verifyCategoryOwnership(ctx, userID, req.CategoryID.Value)
		if err != nil {
			return nil, err
		}
		if catErr != nil {
			errs = append(errs, *catErr)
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

	if req.LinkedTaskID.Set && req.LinkedTaskID.Value != nil {
		if _, errT := s.queries.GetTaskByID(ctx, sqlc.GetTaskByIDParams{ID: *req.LinkedTaskID.Value, UserID: userID}); errT != nil {
			errs = append(errs, response.FieldError{Field: "linked_task_id", Message: "Tugas yang akan ditautkan tidak ditemukan."})
		}
	}

	normalizedDays, valErrs := ValidateHabitSpec(title, habitType, scheduleType, targetValue, weeklyQuota, scheduleDays)
	errs = append(errs, valErrs...)
	if len(errs) > 0 {
		return nil, &ValidationError{Fields: errs}
	}

	execUpdate := func(q sqlc.Querier) error {
		if _, errUpd := q.UpdateHabit(ctx, sqlc.UpdateHabitParams{
			ID:           habitID,
			UserID:       userID,
			CategoryID:   catNull,
			Title:        strings.TrimSpace(title),
			HabitType:    habitType,
			ScheduleType: scheduleType,
			TargetValue:  targetValue,
			Unit:         unit,
			WeeklyQuota:  weeklyQuota,
			StartTime:    startTime,
			EndTime:      endTime,
			Notes:        notes,
		}); errUpd != nil {
			return errUpd
		}
		if replaceDays {
			if errD := s.saveScheduleDays(ctx, q, habitID, normalizedDays); errD != nil {
				return errD
			}
		}
		if req.LinkedTaskID.Set {
			if errC := q.ClearHabitTaskLinks(ctx, sqlc.ClearHabitTaskLinksParams{HabitID: habitID, UserID: userID}); errC != nil {
				return errC
			}
			if req.LinkedTaskID.Value != nil {
				_, errLink := q.SetTaskHabitLink(ctx, sqlc.SetTaskHabitLinkParams{
					ID:      *req.LinkedTaskID.Value,
					UserID:  userID,
					HabitID: uuid.NullUUID{UUID: habitID, Valid: true},
				})
				return errLink
			}
		}
		return nil
	}

	if s.pool != nil {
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

	return s.GetDetail(ctx, userID, habitID)
}

func (s *Service) Archive(ctx context.Context, userID, habitID uuid.UUID, archived bool) (*HabitDetailDTO, error) {
	if _, err := s.queries.ArchiveHabit(ctx, sqlc.ArchiveHabitParams{
		ID:       habitID,
		UserID:   userID,
		Archived: archived,
	}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrHabitNotFound
		}
		return nil, err
	}
	return s.GetDetail(ctx, userID, habitID)
}

func (s *Service) Delete(ctx context.Context, userID, habitID uuid.UUID) error {
	rows, err := s.queries.SoftDeleteHabit(ctx, sqlc.SoftDeleteHabitParams{ID: habitID, UserID: userID})
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrHabitNotFound
	}
	return nil
}

// ValidateHabitDateWindow enforces [today-30d, today] for logs per PRD §7.3.
func ValidateHabitDateWindow(rawDate *string, today time.Time, allowFuture bool) (pgtype.Date, *response.FieldError) {
	if rawDate == nil || strings.TrimSpace(*rawDate) == "" {
		return pgtype.Date{Time: today, Valid: true}, nil
	}
	parsed, err := time.Parse("2006-01-02", strings.TrimSpace(*rawDate))
	if err != nil {
		return pgtype.Date{}, &response.FieldError{Field: "log_date", Message: "Format tanggal harus YYYY-MM-DD."}
	}
	parsedUTC := time.Date(parsed.Year(), parsed.Month(), parsed.Day(), 0, 0, 0, 0, time.UTC)
	minDate := today.AddDate(0, 0, -30)
	if parsedUTC.Before(minDate) {
		return pgtype.Date{}, &response.FieldError{Field: "log_date", Message: "Koreksi retroaktif maksimal 30 hari ke belakang."}
	}
	if !allowFuture && parsedUTC.After(today) {
		return pgtype.Date{}, &response.FieldError{Field: "log_date", Message: "Tidak dapat mencatat log untuk tanggal di masa depan."}
	}
	return pgtype.Date{Time: parsedUTC, Valid: true}, nil
}

func (s *Service) CreateLog(ctx context.Context, userID, habitID uuid.UUID, req CreateHabitLogRequest) (*HabitLogDTO, error) {
	habit, err := s.queries.GetHabitByID(ctx, sqlc.GetHabitByIDParams{ID: habitID, UserID: userID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrHabitNotFound
		}
		return nil, err
	}

	today, _ := s.resolveUserClock(ctx, userID)
	logDate, dateErr := ValidateHabitDateWindow(req.LogDate, today, false)
	if dateErr != nil {
		return nil, &ValidationError{Fields: []response.FieldError{*dateErr}}
	}

	val := 1.0
	if habit.HabitType == "measurable" {
		if req.Value == nil || *req.Value <= 0 {
			return nil, &ValidationError{
				Fields: []response.FieldError{{Field: "value", Message: "Nilai pencapaian (> 0) wajib diisi."}},
			}
		}
		val = *req.Value
	} else if req.Value != nil {
		if *req.Value <= 0 {
			return nil, &ValidationError{
				Fields: []response.FieldError{{Field: "value", Message: "Nilai harus lebih dari 0."}},
			}
		}
		val = *req.Value
	}

	id, err := uuidutil.NewV7()
	if err != nil {
		return nil, err
	}
	created, err := s.queries.CreateHabitLog(ctx, sqlc.CreateHabitLogParams{
		ID:      id,
		UserID:  userID,
		LogDate: logDate,
		Value:   val,
		Notes:   sanitizeOptText(req.Notes),
		HabitID: habitID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrHabitNotFound
		}
		return nil, err
	}

	// Keep daily state & linked tasks synchronized when log meets target
	dateStr := logDate.Time.Format("2006-01-02")
	target := 1.0
	if habit.HabitType == "measurable" && habit.TargetValue != nil && *habit.TargetValue > 0 {
		target = *habit.TargetValue
	}
	dayLogs, errL := s.queries.ListHabitLogsByHabit(ctx, sqlc.ListHabitLogsByHabitParams{
		HabitID:  habitID,
		UserID:   userID,
		FromDate: logDate,
		ToDate:   logDate,
	})
	if errL == nil {
		total := 0.0
		for _, dl := range dayLogs {
			total += dl.Value
		}
		if total >= target-1e-9 {
			_, _ = s.queries.UpsertHabitDailyState(ctx, sqlc.UpsertHabitDailyStateParams{
				HabitID:   habitID,
				UserID:    userID,
				StateDate: logDate,
				Status:    "completed",
			})
			if s.taskSyncHook != nil {
				_ = s.taskSyncHook.SyncFromHabit(ctx, userID, habitID, dateStr, "completed")
			}
		}
	}

	dto := LogFromModel(created)
	return &dto, nil
}

func (s *Service) applyHabitStatusForDate(ctx context.Context, userID uuid.UUID, habit sqlc.GetHabitByIDRow, logDate pgtype.Date, status string) error {
	target := 1.0
	if habit.HabitType == "measurable" && habit.TargetValue != nil && *habit.TargetValue > 0 {
		target = *habit.TargetValue
	}

	switch status {
	case "pending":
		if err := s.queries.DeleteHabitLogsByHabitAndDate(ctx, sqlc.DeleteHabitLogsByHabitAndDateParams{
			HabitID: habit.ID,
			UserID:  userID,
			LogDate: logDate,
		}); err != nil {
			return err
		}
		return s.queries.DeleteHabitDailyState(ctx, sqlc.DeleteHabitDailyStateParams{
			HabitID:   habit.ID,
			UserID:    userID,
			StateDate: logDate,
		})
	case "in_progress":
		if habit.HabitType == "binary" {
			_ = s.queries.DeleteHabitLogsByHabitAndDate(ctx, sqlc.DeleteHabitLogsByHabitAndDateParams{
				HabitID: habit.ID,
				UserID:  userID,
				LogDate: logDate,
			})
		}
		_, err := s.queries.UpsertHabitDailyState(ctx, sqlc.UpsertHabitDailyStateParams{
			HabitID:   habit.ID,
			UserID:    userID,
			StateDate: logDate,
			Status:    "in_progress",
		})
		return err
	case "completed":
		dayLogs, err := s.queries.ListHabitLogsByHabit(ctx, sqlc.ListHabitLogsByHabitParams{
			HabitID:  habit.ID,
			UserID:   userID,
			FromDate: logDate,
			ToDate:   logDate,
		})
		if err != nil {
			return err
		}
		total := 0.0
		for _, dl := range dayLogs {
			total += dl.Value
		}
		if total < target-1e-9 {
			needed := target - total
			if habit.HabitType == "binary" || needed <= 0 {
				needed = 1
			}
			id, errID := uuidutil.NewV7()
			if errID != nil {
				return errID
			}
			if _, errLog := s.queries.CreateHabitLog(ctx, sqlc.CreateHabitLogParams{
				ID:      id,
				UserID:  userID,
				LogDate: logDate,
				Value:   needed,
				Notes:   nil,
				HabitID: habit.ID,
			}); errLog != nil {
				return errLog
			}
		}
		_, errUp := s.queries.UpsertHabitDailyState(ctx, sqlc.UpsertHabitDailyStateParams{
			HabitID:   habit.ID,
			UserID:    userID,
			StateDate: logDate,
			Status:    "completed",
		})
		return errUp
	default:
		return &ValidationError{Fields: []response.FieldError{{Field: "status", Message: "Status kebiasaan harus pending, in_progress, atau completed."}}}
	}
}

func (s *Service) SetDailyStatus(ctx context.Context, userID, habitID uuid.UUID, req SetHabitDailyStatusRequest) (*HabitDailyStatusDTO, error) {
	habit, err := s.queries.GetHabitByID(ctx, sqlc.GetHabitByIDParams{ID: habitID, UserID: userID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrHabitNotFound
		}
		return nil, err
	}

	nextStatus := strings.ToLower(strings.TrimSpace(req.Status))
	if !isValidDailyHabitStatus(nextStatus) {
		return nil, &ValidationError{
			Fields: []response.FieldError{{Field: "status", Message: "Status kebiasaan harus pending, in_progress, atau completed."}},
		}
	}

	today, _ := s.resolveUserClock(ctx, userID)
	logDate, dateErr := ValidateHabitDateWindow(req.Date, today, false)
	if dateErr != nil {
		dateErr.Field = "date"
		return nil, &ValidationError{Fields: []response.FieldError{*dateErr}}
	}

	if err := s.applyHabitStatusForDate(ctx, userID, habit, logDate, nextStatus); err != nil {
		return nil, err
	}

	dateStr := logDate.Time.Format("2006-01-02")
	if s.taskSyncHook != nil {
		_ = s.taskSyncHook.SyncFromHabit(ctx, userID, habitID, dateStr, nextStatus)
	}

	return &HabitDailyStatusDTO{
		HabitID: habitID,
		Date:    dateStr,
		Status:  nextStatus,
	}, nil
}

// SyncFromTask updates the habit's daily state without re-triggering Task sync to prevent infinite loops.
func (s *Service) SyncFromTask(ctx context.Context, userID, habitID uuid.UUID, dateStr, taskStatus string) error {
	habit, err := s.queries.GetHabitByID(ctx, sqlc.GetHabitByIDParams{ID: habitID, UserID: userID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return err
	}

	mapped := "pending"
	switch taskStatus {
	case "completed":
		mapped = "completed"
	case "in_progress":
		mapped = "in_progress"
	case "todo", "inbox":
		mapped = "pending"
	case "cancelled":
		return nil
	}

	today, _ := s.resolveUserClock(ctx, userID)
	rawDate := strings.TrimSpace(dateStr)
	if rawDate == "" {
		rawDate = today.Format("2006-01-02")
	}
	parsed, errParse := time.Parse("2006-01-02", rawDate)
	if errParse != nil {
		parsed = today
	}
	targetUTC := time.Date(parsed.Year(), parsed.Month(), parsed.Day(), 0, 0, 0, 0, time.UTC)
	if targetUTC.After(today) {
		targetUTC = today
	}
	if targetUTC.Before(today.AddDate(0, 0, -30)) {
		return nil
	}

	return s.applyHabitStatusForDate(ctx, userID, habit, pgtype.Date{Time: targetUTC, Valid: true}, mapped)
}

func (s *Service) DeleteLog(ctx context.Context, userID, logID uuid.UUID) error {
	existing, err := s.queries.GetHabitLogByID(ctx, sqlc.GetHabitLogByIDParams{ID: logID, UserID: userID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrLogNotFound
		}
		return err
	}
	today, _ := s.resolveUserClock(ctx, userID)
	if existing.LogDate.Valid && existing.LogDate.Time.Before(today.AddDate(0, 0, -30)) {
		return &ValidationError{
			Fields: []response.FieldError{{Field: "log_date", Message: "Log lebih dari 30 hari tidak dapat dihapus."}},
		}
	}

	rows, err := s.queries.DeleteHabitLog(ctx, sqlc.DeleteHabitLogParams{ID: logID, UserID: userID})
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrLogNotFound
	}

	if habit, errH := s.queries.GetHabitByID(ctx, sqlc.GetHabitByIDParams{ID: existing.HabitID, UserID: userID}); errH == nil && existing.LogDate.Valid {
		target := 1.0
		if habit.HabitType == "measurable" && habit.TargetValue != nil && *habit.TargetValue > 0 {
			target = *habit.TargetValue
		}
		dayLogs, errL := s.queries.ListHabitLogsByHabit(ctx, sqlc.ListHabitLogsByHabitParams{
			HabitID:  existing.HabitID,
			UserID:   userID,
			FromDate: existing.LogDate,
			ToDate:   existing.LogDate,
		})
		if errL == nil {
			total := 0.0
			for _, dl := range dayLogs {
				total += dl.Value
			}
			if total < target-1e-9 {
				_ = s.queries.DeleteHabitDailyState(ctx, sqlc.DeleteHabitDailyStateParams{
					HabitID:   existing.HabitID,
					UserID:    userID,
					StateDate: existing.LogDate,
				})
				if s.taskSyncHook != nil {
					_ = s.taskSyncHook.SyncFromHabit(ctx, userID, existing.HabitID, existing.LogDate.Time.Format("2006-01-02"), "pending")
				}
			}
		}
	}
	return nil
}

func (s *Service) UpsertException(ctx context.Context, userID, habitID uuid.UUID, req CreateHabitExceptionRequest) (*HabitExceptionDTO, error) {
	if _, err := s.queries.GetHabitByID(ctx, sqlc.GetHabitByIDParams{ID: habitID, UserID: userID}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrHabitNotFound
		}
		return nil, err
	}

	exType := strings.ToLower(strings.TrimSpace(req.ExceptionType))
	if exType != "rest_day" && exType != "skip_day" {
		return nil, &ValidationError{
			Fields: []response.FieldError{{Field: "exception_type", Message: "Jenis pengecualian harus rest_day atau skip_day."}},
		}
	}

	today, _ := s.resolveUserClock(ctx, userID)
	allowFuture := exType == "rest_day"
	datePtr := &req.ExceptionDate
	if strings.TrimSpace(req.ExceptionDate) == "" {
		return nil, &ValidationError{
			Fields: []response.FieldError{{Field: "exception_date", Message: "Tanggal pengecualian (YYYY-MM-DD) wajib diisi."}},
		}
	}
	parsedDate, dateErr := ValidateHabitDateWindow(datePtr, today, allowFuture)
	if dateErr != nil {
		dateErr.Field = "exception_date"
		return nil, &ValidationError{Fields: []response.FieldError{*dateErr}}
	}

	id, err := uuidutil.NewV7()
	if err != nil {
		return nil, err
	}
	saved, err := s.queries.UpsertHabitException(ctx, sqlc.UpsertHabitExceptionParams{
		ID:            id,
		HabitID:       habitID,
		ExceptionDate: parsedDate,
		ExceptionType: exType,
		Notes:         sanitizeOptText(req.Notes),
		UserID:        userID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrHabitNotFound
		}
		return nil, err
	}
	dto := ExceptionFromModel(saved)
	return &dto, nil
}

func (s *Service) DeleteException(ctx context.Context, userID, exceptionID uuid.UUID) error {
	rows, err := s.queries.DeleteHabitException(ctx, sqlc.DeleteHabitExceptionParams{
		ID:     exceptionID,
		UserID: userID,
	})
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrExceptionNotFound
	}
	return nil
}

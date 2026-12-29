package export

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/firdyridho/pleriva/backend/internal/db/sqlc"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

const (
	ScopeAll            = "all"
	ScopeTasks          = "tasks"
	ScopeCourses        = "courses"
	ScopeCourseTasks    = "course_tasks"
	ScopeOrgTasks       = "org_tasks"
	ScopeOrgAgendas     = "org_agendas"
	ScopeWeeklyRoutines = "weekly_routines"
	ScopeHabits         = "habits"
)

var StandardCSVColumns = []string{
	"Kategori",
	"Judul",
	"Sumber",
	"Hari / Deadline",
	"Jam",
	"Tempat / Ruang",
	"Status",
	"Keterangan",
}

var ValidScopes = []struct {
	Scope string
	Label string
}{
	{ScopeAll, "Semua Data (Gabungan)"},
	{ScopeTasks, "Semua Tugas"},
	{ScopeCourses, "Jadwal Mata Kuliah"},
	{ScopeCourseTasks, "Tugas Kuliah"},
	{ScopeOrgTasks, "Tugas Organisasi"},
	{ScopeOrgAgendas, "Agenda Organisasi"},
	{ScopeWeeklyRoutines, "Rutinitas Mingguan"},
	{ScopeHabits, "Kebiasaan (Habits)"},
}

var ErrInvalidScope = errors.New("invalid export scope")

type Service struct {
	queries sqlc.Querier
}

func NewService(queries sqlc.Querier) *Service {
	return &Service{queries: queries}
}

func IsValidScope(scope string) bool {
	for _, s := range ValidScopes {
		if s.Scope == scope {
			return true
		}
	}
	return false
}

func dayLabelID(day string) string {
	switch strings.ToLower(strings.TrimSpace(day)) {
	case "monday":
		return "Senin"
	case "tuesday":
		return "Selasa"
	case "wednesday":
		return "Rabu"
	case "thursday":
		return "Kamis"
	case "friday":
		return "Jumat"
	case "saturday":
		return "Sabtu"
	case "sunday":
		return "Minggu"
	default:
		return day
	}
}

func formatPGTimeHHMM(t pgtype.Time) string {
	if !t.Valid || t.Microseconds < 0 {
		return ""
	}
	totalSeconds := t.Microseconds / 1_000_000
	hours := totalSeconds / 3600
	minutes := (totalSeconds % 3600) / 60
	return fmt.Sprintf("%02d:%02d", hours, minutes)
}

func formatTimeRange(start, end pgtype.Time) string {
	s := formatPGTimeHHMM(start)
	e := formatPGTimeHHMM(end)
	if s == "" {
		return ""
	}
	if e == "" {
		return s
	}
	return s + " - " + e
}

func (s *Service) loadUserLocation(ctx context.Context, userID uuid.UUID) *time.Location {
	tzName := "Asia/Jakarta"
	if prefs, err := s.queries.GetUserPreferences(ctx, userID); err == nil && strings.TrimSpace(prefs.Timezone) != "" {
		tzName = prefs.Timezone
	}
	loc, err := time.LoadLocation(tzName)
	if err != nil {
		return time.FixedZone("WIB", 7*3600)
	}
	return loc
}

func (s *Service) collectTaskRows(ctx context.Context, userID uuid.UUID, loc *time.Location, filterKind string) ([]CSVRow, error) {
	archivedMode := "active"
	rows, err := s.queries.ListTasksByUser(ctx, sqlc.ListTasksByUserParams{
		UserID:       userID,
		Limit:        1000,
		Offset:       0,
		ArchivedMode: &archivedMode,
	})
	if err != nil {
		return nil, err
	}

	out := make([]CSVRow, 0, len(rows))
	for _, t := range rows {
		if filterKind == "course_only" && !t.CourseID.Valid {
			continue
		}
		if filterKind == "org_only" && !t.OrgID.Valid {
			continue
		}

		kategori := "Uncategorized"
		color := "#9C8F8B"
		if t.CategoryName != nil && strings.TrimSpace(*t.CategoryName) != "" {
			kategori = *t.CategoryName
		}
		if t.CategoryColorHex != nil && strings.TrimSpace(*t.CategoryColorHex) != "" {
			color = *t.CategoryColorHex
		}

		sumber := "Tugas Pribadi"
		if t.CourseTitle != nil && strings.TrimSpace(*t.CourseTitle) != "" {
			sumber = "Kuliah: " + *t.CourseTitle
		} else if t.OrgName != nil && strings.TrimSpace(*t.OrgName) != "" {
			sumber = "Organisasi: " + *t.OrgName
		}

		deadlineStr := ""
		jamStr := ""
		if t.DueAt != nil {
			localDue := t.DueAt.In(loc)
			deadlineStr = localDue.Format("2006-01-02")
			jamStr = localDue.Format("15:04")
		} else if t.DueDate.Valid {
			deadlineStr = t.DueDate.Time.Format("2006-01-02")
		}

		tempat := ""
		if t.SubmissionLocation != nil {
			tempat = strings.TrimSpace(*t.SubmissionLocation)
		}

		notesParts := []string{fmt.Sprintf("Prioritas: %s", t.Priority)}
		if t.Description != nil && strings.TrimSpace(*t.Description) != "" {
			notesParts = append(notesParts, strings.TrimSpace(*t.Description))
		}
		if t.Notes != nil && strings.TrimSpace(*t.Notes) != "" {
			notesParts = append(notesParts, strings.TrimSpace(*t.Notes))
		}

		out = append(out, CSVRow{
			Kategori:      kategori,
			Judul:         t.Title,
			Sumber:        sumber,
			HariDeadline:  deadlineStr,
			Jam:           jamStr,
			TempatRuang:   tempat,
			Status:        t.Status,
			Keterangan:    strings.Join(notesParts, " | "),
			CategoryColor: color,
		})
	}
	return out, nil
}

func (s *Service) collectCourseRows(ctx context.Context, userID uuid.UUID) ([]CSVRow, error) {
	includeArchived := false
	rows, err := s.queries.ListCoursesByUser(ctx, sqlc.ListCoursesByUserParams{
		UserID:          userID,
		IncludeArchived: &includeArchived,
	})
	if err != nil {
		return nil, err
	}

	out := make([]CSVRow, 0, len(rows))
	for _, c := range rows {
		color := "#7773A3"
		if c.ColorHex != nil && strings.TrimSpace(*c.ColorHex) != "" {
			color = *c.ColorHex
		}
		room := ""
		if c.Room != nil {
			room = strings.TrimSpace(*c.Room)
		}
		var meta []string
		if c.Lecturer != nil && strings.TrimSpace(*c.Lecturer) != "" {
			meta = append(meta, "Dosen: "+strings.TrimSpace(*c.Lecturer))
		}
		if c.ClassCode != nil && strings.TrimSpace(*c.ClassCode) != "" {
			meta = append(meta, "Kelas: "+strings.TrimSpace(*c.ClassCode))
		}
		if c.Notes != nil && strings.TrimSpace(*c.Notes) != "" {
			meta = append(meta, strings.TrimSpace(*c.Notes))
		}

		out = append(out, CSVRow{
			Kategori:      "Kuliah",
			Judul:         c.Title,
			Sumber:        "Mata Kuliah",
			HariDeadline:  dayLabelID(c.DayOfWeek),
			Jam:           formatTimeRange(c.StartTime, c.EndTime),
			TempatRuang:   room,
			Status:        "active",
			Keterangan:    strings.Join(meta, " | "),
			CategoryColor: color,
		})
	}
	return out, nil
}

func (s *Service) collectOrgAgendaRows(ctx context.Context, userID uuid.UUID) ([]CSVRow, error) {
	startBound := time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC)
	endBound := time.Date(2099, 12, 31, 0, 0, 0, 0, time.UTC)
	rows, err := s.queries.ListCalendarOrgAgendas(ctx, sqlc.ListCalendarOrgAgendasParams{
		UserID:    userID,
		StartDate: pgtype.Date{Time: startBound, Valid: true},
		EndDate:   pgtype.Date{Time: endBound, Valid: true},
	})
	if err != nil {
		return nil, err
	}

	out := make([]CSVRow, 0, len(rows))
	for _, a := range rows {
		dateStr := ""
		if a.AgendaDate.Valid {
			dateStr = a.AgendaDate.Time.Format("2006-01-02")
		}
		loc := ""
		if a.Location != nil {
			loc = strings.TrimSpace(*a.Location)
		}
		meta := []string{"Jenis: " + a.AgendaType}
		if a.Description != nil && strings.TrimSpace(*a.Description) != "" {
			meta = append(meta, strings.TrimSpace(*a.Description))
		}

		out = append(out, CSVRow{
			Kategori:      "Organisasi",
			Judul:         a.Title,
			Sumber:        "Agenda: " + a.OrgName,
			HariDeadline:  dateStr,
			Jam:           formatTimeRange(a.StartTime, a.EndTime),
			TempatRuang:   loc,
			Status:        a.Status,
			Keterangan:    strings.Join(meta, " | "),
			CategoryColor: "#51847C",
		})
	}
	return out, nil
}

func (s *Service) collectRoutineRows(ctx context.Context, userID uuid.UUID) ([]CSVRow, error) {
	rows, err := s.queries.ListWeeklyRoutinesByUser(ctx, sqlc.ListWeeklyRoutinesByUserParams{
		UserID: userID,
	})
	if err != nil {
		return nil, err
	}

	out := make([]CSVRow, 0, len(rows))
	for _, wr := range rows {
		kategori := "Personal"
		color := wr.ColorHex
		if wr.CategoryName != nil && strings.TrimSpace(*wr.CategoryName) != "" {
			kategori = *wr.CategoryName
		}
		if strings.TrimSpace(color) == "" && wr.CategoryColorHex != nil {
			color = *wr.CategoryColorHex
		}
		if strings.TrimSpace(color) == "" {
			color = "#738C78"
		}
		loc := ""
		if wr.Location != nil {
			loc = strings.TrimSpace(*wr.Location)
		}
		meta := []string{"Jenis: " + wr.RoutineType}
		if wr.Description != nil && strings.TrimSpace(*wr.Description) != "" {
			meta = append(meta, strings.TrimSpace(*wr.Description))
		}

		out = append(out, CSVRow{
			Kategori:      kategori,
			Judul:         wr.Title,
			Sumber:        "Rutinitas Mingguan",
			HariDeadline:  dayLabelID(wr.DayOfWeek),
			Jam:           formatTimeRange(wr.StartTime, wr.EndTime),
			TempatRuang:   loc,
			Status:        "active",
			Keterangan:    strings.Join(meta, " | "),
			CategoryColor: color,
		})
	}
	return out, nil
}

func (s *Service) collectHabitRows(ctx context.Context, userID uuid.UUID) ([]CSVRow, error) {
	includeArchived := false
	rows, err := s.queries.ListHabitsByUser(ctx, sqlc.ListHabitsByUserParams{
		UserID:          userID,
		IncludeArchived: &includeArchived,
	})
	if err != nil {
		return nil, err
	}

	out := make([]CSVRow, 0, len(rows))
	for _, h := range rows {
		kategori := "Self-Dev"
		color := "#A9824C"
		if h.CategoryName != nil && strings.TrimSpace(*h.CategoryName) != "" {
			kategori = *h.CategoryName
		}
		if h.CategoryColorHex != nil && strings.TrimSpace(*h.CategoryColorHex) != "" {
			color = *h.CategoryColorHex
		}
		meta := []string{"Tipe: " + h.HabitType, "Jadwal: " + h.ScheduleType}
		if h.TargetValue != nil {
			unit := ""
			if h.Unit != nil {
				unit = " " + strings.TrimSpace(*h.Unit)
			}
			meta = append(meta, fmt.Sprintf("Target: %.0f%s", *h.TargetValue, unit))
		}
		if h.WeeklyQuota != nil {
			meta = append(meta, fmt.Sprintf("Kuota: %d hari/minggu", *h.WeeklyQuota))
		}
		if h.Notes != nil && strings.TrimSpace(*h.Notes) != "" {
			meta = append(meta, strings.TrimSpace(*h.Notes))
		}

		out = append(out, CSVRow{
			Kategori:      kategori,
			Judul:         h.Title,
			Sumber:        "Habit Tracker",
			HariDeadline:  h.ScheduleType,
			Jam:           "",
			TempatRuang:   "",
			Status:        "active",
			Keterangan:    strings.Join(meta, " | "),
			CategoryColor: color,
		})
	}
	return out, nil
}

func (s *Service) collectByScope(ctx context.Context, userID uuid.UUID, scope string) ([]CSVRow, error) {
	if !IsValidScope(scope) {
		return nil, ErrInvalidScope
	}
	loc := s.loadUserLocation(ctx, userID)

	switch scope {
	case ScopeTasks:
		return s.collectTaskRows(ctx, userID, loc, "all")
	case ScopeCourses:
		return s.collectCourseRows(ctx, userID)
	case ScopeCourseTasks:
		return s.collectTaskRows(ctx, userID, loc, "course_only")
	case ScopeOrgTasks:
		return s.collectTaskRows(ctx, userID, loc, "org_only")
	case ScopeOrgAgendas:
		return s.collectOrgAgendaRows(ctx, userID)
	case ScopeWeeklyRoutines:
		return s.collectRoutineRows(ctx, userID)
	case ScopeHabits:
		return s.collectHabitRows(ctx, userID)
	default: // ScopeAll
		all := make([]CSVRow, 0, 32)
		if tRows, err := s.collectTaskRows(ctx, userID, loc, "all"); err == nil {
			all = append(all, tRows...)
		} else {
			return nil, err
		}
		if cRows, err := s.collectCourseRows(ctx, userID); err == nil {
			all = append(all, cRows...)
		} else {
			return nil, err
		}
		if oRows, err := s.collectOrgAgendaRows(ctx, userID); err == nil {
			all = append(all, oRows...)
		} else {
			return nil, err
		}
		if rRows, err := s.collectRoutineRows(ctx, userID); err == nil {
			all = append(all, rRows...)
		} else {
			return nil, err
		}
		if hRows, err := s.collectHabitRows(ctx, userID); err == nil {
			all = append(all, hRows...)
		} else {
			return nil, err
		}
		return all, nil
	}
}

func (s *Service) GetSummary(ctx context.Context, userID uuid.UUID) (*ExportSummaryDTO, error) {
	loc := s.loadUserLocation(ctx, userID)

	allTasks, err := s.collectTaskRows(ctx, userID, loc, "all")
	if err != nil {
		return nil, err
	}
	courses, err := s.collectCourseRows(ctx, userID)
	if err != nil {
		return nil, err
	}
	courseTasks, err := s.collectTaskRows(ctx, userID, loc, "course_only")
	if err != nil {
		return nil, err
	}
	orgTasks, err := s.collectTaskRows(ctx, userID, loc, "org_only")
	if err != nil {
		return nil, err
	}
	orgAgendas, err := s.collectOrgAgendaRows(ctx, userID)
	if err != nil {
		return nil, err
	}
	routines, err := s.collectRoutineRows(ctx, userID)
	if err != nil {
		return nil, err
	}
	habits, err := s.collectHabitRows(ctx, userID)
	if err != nil {
		return nil, err
	}

	combined := make([]CSVRow, 0, len(allTasks)+len(courses)+len(orgAgendas)+len(routines)+len(habits))
	combined = append(combined, allTasks...)
	combined = append(combined, courses...)
	combined = append(combined, orgAgendas...)
	combined = append(combined, routines...)
	combined = append(combined, habits...)

	catCounts := make(map[string]*CategoryCountDTO)
	catOrder := make([]string, 0, 8)
	for _, row := range combined {
		existing, ok := catCounts[row.Kategori]
		if !ok {
			existing = &CategoryCountDTO{
				CategoryName: row.Kategori,
				ColorHex:     row.CategoryColor,
				Count:        0,
			}
			catCounts[row.Kategori] = existing
			catOrder = append(catOrder, row.Kategori)
		}
		existing.Count++
	}

	categories := make([]CategoryCountDTO, 0, len(catOrder))
	for _, name := range catOrder {
		categories = append(categories, *catCounts[name])
	}

	countsByScope := map[string]int{
		ScopeAll:            len(combined),
		ScopeTasks:          len(allTasks),
		ScopeCourses:        len(courses),
		ScopeCourseTasks:    len(courseTasks),
		ScopeOrgTasks:       len(orgTasks),
		ScopeOrgAgendas:     len(orgAgendas),
		ScopeWeeklyRoutines: len(routines),
		ScopeHabits:         len(habits),
	}

	scopes := make([]ScopeCountDTO, 0, len(ValidScopes))
	for _, vs := range ValidScopes {
		scopes = append(scopes, ScopeCountDTO{
			Scope: vs.Scope,
			Label: vs.Label,
			Count: countsByScope[vs.Scope],
		})
	}

	return &ExportSummaryDTO{
		TotalRecords: len(combined),
		Columns:      StandardCSVColumns,
		Scopes:       scopes,
		Categories:   categories,
	}, nil
}

// RenderCSV encodes rows with leading UTF-8 BOM (\xEF\xBB\xBF) and exact 8 standard headers.
func RenderCSV(rows []CSVRow) ([]byte, error) {
	var buf bytes.Buffer
	// Write UTF-8 BOM so Microsoft Excel detects UTF-8 encoding automatically.
	buf.Write([]byte{0xEF, 0xBB, 0xBF})

	writer := csv.NewWriter(&buf)
	if err := writer.Write(StandardCSVColumns); err != nil {
		return nil, err
	}
	for _, r := range rows {
		if err := writer.Write([]string{
			r.Kategori,
			r.Judul,
			r.Sumber,
			r.HariDeadline,
			r.Jam,
			r.TempatRuang,
			r.Status,
			r.Keterangan,
		}); err != nil {
			return nil, err
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (s *Service) ExportCSV(ctx context.Context, userID uuid.UUID, scope string) ([]byte, string, error) {
	if scope == "" {
		scope = ScopeAll
	}
	rows, err := s.collectByScope(ctx, userID, scope)
	if err != nil {
		return nil, "", err
	}
	data, err := RenderCSV(rows)
	if err != nil {
		return nil, "", err
	}
	loc := s.loadUserLocation(ctx, userID)
	filename := fmt.Sprintf("pleriva-export-%s-%s.csv", scope, time.Now().In(loc).Format("2006-01-02"))
	return data, filename, nil
}

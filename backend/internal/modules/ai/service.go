package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/firdyridho/pleriva/backend/internal/db/sqlc"
	"github.com/firdyridho/pleriva/backend/internal/shared/response"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

const (
	nvidiaChatEndpoint = "https://integrate.api.nvidia.com/v1/chat/completions"
	maxHistoryTurns    = 6
	nvidiaHTTPTimeout  = 7 * time.Second
)

var (
	thinkBlockRegex   = regexp.MustCompile(`(?is)<think>.*?</think>`)
	thinkUnclosedRe   = regexp.MustCompile(`(?is)<think>.*$`)
	domainKeywordsAll = []string{
		"jadwal", "tugas", "kuliah", "matkul", "mata kuliah", "uts", "uas",
		"organisasi", "ukm", "ormawa", "hari ini", "besok", "deadline",
		"tenggat", "habit", "kebiasaan", "rutinitas", "goal", "target",
		"kalender", "agenda", "rapat", "bagi waktu", "prioritas",
	}
)

type ValidationError struct {
	Fields []response.FieldError
}

func (v *ValidationError) Error() string {
	return "validation failed"
}

type Service struct {
	queries       sqlc.Querier
	nvidiaAPIKey  string
	primaryModel  string
	fallbackModel string
	endpoint      string
	httpClient    *http.Client
}

func NewService(queries sqlc.Querier, nvidiaAPIKey, primaryModel, fallbackModel string) *Service {
	if strings.TrimSpace(primaryModel) == "" {
		primaryModel = "meta/llama-3.2-11b-vision-instruct"
	}
	if strings.TrimSpace(fallbackModel) == "" {
		fallbackModel = "openai/gpt-oss-20b"
	}
	return &Service{
		queries:       queries,
		nvidiaAPIKey:  strings.TrimSpace(nvidiaAPIKey),
		primaryModel:  strings.TrimSpace(primaryModel),
		fallbackModel: strings.TrimSpace(fallbackModel),
		endpoint:      nvidiaChatEndpoint,
		httpClient:    &http.Client{Timeout: nvidiaHTTPTimeout},
	}
}

// StripThinkTags removes all <think>...</think> reasoning blocks before sending responses.
func StripThinkTags(raw string) string {
	cleaned := thinkBlockRegex.ReplaceAllString(raw, "")
	cleaned = thinkUnclosedRe.ReplaceAllString(cleaned, "")
	return strings.TrimSpace(cleaned)
}

// NormalizeHistory filters valid turns and keeps at most the latest 6 turns.
func NormalizeHistory(history []HistoryTurn) []HistoryTurn {
	valid := make([]HistoryTurn, 0, len(history))
	for _, h := range history {
		role := strings.ToLower(strings.TrimSpace(h.Role))
		if role != "user" && role != "assistant" {
			continue
		}
		content := strings.TrimSpace(h.Content)
		if content == "" {
			continue
		}
		valid = append(valid, HistoryTurn{
			Role:    role,
			Content: content,
		})
	}
	if len(valid) > maxHistoryTurns {
		valid = valid[len(valid)-maxHistoryTurns:]
	}
	return valid
}

// IsDomainQuery returns true when prompt relates to student schedule/tasks/kuliah/org data in PostgreSQL.
func IsDomainQuery(prompt string) bool {
	lower := strings.ToLower(prompt)
	for _, kw := range domainKeywordsAll {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}

type userContextSnapshot struct {
	NowLocal     time.Time
	Timezone     string
	TodayISO     string
	TodayDay     string
	TomorrowISO  string
	TomorrowDay  string
	StudentName  string
	Major        string
	Courses      []courseSnap
	Tasks        []taskSnap
	Orgs         []string
	Agendas      []agendaSnap
	Routines     []routineSnap
	Habits       []habitSnap
	Goals        []goalSnap
}

type courseSnap struct {
	Title     string
	DayOfWeek string
	StartTime string
	EndTime   string
	Room      string
	Lecturer  string
	ExamNote  string
}

type taskSnap struct {
	Title    string
	Status   string
	Priority string
	DueLabel string
	Source   string
}

type agendaSnap struct {
	Title    string
	OrgName  string
	Date     string
	Time     string
	Location string
	Status   string
}

type routineSnap struct {
	Title     string
	DayOfWeek string
	StartTime string
	EndTime   string
	Location  string
}

type habitSnap struct {
	Title     string
	HabitType string
	TodayDone bool
	Progress  string
}

type goalSnap struct {
	Title      string
	Status     string
	TargetDate string
}

func dayNameEN(wd time.Weekday) string {
	switch wd {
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

func dayLabelID(dayEN string) string {
	switch strings.ToLower(dayEN) {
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
		return dayEN
	}
}

func formatPGTime(t pgtype.Time) string {
	if !t.Valid || t.Microseconds < 0 {
		return ""
	}
	totalSeconds := t.Microseconds / 1_000_000
	return fmt.Sprintf("%02d:%02d", totalSeconds/3600, (totalSeconds%3600)/60)
}

func (s *Service) collectSnapshot(ctx context.Context, userID uuid.UUID) (*userContextSnapshot, error) {
	tzName := "Asia/Jakarta"
	if prefs, err := s.queries.GetUserPreferences(ctx, userID); err == nil && strings.TrimSpace(prefs.Timezone) != "" {
		tzName = prefs.Timezone
	}
	loc, err := time.LoadLocation(tzName)
	if err != nil {
		loc = time.FixedZone("WIB", 7*3600)
		tzName = "Asia/Jakarta"
	}

	nowLocal := time.Now().In(loc)
	today := time.Date(nowLocal.Year(), nowLocal.Month(), nowLocal.Day(), 0, 0, 0, 0, loc)
	tomorrow := today.AddDate(0, 0, 1)

	snap := &userContextSnapshot{
		NowLocal:    nowLocal,
		Timezone:    tzName,
		TodayISO:    today.Format("2006-01-02"),
		TodayDay:    dayNameEN(today.Weekday()),
		TomorrowISO: tomorrow.Format("2006-01-02"),
		TomorrowDay: dayNameEN(tomorrow.Weekday()),
		StudentName: "Mahasiswa",
	}

	if u, err := s.queries.GetUserByID(ctx, userID); err == nil {
		snap.StudentName = u.FullName
		if u.Major != nil {
			snap.Major = *u.Major
		}
	}

	includeArchived := false
	if courses, err := s.queries.ListCoursesByUser(ctx, sqlc.ListCoursesByUserParams{
		UserID:          userID,
		IncludeArchived: &includeArchived,
	}); err == nil {
		for _, c := range courses {
			room := ""
			if c.Room != nil {
				room = *c.Room
			}
			lecturer := ""
			if c.Lecturer != nil {
				lecturer = *c.Lecturer
			}
			var exams []string
			if c.UtsExamAt != nil {
				exams = append(exams, "UTS "+c.UtsExamAt.In(loc).Format("2006-01-02 15:04"))
			}
			if c.UasExamAt != nil {
				exams = append(exams, "UAS "+c.UasExamAt.In(loc).Format("2006-01-02 15:04"))
			}
			snap.Courses = append(snap.Courses, courseSnap{
				Title:     c.Title,
				DayOfWeek: c.DayOfWeek,
				StartTime: formatPGTime(c.StartTime),
				EndTime:   formatPGTime(c.EndTime),
				Room:      room,
				Lecturer:  lecturer,
				ExamNote:  strings.Join(exams, ", "),
			})
		}
	}

	archivedMode := "active"
	if tasks, err := s.queries.ListTasksByUser(ctx, sqlc.ListTasksByUserParams{
		UserID:       userID,
		Limit:        50,
		Offset:       0,
		ArchivedMode: &archivedMode,
	}); err == nil {
		for _, t := range tasks {
			if t.Status == "completed" || t.Status == "cancelled" {
				continue
			}
			dueLabel := "Tanpa deadline"
			if t.DueAt != nil {
				dueLabel = t.DueAt.In(loc).Format("2006-01-02 15:04")
			} else if t.DueDate.Valid {
				dueLabel = t.DueDate.Time.Format("2006-01-02")
			}
			src := "Personal"
			if t.CourseTitle != nil {
				src = "Kuliah: " + *t.CourseTitle
			} else if t.OrgName != nil {
				src = "Org: " + *t.OrgName
			}
			snap.Tasks = append(snap.Tasks, taskSnap{
				Title:    t.Title,
				Status:   t.Status,
				Priority: t.Priority,
				DueLabel: dueLabel,
				Source:   src,
			})
		}
	}

	if orgs, err := s.queries.ListOrganisationsByUser(ctx, sqlc.ListOrganisationsByUserParams{
		UserID:          userID,
		IncludeArchived: &includeArchived,
	}); err == nil {
		for _, o := range orgs {
			snap.Orgs = append(snap.Orgs, o.Name)
		}
	}

	if agendas, err := s.queries.ListCalendarOrgAgendas(ctx, sqlc.ListCalendarOrgAgendasParams{
		UserID:    userID,
		StartDate: pgtype.Date{Time: today, Valid: true},
		EndDate:   pgtype.Date{Time: today.AddDate(0, 0, 14), Valid: true},
	}); err == nil {
		for _, a := range agendas {
			dt := ""
			if a.AgendaDate.Valid {
				dt = a.AgendaDate.Time.Format("2006-01-02")
			}
			tm := formatPGTime(a.StartTime)
			if end := formatPGTime(a.EndTime); tm != "" && end != "" {
				tm = tm + "-" + end
			}
			locStr := ""
			if a.Location != nil {
				locStr = *a.Location
			}
			snap.Agendas = append(snap.Agendas, agendaSnap{
				Title:    a.Title,
				OrgName:  a.OrgName,
				Date:     dt,
				Time:     tm,
				Location: locStr,
				Status:   a.Status,
			})
		}
	}

	if routines, err := s.queries.ListWeeklyRoutinesByUser(ctx, sqlc.ListWeeklyRoutinesByUserParams{
		UserID: userID,
	}); err == nil {
		for _, wr := range routines {
			locStr := ""
			if wr.Location != nil {
				locStr = *wr.Location
			}
			snap.Routines = append(snap.Routines, routineSnap{
				Title:     wr.Title,
				DayOfWeek: wr.DayOfWeek,
				StartTime: formatPGTime(wr.StartTime),
				EndTime:   formatPGTime(wr.EndTime),
				Location:  locStr,
			})
		}
	}

	if habits, err := s.queries.ListHabitsByUser(ctx, sqlc.ListHabitsByUserParams{
		UserID:          userID,
		IncludeArchived: &includeArchived,
	}); err == nil {
		logs, _ := s.queries.ListHabitLogsByUser(ctx, sqlc.ListHabitLogsByUserParams{
			UserID:   userID,
			FromDate: pgtype.Date{Time: today, Valid: true},
		})
		todayVal := make(map[uuid.UUID]float64)
		for _, l := range logs {
			if l.LogDate.Valid && l.LogDate.Time.Format("2006-01-02") == snap.TodayISO {
				todayVal[l.HabitID] += l.Value
			}
		}
		for _, h := range habits {
			val := todayVal[h.ID]
			done := false
			prog := "Belum"
			if h.HabitType == "binary" {
				done = val >= 1
				if done {
					prog = "Selesai"
				}
			} else if h.TargetValue != nil && *h.TargetValue > 0 {
				done = val >= *h.TargetValue
				unit := ""
				if h.Unit != nil {
					unit = " " + *h.Unit
				}
				prog = fmt.Sprintf("%.0f/%.0f%s", val, *h.TargetValue, unit)
			}
			snap.Habits = append(snap.Habits, habitSnap{
				Title:     h.Title,
				HabitType: h.HabitType,
				TodayDone: done,
				Progress:  prog,
			})
		}
	}

	if goals, err := s.queries.ListGoalsByUser(ctx, sqlc.ListGoalsByUserParams{
		UserID:          userID,
		IncludeArchived: &includeArchived,
	}); err == nil {
		for _, g := range goals {
			if g.Status == "completed" || g.Status == "cancelled" {
				continue
			}
			td := ""
			if g.TargetDate.Valid {
				td = g.TargetDate.Time.Format("2006-01-02")
			}
			snap.Goals = append(snap.Goals, goalSnap{
				Title:      g.Title,
				Status:     g.Status,
				TargetDate: td,
			})
		}
	}

	return snap, nil
}

func BuildSystemPrompt(snap *userContextSnapshot) string {
	var b strings.Builder
	b.WriteString("Kamu adalah Pleriva AI, asisten produktivitas dan studi mahasiswa yang tenang, suportif, non-punitif, dan praktis.\n")
	b.WriteString("Jawablah selalu dalam Bahasa Indonesia yang rapi menggunakan format Markdown jika membantu.\n")
	b.WriteString("Filosofi Pleriva: Masa depan layak diperjuangkan, tetapi pengguna juga layak beristirahat.\n\n")
	b.WriteString(fmt.Sprintf("Konteks Waktu Real-Time (%s): %s, %s %s.\n",
		snap.Timezone, dayLabelID(snap.TodayDay), snap.TodayISO, snap.NowLocal.Format("15:04")))
	b.WriteString(fmt.Sprintf("Pengguna: %s", snap.StudentName))
	if snap.Major != "" {
		b.WriteString(" (" + snap.Major + ")")
	}
	b.WriteString(".\n")

	if len(snap.Courses) > 0 {
		b.WriteString("\nMata Kuliah Aktif:\n")
		for _, c := range snap.Courses {
			b.WriteString(fmt.Sprintf("- %s (%s %s-%s, R.%s)%s\n",
				c.Title, dayLabelID(c.DayOfWeek), c.StartTime, c.EndTime, c.Room,
				func() string {
					if c.ExamNote != "" {
						return " [" + c.ExamNote + "]"
					}
					return ""
				}()))
		}
	}

	if len(snap.Tasks) > 0 {
		b.WriteString("\nTugas Aktif:\n")
		limit := len(snap.Tasks)
		if limit > 15 {
			limit = 15
		}
		for i := 0; i < limit; i++ {
			t := snap.Tasks[i]
			b.WriteString(fmt.Sprintf("- %s [%s | prioritas:%s | %s | deadline:%s]\n",
				t.Title, t.Source, t.Priority, t.Status, t.DueLabel))
		}
	}

	if len(snap.Agendas) > 0 {
		b.WriteString("\nAgenda Organisasi Mendatang:\n")
		for _, a := range snap.Agendas {
			b.WriteString(fmt.Sprintf("- %s (%s, %s %s)\n", a.Title, a.OrgName, a.Date, a.Time))
		}
	}

	if len(snap.Routines) > 0 {
		b.WriteString("\nRutinitas Mingguan:\n")
		for _, r := range snap.Routines {
			b.WriteString(fmt.Sprintf("- %s (%s %s-%s)\n", r.Title, dayLabelID(r.DayOfWeek), r.StartTime, r.EndTime))
		}
	}

	if len(snap.Habits) > 0 {
		b.WriteString("\nHabit Hari Ini:\n")
		for _, h := range snap.Habits {
			b.WriteString(fmt.Sprintf("- %s: %s\n", h.Title, h.Progress))
		}
	}

	if len(snap.Goals) > 0 {
		b.WriteString("\nGoals Aktif:\n")
		for _, g := range snap.Goals {
			b.WriteString(fmt.Sprintf("- %s (%s)\n", g.Title, g.Status))
		}
	}

	return b.String()
}

// buildRuleEngineReply produces a deterministic DB-aware Markdown reply when external LLM fails.
func buildRuleEngineReply(prompt string, snap *userContextSnapshot) string {
	lower := strings.ToLower(prompt)
	var b strings.Builder

	isTomorrow := strings.Contains(lower, "besok")
	targetDay := snap.TodayDay
	targetISO := snap.TodayISO
	dayHeading := "Hari Ini"
	if isTomorrow {
		targetDay = snap.TomorrowDay
		targetISO = snap.TomorrowISO
		dayHeading = "Besok"
	}

	if strings.Contains(lower, "deadline") || strings.Contains(lower, "tenggat") || strings.Contains(lower, "prioritas") || strings.Contains(lower, "tugas") {
		b.WriteString(fmt.Sprintf("### Ringkasan Prioritas & Tugas Aktif (%s)\n\n", snap.TodayISO))
		if len(snap.Tasks) == 0 {
			b.WriteString("Saat ini belum ada tugas aktif yang menunggu. Kamu bisa beristirahat atau mencatat rencana baru lewat tombol `+`.\n")
		} else {
			limit := len(snap.Tasks)
			if limit > 8 {
				limit = 8
			}
			for i := 0; i < limit; i++ {
				t := snap.Tasks[i]
				b.WriteString(fmt.Sprintf("- **%s** — %s | Prioritas `%s` | Deadline: `%s`\n",
					t.Title, t.Source, t.Priority, t.DueLabel))
			}
		}
		b.WriteString("\n> Tips tenang: kerjakan 1 tugas berprioritas tinggi dalam blok 45–60 menit, lalu beri jeda istirahat.")
		return b.String()
	}

	if strings.Contains(lower, "organisasi") || strings.Contains(lower, "bagi waktu") || strings.Contains(lower, "ukm") {
		b.WriteString("### Pembagian Waktu Kuliah & Organisasi\n\n")
		if len(snap.Orgs) > 0 {
			b.WriteString("**Organisasi aktif:** " + strings.Join(snap.Orgs, ", ") + "\n\n")
		}
		if len(snap.Agendas) > 0 {
			b.WriteString("**Agenda terdekat (14 hari):**\n")
			for _, a := range snap.Agendas {
				b.WriteString(fmt.Sprintf("- `%s` **%s** (%s) %s\n", a.Date, a.Title, a.OrgName, a.Time))
			}
		} else {
			b.WriteString("Belum ada agenda organisasi terjadwal dalam 14 hari ke depan.\n")
		}
		b.WriteString(fmt.Sprintf("\n**Tugas aktif tersisa:** `%d` item.\n", len(snap.Tasks)))
		return b.String()
	}

	// Default structured day schedule (Today / Tomorrow / Habits / Routines)
	b.WriteString(fmt.Sprintf("### Jadwal %s — %s (%s)\n\n", dayHeading, dayLabelID(targetDay), targetISO))

	var classesToday []courseSnap
	for _, c := range snap.Courses {
		if c.DayOfWeek == targetDay {
			classesToday = append(classesToday, c)
		}
	}
	if len(classesToday) > 0 {
		b.WriteString("**Mata Kuliah:**\n")
		for _, c := range classesToday {
			b.WriteString(fmt.Sprintf("- `%s–%s` **%s** (Ruang %s)\n", c.StartTime, c.EndTime, c.Title, c.Room))
		}
		b.WriteString("\n")
	}

	var routinesToday []routineSnap
	for _, r := range snap.Routines {
		if r.DayOfWeek == targetDay {
			routinesToday = append(routinesToday, r)
		}
	}
	if len(routinesToday) > 0 {
		b.WriteString("**Rutinitas Mingguan:**\n")
		for _, r := range routinesToday {
			b.WriteString(fmt.Sprintf("- `%s–%s` **%s**\n", r.StartTime, r.EndTime, r.Title))
		}
		b.WriteString("\n")
	}

	var agendasToday []agendaSnap
	for _, a := range snap.Agendas {
		if a.Date == targetISO {
			agendasToday = append(agendasToday, a)
		}
	}
	if len(agendasToday) > 0 {
		b.WriteString("**Agenda Organisasi:**\n")
		for _, a := range agendasToday {
			b.WriteString(fmt.Sprintf("- `%s` **%s** (%s)\n", a.Time, a.Title, a.OrgName))
		}
		b.WriteString("\n")
	}

	if len(classesToday) == 0 && len(routinesToday) == 0 && len(agendasToday) == 0 {
		b.WriteString("Belum ada kelas kuliah, rutinitas, atau agenda organisasi di tanggal ini.\n\n")
	}

	if len(snap.Habits) > 0 && !isTomorrow {
		b.WriteString("**Checklist Habit Hari Ini:**\n")
		for _, h := range snap.Habits {
			b.WriteString(fmt.Sprintf("- %s: `%s`\n", h.Title, h.Progress))
		}
	}
	return strings.TrimSpace(b.String())
}

type nvidiaMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type nvidiaRequest struct {
	Model       string          `json:"model"`
	Messages    []nvidiaMessage `json:"messages"`
	Temperature float64         `json:"temperature"`
	TopP        float64         `json:"top_p"`
	MaxTokens   int             `json:"max_tokens"`
}

type nvidiaResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

var errNvidiaReachableNon200 = errors.New("nvidia returned non-200 status")

func (s *Service) callNvidiaModel(ctx context.Context, model, systemPrompt string, history []HistoryTurn, userMessage string) (reply string, reachable bool, err error) {
	msgs := make([]nvidiaMessage, 0, len(history)+2)
	msgs = append(msgs, nvidiaMessage{Role: "system", Content: systemPrompt})
	for _, h := range history {
		msgs = append(msgs, nvidiaMessage(h))
	}
	msgs = append(msgs, nvidiaMessage{Role: "user", Content: userMessage})

	payload, err := json.Marshal(nvidiaRequest{
		Model:       model,
		Messages:    msgs,
		Temperature: 0.65,
		TopP:        0.9,
		MaxTokens:   1800,
	})
	if err != nil {
		return "", false, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.endpoint, bytes.NewReader(payload))
	if err != nil {
		return "", false, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.nvidiaAPIKey)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", false, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", true, err
	}

	if resp.StatusCode != http.StatusOK {
		return "", true, fmt.Errorf("%w: %d", errNvidiaReachableNon200, resp.StatusCode)
	}

	var parsed nvidiaResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return "", true, err
	}
	if len(parsed.Choices) == 0 {
		return "", true, errors.New("empty choices from nvidia")
	}

	cleaned := StripThinkTags(parsed.Choices[0].Message.Content)
	if cleaned == "" {
		return "", true, errors.New("empty content after stripping think tags")
	}
	return cleaned, true, nil
}

func (s *Service) Chat(ctx context.Context, userID uuid.UUID, req ChatRequest) (*ChatResponse, error) {
	msg := strings.TrimSpace(req.Message)
	if msg == "" {
		return nil, &ValidationError{
			Fields: []response.FieldError{{Field: "message", Message: "Pesan tidak boleh kosong."}},
		}
	}
	if len([]rune(msg)) > 4000 {
		return nil, &ValidationError{
			Fields: []response.FieldError{{Field: "message", Message: "Pesan maksimal 4000 karakter."}},
		}
	}

	history := NormalizeHistory(req.History)
	snap, err := s.collectSnapshot(ctx, userID)
	if err != nil {
		return nil, err
	}
	systemPrompt := BuildSystemPrompt(snap)

	// Tier 1 & Tier 2: NVIDIA NIM API
	if s.nvidiaAPIKey != "" {
		reply, reachable, err := s.callNvidiaModel(ctx, s.primaryModel, systemPrompt, history, msg)
		if err == nil {
			return &ChatResponse{
				Reply:        reply,
				SourceTier:   "nvidia_primary",
				ModelUsed:    s.primaryModel,
				NeedClientAI: false,
			}, nil
		}

		// Tier 2 only when endpoint responded with non-200 HTTP while reachable
		if reachable && errors.Is(err, errNvidiaReachableNon200) && s.fallbackModel != "" && s.fallbackModel != s.primaryModel {
			reply2, _, err2 := s.callNvidiaModel(ctx, s.fallbackModel, systemPrompt, history, msg)
			if err2 == nil {
				return &ChatResponse{
					Reply:        reply2,
					SourceTier:   "nvidia_fallback",
					ModelUsed:    s.fallbackModel,
					NeedClientAI: false,
				}, nil
			}
		}
	}

	// Tier 3A: Local DB-Aware Rule Engine for student schedule/task/kuliah/org prompts
	if IsDomainQuery(msg) {
		return &ChatResponse{
			Reply:        StripThinkTags(buildRuleEngineReply(msg, snap)),
			SourceTier:   "rule_engine",
			NeedClientAI: false,
		}, nil
	}

	// Tier 3B: Signal frontend to use Pollinations client-side AI fallback with context prompt
	return &ChatResponse{
		Reply:        "",
		SourceTier:   "client_fallback",
		NeedClientAI: true,
		SystemPrompt: systemPrompt,
	}, nil
}

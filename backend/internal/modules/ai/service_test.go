package ai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/firdyridho/pleriva/backend/internal/db/sqlc"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type stubAIQuerier struct {
	sqlc.Queries
}

func (s *stubAIQuerier) GetUserPreferences(context.Context, uuid.UUID) (sqlc.UserPreference, error) {
	return sqlc.UserPreference{Timezone: "Asia/Jakarta", WeekStart: "monday"}, nil
}

func (s *stubAIQuerier) GetUserByID(context.Context, uuid.UUID) (sqlc.User, error) {
	return sqlc.User{FullName: "Ridho"}, nil
}

func (s *stubAIQuerier) ListCoursesByUser(context.Context, sqlc.ListCoursesByUserParams) ([]sqlc.ListCoursesByUserRow, error) {
	return nil, nil
}

func (s *stubAIQuerier) ListTasksByUser(context.Context, sqlc.ListTasksByUserParams) ([]sqlc.ListTasksByUserRow, error) {
	return []sqlc.ListTasksByUserRow{
		{
			Title:    "Skripsi Bab 3",
			Status:   "in_progress",
			Priority: "high",
			DueDate:  pgtype.Date{Time: time.Now().AddDate(0, 0, 2), Valid: true},
		},
	}, nil
}

func (s *stubAIQuerier) ListOrganisationsByUser(context.Context, sqlc.ListOrganisationsByUserParams) ([]sqlc.ListOrganisationsByUserRow, error) {
	return nil, nil
}

func (s *stubAIQuerier) ListCalendarOrgAgendas(context.Context, sqlc.ListCalendarOrgAgendasParams) ([]sqlc.ListCalendarOrgAgendasRow, error) {
	return nil, nil
}

func (s *stubAIQuerier) ListWeeklyRoutinesByUser(context.Context, sqlc.ListWeeklyRoutinesByUserParams) ([]sqlc.ListWeeklyRoutinesByUserRow, error) {
	return nil, nil
}

func (s *stubAIQuerier) ListHabitsByUser(context.Context, sqlc.ListHabitsByUserParams) ([]sqlc.ListHabitsByUserRow, error) {
	return nil, nil
}

func (s *stubAIQuerier) ListHabitLogsByUser(context.Context, sqlc.ListHabitLogsByUserParams) ([]sqlc.HabitLog, error) {
	return nil, nil
}

func (s *stubAIQuerier) ListGoalsByUser(context.Context, sqlc.ListGoalsByUserParams) ([]sqlc.GetGoalByIDRow, error) {
	return nil, nil
}

func TestStripThinkTagsAndNormalizeHistory(t *testing.T) {
	raw := "<think>internal reasoning\nline 2</think>\n\nHalo **Mahasiswa**!"
	if got := StripThinkTags(raw); got != "Halo **Mahasiswa**!" {
		t.Fatalf("expected stripped response, got %q", got)
	}

	turns := make([]HistoryTurn, 0, 9)
	for i := 0; i < 8; i++ {
		turns = append(turns, HistoryTurn{Role: "user", Content: "msg"})
	}
	turns = append(turns, HistoryTurn{Role: "system", Content: "ignored"})

	norm := NormalizeHistory(turns)
	if len(norm) != 6 {
		t.Fatalf("expected max 6 turns kept, got %d", len(norm))
	}
}

func TestFourTierFallbackRouting(t *testing.T) {
	userID := uuid.New()

	t.Run("tier 2 triggers when tier 1 returns non-200 while endpoint reachable", func(t *testing.T) {
		var calls int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			n := atomic.AddInt32(&calls, 1)
			var req nvidiaRequest
			_ = json.NewDecoder(r.Body).Decode(&req)
			if n == 1 {
				w.WriteHeader(http.StatusTooManyRequests)
				return
			}
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"choices": []map[string]any{
					{"message": map[string]string{"content": "<think>trace</think>Jawaban dari fallback model."}},
				},
			})
		}))
		defer srv.Close()

		svc := NewService(&stubAIQuerier{}, "test-key", "meta/llama-3.2-11b-vision-instruct", "openai/gpt-oss-20b")
		svc.endpoint = srv.URL

		res, err := svc.Chat(context.Background(), userID, ChatRequest{Message: "Jelaskan OOP"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.SourceTier != "nvidia_fallback" || res.Reply != "Jawaban dari fallback model." {
			t.Fatalf("expected nvidia_fallback with stripped reply, got %+v", res)
		}
	})

	t.Run("tier 3A rule engine replies locally for schedule/task prompt without API key", func(t *testing.T) {
		svc := NewService(&stubAIQuerier{}, "", "", "")
		res, err := svc.Chat(context.Background(), userID, ChatRequest{Message: "Apa prioritas deadline tugas saya?"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.SourceTier != "rule_engine" || res.NeedClientAI {
			t.Fatalf("expected rule_engine tier, got %+v", res)
		}
		if res.Reply == "" {
			t.Fatalf("expected non-empty rule engine reply")
		}
	})

	t.Run("tier 3B returns need_client_ai true for general coding question without API key", func(t *testing.T) {
		svc := NewService(&stubAIQuerier{}, "", "", "")
		res, err := svc.Chat(context.Background(), userID, ChatRequest{Message: "Buatkan contoh quicksort di Go"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.SourceTier != "client_fallback" || !res.NeedClientAI || res.SystemPrompt == "" {
			t.Fatalf("expected client_fallback with need_client_ai=true & system_prompt, got %+v", res)
		}
	})
}

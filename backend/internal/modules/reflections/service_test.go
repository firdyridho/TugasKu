package reflections

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/firdyridho/pleriva/backend/internal/db/sqlc"
	"github.com/firdyridho/pleriva/backend/internal/shared/middleware"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type stubReflectionsQuerier struct {
	sqlc.Querier
	templates map[uuid.UUID]sqlc.ReflectionTemplate
	entries   map[uuid.UUID]sqlc.ReflectionEntry
}

func newStubQuerier() *stubReflectionsQuerier {
	sysID := uuid.MustParse("00000000-0000-7000-8000-000000000001")
	now := time.Now().UTC()
	slug := "sscc"
	return &stubReflectionsQuerier{
		templates: map[uuid.UUID]sqlc.ReflectionTemplate{
			sysID: {
				ID:        sysID,
				Title:     "Refleksi SSCC",
				Slug:      &slug,
				Prompts:   []byte(`[{"key":"start","label":"Start","placeholder":"Hal baik apa?"}]`),
				IsSystem:  true,
				CreatedAt: now,
				UpdatedAt: now,
			},
		},
		entries: map[uuid.UUID]sqlc.ReflectionEntry{},
	}
}

func (s *stubReflectionsQuerier) GetReflectionTemplateByID(_ context.Context, arg sqlc.GetReflectionTemplateByIDParams) (sqlc.ReflectionTemplate, error) {
	t, ok := s.templates[arg.ID]
	if !ok || t.DeletedAt != nil {
		return sqlc.ReflectionTemplate{}, pgx.ErrNoRows
	}
	if !t.IsSystem && (!t.UserID.Valid || t.UserID.UUID != arg.UserID) {
		return sqlc.ReflectionTemplate{}, pgx.ErrNoRows
	}
	return t, nil
}

func (s *stubReflectionsQuerier) CreateReflectionTemplate(_ context.Context, arg sqlc.CreateReflectionTemplateParams) (sqlc.ReflectionTemplate, error) {
	now := time.Now().UTC()
	t := sqlc.ReflectionTemplate{
		ID:          arg.ID,
		UserID:      arg.UserID,
		Title:       arg.Title,
		Slug:        arg.Slug,
		Description: arg.Description,
		Prompts:     arg.Prompts,
		IsSystem:    false,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	s.templates[t.ID] = t
	return t, nil
}

func (s *stubReflectionsQuerier) CreateReflectionEntry(_ context.Context, arg sqlc.CreateReflectionEntryParams) (sqlc.ReflectionEntry, error) {
	now := time.Now().UTC()
	e := sqlc.ReflectionEntry{
		ID:         arg.ID,
		UserID:     arg.UserID,
		TemplateID: arg.TemplateID,
		Title:      arg.Title,
		EntryDate:  arg.EntryDate,
		PeriodType: arg.PeriodType,
		Responses:  arg.Responses,
		IsDraft:    arg.IsDraft,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	s.entries[e.ID] = e
	return e, nil
}

func (s *stubReflectionsQuerier) GetReflectionEntryByID(_ context.Context, arg sqlc.GetReflectionEntryByIDParams) (sqlc.GetReflectionEntryByIDRow, error) {
	e, ok := s.entries[arg.ID]
	if !ok || e.UserID != arg.UserID || e.DeletedAt != nil {
		return sqlc.GetReflectionEntryByIDRow{}, pgx.ErrNoRows
	}
	row := sqlc.GetReflectionEntryByIDRow{
		ID:         e.ID,
		UserID:     e.UserID,
		TemplateID: e.TemplateID,
		Title:      e.Title,
		EntryDate:  e.EntryDate,
		PeriodType: e.PeriodType,
		Responses:  e.Responses,
		IsDraft:    e.IsDraft,
		ArchivedAt: e.ArchivedAt,
		CreatedAt:  e.CreatedAt,
		UpdatedAt:  e.UpdatedAt,
		DeletedAt:  e.DeletedAt,
	}
	if e.TemplateID.Valid {
		if t, exists := s.templates[e.TemplateID.UUID]; exists && t.DeletedAt == nil {
			title := t.Title
			isSys := t.IsSystem
			row.TemplateTitle = &title
			row.TemplateSlug = t.Slug
			row.TemplatePrompts = t.Prompts
			row.TemplateIsSystem = &isSys
		}
	}
	return row, nil
}

func (s *stubReflectionsQuerier) UpdateReflectionEntry(_ context.Context, arg sqlc.UpdateReflectionEntryParams) (sqlc.ReflectionEntry, error) {
	e, ok := s.entries[arg.ID]
	if !ok || e.UserID != arg.UserID || e.DeletedAt != nil {
		return sqlc.ReflectionEntry{}, pgx.ErrNoRows
	}
	e.Title = arg.Title
	e.EntryDate = arg.EntryDate
	e.PeriodType = arg.PeriodType
	e.Responses = arg.Responses
	e.IsDraft = arg.IsDraft
	e.UpdatedAt = time.Now().UTC()
	s.entries[arg.ID] = e
	return e, nil
}

func (s *stubReflectionsQuerier) CountReflectionEntriesByUser(_ context.Context, _ sqlc.CountReflectionEntriesByUserParams) (int64, error) {
	return int64(len(s.entries)), nil
}

func (s *stubReflectionsQuerier) ListReflectionEntriesByUser(_ context.Context, arg sqlc.ListReflectionEntriesByUserParams) ([]sqlc.ListReflectionEntriesByUserRow, error) {
	out := []sqlc.ListReflectionEntriesByUserRow{}
	for _, e := range s.entries {
		if e.UserID == arg.UserID && e.DeletedAt == nil {
			row, _ := s.GetReflectionEntryByID(context.Background(), sqlc.GetReflectionEntryByIDParams{ID: e.ID, UserID: e.UserID})
			out = append(out, sqlc.ListReflectionEntriesByUserRow(row))
		}
	}
	return out, nil
}

func TestValidateCreateTemplateAndUniqueKeys(t *testing.T) {
	title, _, prompts, errs := ValidateCreateTemplate(CreateTemplateRequest{
		Title: "Refleksi Mingguan Kuliah",
		Prompts: []PromptItem{
			{Label: "Pelajaran Utama"},
			{Label: "Pelajaran Utama", Placeholder: "Ulang key harus unik"},
		},
	})
	if len(errs) != 0 {
		t.Fatalf("expected no validation errors, got %+v", errs)
	}
	if title != "Refleksi Mingguan Kuliah" {
		t.Fatalf("unexpected title: %s", title)
	}
	if len(prompts) != 2 || prompts[0].Key != "pelajaran_utama" || prompts[1].Key != "pelajaran_utama_2" {
		t.Fatalf("unexpected prompt keys: %+v", prompts)
	}

	_, _, _, emptyErrs := ValidateCreateTemplate(CreateTemplateRequest{
		Title:   "Kosong",
		Prompts: []PromptItem{},
	})
	if len(emptyErrs) == 0 {
		t.Fatalf("expected error when prompts slice is empty")
	}
}

func TestSystemTemplateIsImmutable(t *testing.T) {
	q := newStubQuerier()
	svc := NewService(q)
	userID := uuid.New()
	sysID := uuid.MustParse("00000000-0000-7000-8000-000000000001")

	newTitle := "Ubah SSCC"
	if _, err := svc.UpdateTemplate(context.Background(), userID, sysID, UpdateTemplateRequest{
		Title: Optional[string]{Set: true, Value: &newTitle},
	}); !errors.Is(err, ErrSystemTemplateImmutable) {
		t.Fatalf("expected ErrSystemTemplateImmutable on UpdateTemplate, got %v", err)
	}

	if _, err := svc.ArchiveTemplate(context.Background(), userID, sysID, true); !errors.Is(err, ErrSystemTemplateImmutable) {
		t.Fatalf("expected ErrSystemTemplateImmutable on ArchiveTemplate, got %v", err)
	}

	if err := svc.DeleteTemplate(context.Background(), userID, sysID); !errors.Is(err, ErrSystemTemplateImmutable) {
		t.Fatalf("expected ErrSystemTemplateImmutable on DeleteTemplate, got %v", err)
	}
}

func TestCreateAndPartialAutoSaveReflectionEntry(t *testing.T) {
	q := newStubQuerier()
	svc := NewService(q)
	userID := uuid.New()
	sysID := uuid.MustParse("00000000-0000-7000-8000-000000000001")

	created, err := svc.CreateEntry(context.Background(), userID, CreateEntryRequest{
		TemplateID: &sysID,
		Title:      "Tinjauan Pekan 1",
		EntryDate:  "2026-12-29",
	})
	if err != nil {
		t.Fatalf("CreateEntry failed: %v", err)
	}
	if created.PeriodType != "freeform" || !created.IsDraft {
		t.Fatalf("unexpected defaults: period=%s draft=%v", created.PeriodType, created.IsDraft)
	}

	var patchReq UpdateEntryRequest
	rawPatch := []byte(`{"responses":{"start":"Menulis 15 menit setiap pagi"},"is_draft":false}`)
	if err := json.Unmarshal(rawPatch, &patchReq); err != nil {
		t.Fatalf("unmarshal patch failed: %v", err)
	}

	updated, err := svc.UpdateEntry(context.Background(), userID, created.ID, patchReq)
	if err != nil {
		t.Fatalf("UpdateEntry failed: %v", err)
	}
	if updated.Title != "Tinjauan Pekan 1" || updated.EntryDate != "2026-12-29" {
		t.Fatalf("partial patch unexpectedly altered omitted fields: %+v", updated)
	}
	if updated.IsDraft {
		t.Fatalf("expected is_draft=false after patch")
	}
	if updated.Responses["start"] != "Menulis 15 menit setiap pagi" {
		t.Fatalf("expected saved response, got %+v", updated.Responses)
	}
}

type stubAuthQuerier struct {
	sqlc.Querier
	userID uuid.UUID
}

func (a *stubAuthQuerier) GetActiveSessionByTokenHash(_ context.Context, _ string) (sqlc.UserSession, error) {
	return sqlc.UserSession{
		ID:        uuid.New(),
		UserID:    a.userID,
		ExpiresAt: time.Now().UTC().Add(time.Hour),
	}, nil
}

func authWrap(userID uuid.UUID, next http.Handler) http.Handler {
	return middleware.NewAuth(&stubAuthQuerier{userID: userID}, false).RequireAuth(next)
}

func TestHandlerReturns403WhenDeletingSystemTemplate(t *testing.T) {
	q := newStubQuerier()
	svc := NewService(q)
	h := NewHandler(svc)
	userID := uuid.New()
	sysID := "00000000-0000-7000-8000-000000000001"

	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler { return authWrap(userID, next) })
	r.Delete("/api/v1/reflection-templates/{id}", h.DeleteTemplate)

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/reflection-templates/"+sysID, nil)
	req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "test-session-token"})
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusForbidden {
		t.Fatalf("expected 403 Forbidden, got %d (%s)", rr.Code, rr.Body.String())
	}
}

func TestListEntriesRejectsInvalidDateRange(t *testing.T) {
	q := newStubQuerier()
	svc := NewService(q)
	_, _, err := svc.ListEntries(context.Background(), uuid.New(), ListEntriesFilter{
		StartDate: "2026-12-30",
		EndDate:   "2026-12-01",
	})
	var valErr *ValidationError
	if !errors.As(err, &valErr) {
		t.Fatalf("expected ValidationError for reversed date range, got %v", err)
	}
}

func TestCreateEntryRejectsOtherUsersTemplate(t *testing.T) {
	q := newStubQuerier()
	otherUser := uuid.New()
	otherTplID := uuid.New()
	q.templates[otherTplID] = sqlc.ReflectionTemplate{
		ID:      otherTplID,
		UserID:  uuid.NullUUID{UUID: otherUser, Valid: true},
		Title:   "Template Orang Lain",
		Prompts: []byte(`[{"key":"a","label":"A","placeholder":""}]`),
	}
	svc := NewService(q)

	_, err := svc.CreateEntry(context.Background(), uuid.New(), CreateEntryRequest{
		TemplateID: &otherTplID,
		Title:      "Mencoba akses template lain",
		EntryDate:  pgtype.Date{Time: time.Now(), Valid: true}.Time.Format("2006-01-02"),
	})
	var valErr *ValidationError
	if !errors.As(err, &valErr) {
		t.Fatalf("expected ValidationError when referencing another user's template, got %v", err)
	}
}

func TestHandlerCreateTemplateValidationErrorEnvelope(t *testing.T) {
	q := newStubQuerier()
	h := NewHandler(NewService(q))
	userID := uuid.New()
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler { return authWrap(userID, next) })
	r.Post("/api/v1/reflection-templates", h.CreateTemplate)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/reflection-templates", bytes.NewBufferString(`{"title":"","prompts":[]}`))
	req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "test-session-token"})
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 Unprocessable Entity, got %d", rr.Code)
	}
}

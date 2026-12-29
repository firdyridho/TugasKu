package notes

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
)

type stubNotesQuerier struct {
	sqlc.Querier
	categories map[uuid.UUID]sqlc.Category
	notes      map[uuid.UUID]sqlc.PersonalNote
}

func newStubNotesQuerier() *stubNotesQuerier {
	return &stubNotesQuerier{
		categories: map[uuid.UUID]sqlc.Category{},
		notes:      map[uuid.UUID]sqlc.PersonalNote{},
	}
}

func (s *stubNotesQuerier) GetCategoryByID(_ context.Context, arg sqlc.GetCategoryByIDParams) (sqlc.Category, error) {
	c, ok := s.categories[arg.ID]
	if !ok || c.UserID != arg.UserID || c.DeletedAt != nil {
		return sqlc.Category{}, pgx.ErrNoRows
	}
	return c, nil
}

func (s *stubNotesQuerier) CreateNote(_ context.Context, arg sqlc.CreateNoteParams) (sqlc.PersonalNote, error) {
	now := time.Now().UTC()
	n := sqlc.PersonalNote{
		ID:            arg.ID,
		UserID:        arg.UserID,
		CategoryID:    arg.CategoryID,
		Title:         arg.Title,
		ContentBlocks: arg.ContentBlocks,
		IsPinned:      arg.IsPinned,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	s.notes[n.ID] = n
	return n, nil
}

func (s *stubNotesQuerier) GetNoteByID(_ context.Context, arg sqlc.GetNoteByIDParams) (sqlc.GetNoteByIDRow, error) {
	n, ok := s.notes[arg.ID]
	if !ok || n.UserID != arg.UserID || n.DeletedAt != nil {
		return sqlc.GetNoteByIDRow{}, pgx.ErrNoRows
	}
	row := sqlc.GetNoteByIDRow{
		ID:            n.ID,
		UserID:        n.UserID,
		CategoryID:    n.CategoryID,
		Title:         n.Title,
		ContentBlocks: n.ContentBlocks,
		IsPinned:      n.IsPinned,
		ArchivedAt:    n.ArchivedAt,
		CreatedAt:     n.CreatedAt,
		UpdatedAt:     n.UpdatedAt,
		DeletedAt:     n.DeletedAt,
	}
	if n.CategoryID.Valid {
		if c, exists := s.categories[n.CategoryID.UUID]; exists && c.DeletedAt == nil {
			name := c.Name
			hex := c.ColorHex
			row.CategoryName = &name
			row.CategoryColorHex = &hex
		}
	}
	return row, nil
}

func (s *stubNotesQuerier) UpdateNote(_ context.Context, arg sqlc.UpdateNoteParams) (sqlc.PersonalNote, error) {
	n, ok := s.notes[arg.ID]
	if !ok || n.UserID != arg.UserID || n.DeletedAt != nil {
		return sqlc.PersonalNote{}, pgx.ErrNoRows
	}
	n.CategoryID = arg.CategoryID
	n.Title = arg.Title
	n.ContentBlocks = arg.ContentBlocks
	n.IsPinned = arg.IsPinned
	n.UpdatedAt = time.Now().UTC()
	s.notes[arg.ID] = n
	return n, nil
}

func (s *stubNotesQuerier) SoftDeleteNote(_ context.Context, arg sqlc.SoftDeleteNoteParams) (int64, error) {
	n, ok := s.notes[arg.ID]
	if !ok || n.UserID != arg.UserID || n.DeletedAt != nil {
		return 0, nil
	}
	now := time.Now().UTC()
	n.DeletedAt = &now
	s.notes[arg.ID] = n
	return 1, nil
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

func TestNormalizeBlocksAllTypesAndValidation(t *testing.T) {
	lang := "  go  "
	checkedTrue := true
	blocks, errs := NormalizeBlocks([]NoteBlock{
		{ID: "", Type: "heading", Content: "Ringkasan Kuliah"},
		{ID: "b2", Type: "paragraph", Content: "Catatan materi sistem operasi."},
		{ID: "b3", Type: "bullet_list", Content: "Scheduler"},
		{ID: "b4", Type: "numbered_list", Content: "Langkah pertama"},
		{ID: "b5", Type: "checklist", Content: "Review slide", Checked: &checkedTrue},
		{ID: "b6", Type: "quote", Content: "Consistency over intensity"},
		{ID: "b7", Type: "code", Content: "fmt.Println(\"hello\")", Language: &lang},
		{ID: "b8", Type: "divider", Content: "should be stripped"},
	})
	if len(errs) != 0 {
		t.Fatalf("expected 0 errors for all 8 valid block types, got %+v", errs)
	}
	if len(blocks) != 8 {
		t.Fatalf("expected 8 blocks, got %d", len(blocks))
	}
	if blocks[0].ID == "" {
		t.Fatalf("expected empty block ID to be auto-filled")
	}
	if blocks[4].Checked == nil || !*blocks[4].Checked {
		t.Fatalf("expected checklist checked=true")
	}
	if blocks[6].Language == nil || *blocks[6].Language != "go" {
		t.Fatalf("expected trimmed code language 'go', got %v", blocks[6].Language)
	}
	if blocks[7].Content != "" {
		t.Fatalf("expected divider content cleared, got %q", blocks[7].Content)
	}

	_, badErrs := NormalizeBlocks([]NoteBlock{
		{ID: "x", Type: "unsupported_widget", Content: "oops"},
	})
	if len(badErrs) == 0 {
		t.Fatalf("expected validation error for unsupported block type")
	}
}

func TestCreateAndPartialAutoSaveClearCategory(t *testing.T) {
	q := newStubNotesQuerier()
	userID := uuid.New()
	catID := uuid.New()
	q.categories[catID] = sqlc.Category{
		ID:       catID,
		UserID:   userID,
		Name:     "Kuliah",
		ColorHex: "#7773A3",
	}

	svc := NewService(q)
	created, err := svc.Create(context.Background(), userID, CreateNoteRequest{
		Title:      "Catatan Algoritma",
		CategoryID: &catID,
		ContentBlocks: []NoteBlock{
			{ID: "blk1", Type: "paragraph", Content: "Divide and conquer."},
		},
		IsPinned: true,
	})
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	if created.CategoryID == nil || *created.CategoryID != catID || !created.IsPinned {
		t.Fatalf("unexpected created note metadata: %+v", created)
	}

	// Partial PATCH clearing category_id to null while keeping title & blocks
	var patchReq UpdateNoteRequest
	raw := []byte(`{"category_id":null,"is_pinned":false}`)
	if err := json.Unmarshal(raw, &patchReq); err != nil {
		t.Fatalf("unmarshal patch failed: %v", err)
	}

	updated, err := svc.Update(context.Background(), userID, created.ID, patchReq)
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	if updated.CategoryID != nil {
		t.Fatalf("expected category_id to be cleared to nil, got %v", updated.CategoryID)
	}
	if updated.IsPinned {
		t.Fatalf("expected is_pinned=false")
	}
	if updated.Title != "Catatan Algoritma" || len(updated.ContentBlocks) != 1 {
		t.Fatalf("partial patch unexpectedly altered omitted fields: %+v", updated)
	}
}

func TestCreateRejectsForeignCategoryAndListValidatesFilters(t *testing.T) {
	q := newStubNotesQuerier()
	foreignCatID := uuid.New()
	q.categories[foreignCatID] = sqlc.Category{
		ID:     foreignCatID,
		UserID: uuid.New(),
		Name:   "Milik Orang Lain",
	}
	svc := NewService(q)

	_, err := svc.Create(context.Background(), uuid.New(), CreateNoteRequest{
		Title:      "Tes Kategori Asing",
		CategoryID: &foreignCatID,
	})
	var valErr *ValidationError
	if !errors.As(err, &valErr) {
		t.Fatalf("expected ValidationError for foreign category, got %v", err)
	}

	if _, _, err := svc.List(context.Background(), uuid.New(), ListNotesFilter{Pinned: "maybe"}); !errors.As(err, &valErr) {
		t.Fatalf("expected ValidationError for invalid pinned filter, got %v", err)
	}
}

func TestHandlerCreateNoteRequiresTitle(t *testing.T) {
	q := newStubNotesQuerier()
	h := NewHandler(NewService(q))
	userID := uuid.New()
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return middleware.NewAuth(&stubAuthQuerier{userID: userID}, false).RequireAuth(next)
	})
	r.Post("/api/v1/notes", h.Create)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/notes", bytes.NewBufferString(`{"title":"   "}`))
	req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "token"})
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 Unprocessable Entity, got %d (%s)", rr.Code, rr.Body.String())
	}
}

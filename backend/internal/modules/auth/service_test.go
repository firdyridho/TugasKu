package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/firdyridho/pleriva/backend/internal/shared/middleware"
)

func TestValidateRegisterInput(t *testing.T) {
	tests := []struct {
		name      string
		req       RegisterRequest
		wantCount int
	}{
		{
			name: "valid payload",
			req: RegisterRequest{
				FullName: "Firdy Ridho",
				Email:    "Firdy@Example.com",
				Password: "Password123!",
			},
			wantCount: 0,
		},
		{
			name: "short password rejected (< 8 chars)",
			req: RegisterRequest{
				FullName: "Firdy Ridho",
				Email:    "firdy@example.com",
				Password: "1234567",
			},
			wantCount: 1,
		},
		{
			name: "missing name and invalid email",
			req: RegisterRequest{
				FullName: "   ",
				Email:    "not-an-email",
				Password: "Password123",
			},
			wantCount: 2,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			errs := ValidateRegisterInput(tc.req)
			if len(errs) != tc.wantCount {
				t.Fatalf("expected %d validation errors, got %d (%+v)", tc.wantCount, len(errs), errs)
			}
		})
	}
}

func TestDoubleSubmitCSRFMiddleware(t *testing.T) {
	csrf := middleware.NewCSRF(false)
	handler := csrf.Protect(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// 1. GET passes without CSRF token
	reqGet := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	recGet := httptest.NewRecorder()
	handler.ServeHTTP(recGet, reqGet)
	if recGet.Code != http.StatusOK {
		t.Fatalf("expected GET 200, got %d", recGet.Code)
	}

	// 2. POST without cookie/header fails with 403
	reqMissing := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil)
	recMissing := httptest.NewRecorder()
	handler.ServeHTTP(recMissing, reqMissing)
	if recMissing.Code != http.StatusForbidden {
		t.Fatalf("expected POST without CSRF 403, got %d", recMissing.Code)
	}

	// 3. POST with matching cookie and header succeeds
	reqValid := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil)
	reqValid.AddCookie(&http.Cookie{Name: middleware.CSRFCookieName, Value: "test-token-123"})
	reqValid.Header.Set(middleware.CSRFHeaderName, "test-token-123")
	recValid := httptest.NewRecorder()
	handler.ServeHTTP(recValid, reqValid)
	if recValid.Code != http.StatusOK {
		t.Fatalf("expected POST with matching CSRF 200, got %d", recValid.Code)
	}
}

func TestDemoLoginDisabled(t *testing.T) {
	svc := NewService(nil, nil, false)
	_, err := svc.DemoLogin(context.Background())
	if !errors.Is(err, ErrDemoDisabled) {
		t.Fatalf("expected ErrDemoDisabled, got %v", err)
	}

	h := NewHandler(svc, false)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/demo", nil)
	rec := httptest.NewRecorder()
	h.DemoLogin(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected HTTP 403 when demo disabled, got %d", rec.Code)
	}

	var body struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode JSON error: %v", err)
	}
	if body.Error.Code != "DEMO_DISABLED" {
		t.Fatalf("expected DEMO_DISABLED code, got %q", body.Error.Code)
	}
}

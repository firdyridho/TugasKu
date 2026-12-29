package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/mail"
	"strings"
	"time"

	"github.com/firdyridho/pleriva/backend/internal/db/sqlc"
	"github.com/firdyridho/pleriva/backend/internal/modules/categories"
	"github.com/firdyridho/pleriva/backend/internal/shared/middleware"
	"github.com/firdyridho/pleriva/backend/internal/shared/response"
	uuidutil "github.com/firdyridho/pleriva/backend/internal/shared/uuid"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

const (
	DefaultSessionTTL  = 24 * time.Hour
	RememberSessionTTL = 30 * 24 * time.Hour
	MinPasswordLength  = 8

	DemoUserEmail    = "demo@pleriva.app"
	DemoUserFullName = "Raka Pratama (Demo)"
)

var (
	ErrValidation         = errors.New("validation error")
	ErrEmailAlreadyExists = errors.New("email already exists")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrUserNotFound       = errors.New("user not found")
	ErrDemoDisabled       = errors.New("demo account is disabled")
)

type ValidationError struct {
	Fields []response.FieldError
}

func (v *ValidationError) Error() string {
	return "validation failed"
}

type SessionResult struct {
	Payload   AuthPayload
	RawToken  string
	ExpiresAt time.Time
	Remember  bool
}

type Service struct {
	pool        *pgxpool.Pool
	queries     *sqlc.Queries
	demoEnabled bool
}

func NewService(pool *pgxpool.Pool, queries *sqlc.Queries, demoEnabled bool) *Service {
	return &Service{
		pool:        pool,
		queries:     queries,
		demoEnabled: demoEnabled,
	}
}

func ValidateRegisterInput(req RegisterRequest) []response.FieldError {
	var errs []response.FieldError
	if strings.TrimSpace(req.FullName) == "" {
		errs = append(errs, response.FieldError{Field: "full_name", Message: "Nama lengkap wajib diisi."})
	}
	email := NormalizeEmail(req.Email)
	if email == "" {
		errs = append(errs, response.FieldError{Field: "email", Message: "Alamat email wajib diisi."})
	} else if _, err := mail.ParseAddress(email); err != nil {
		errs = append(errs, response.FieldError{Field: "email", Message: "Format alamat email tidak valid."})
	}
	if len(req.Password) < MinPasswordLength {
		errs = append(errs, response.FieldError{Field: "password", Message: "Kata sandi minimal 8 karakter."})
	}
	return errs
}

func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func sanitizeOptionalString(v *string) *string {
	if v == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*v)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func generateRawSessionToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func (s *Service) Register(ctx context.Context, req RegisterRequest) (*SessionResult, error) {
	if fieldErrs := ValidateRegisterInput(req); len(fieldErrs) > 0 {
		return nil, &ValidationError{Fields: fieldErrs}
	}

	email := NormalizeEmail(req.Email)
	fullName := strings.TrimSpace(req.FullName)

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	userID, err := uuidutil.NewV7()
	if err != nil {
		return nil, err
	}
	sessionID, err := uuidutil.NewV7()
	if err != nil {
		return nil, err
	}
	rawToken, err := generateRawSessionToken()
	if err != nil {
		return nil, err
	}

	ttl := DefaultSessionTTL
	if req.RememberMe {
		ttl = RememberSessionTTL
	}
	expiresAt := time.Now().UTC().Add(ttl)

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	qtx := s.queries.WithTx(tx)

	user, err := qtx.CreateUser(ctx, sqlc.CreateUserParams{
		ID:           userID,
		FullName:     fullName,
		Email:        email,
		PasswordHash: string(passwordHash),
		StudentID:    sanitizeOptionalString(req.StudentID),
		Major:        sanitizeOptionalString(req.Major),
		CohortYear:   req.CohortYear,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrEmailAlreadyExists
		}
		return nil, err
	}

	prefs, err := qtx.CreateUserPreferences(ctx, sqlc.CreateUserPreferencesParams{
		UserID:            user.ID,
		Timezone:          "Asia/Jakarta",
		Theme:             "system",
		WeekStart:         "monday",
		ShowAcademicSpace: true,
		ShowOrgSpace:      true,
	})
	if err != nil {
		return nil, err
	}

	if err := categories.SeedStarterCategoriesTx(ctx, qtx, user.ID); err != nil {
		return nil, err
	}

	if _, err := qtx.UpsertUserCalendarPreferences(ctx, sqlc.UpsertUserCalendarPreferencesParams{
		UserID:             user.ID,
		DefaultViewMobile:  "month",
		DefaultViewDesktop: "week",
		SavedFilters:       []byte("{}"),
	}); err != nil {
		return nil, err
	}

	_, err = qtx.CreateUserSession(ctx, sqlc.CreateUserSessionParams{
		ID:           sessionID,
		UserID:       user.ID,
		TokenHash:    middleware.HashSessionToken(rawToken),
		IsRememberMe: req.RememberMe,
		ExpiresAt:    expiresAt,
	})
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &SessionResult{
		Payload: AuthPayload{
			User:        ToUserDTO(user),
			Preferences: ToPreferencesDTO(prefs),
		},
		RawToken:  rawToken,
		ExpiresAt: expiresAt,
		Remember:  req.RememberMe,
	}, nil
}

func (s *Service) Login(ctx context.Context, req LoginRequest) (*SessionResult, error) {
	email := NormalizeEmail(req.Email)
	if email == "" || req.Password == "" {
		return nil, &ValidationError{
			Fields: []response.FieldError{
				{Field: "email", Message: "Email dan kata sandi wajib diisi."},
			},
		}
	}

	user, err := s.queries.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	return s.issueSessionForUser(ctx, user, req.RememberMe)
}

// DemoLogin logs into the shared demo student account, provisioning it on first use.
func (s *Service) DemoLogin(ctx context.Context) (*SessionResult, error) {
	if !s.demoEnabled {
		return nil, ErrDemoDisabled
	}

	user, err := s.queries.GetUserByEmail(ctx, DemoUserEmail)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
		user, err = s.provisionDemoUser(ctx)
		if err != nil {
			return nil, err
		}
	}

	return s.issueSessionForUser(ctx, user, false)
}

func (s *Service) provisionDemoUser(ctx context.Context) (sqlc.User, error) {
	randomSecret, err := generateRawSessionToken()
	if err != nil {
		return sqlc.User{}, err
	}
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(randomSecret), bcrypt.DefaultCost)
	if err != nil {
		return sqlc.User{}, err
	}
	userID, err := uuidutil.NewV7()
	if err != nil {
		return sqlc.User{}, err
	}

	studentID := "23051204088"
	major := "Teknik Informatika"
	cohortYear := int16(2023)

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return sqlc.User{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	qtx := s.queries.WithTx(tx)
	user, err := qtx.CreateUser(ctx, sqlc.CreateUserParams{
		ID:           userID,
		FullName:     DemoUserFullName,
		Email:        DemoUserEmail,
		PasswordHash: string(passwordHash),
		StudentID:    &studentID,
		Major:        &major,
		CohortYear:   &cohortYear,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return s.queries.GetUserByEmail(ctx, DemoUserEmail)
		}
		return sqlc.User{}, err
	}

	if _, err := qtx.CreateUserPreferences(ctx, sqlc.CreateUserPreferencesParams{
		UserID:            user.ID,
		Timezone:          "Asia/Jakarta",
		Theme:             "system",
		WeekStart:         "monday",
		ShowAcademicSpace: true,
		ShowOrgSpace:      true,
	}); err != nil {
		return sqlc.User{}, err
	}

	if err := categories.SeedStarterCategoriesTx(ctx, qtx, user.ID); err != nil {
		return sqlc.User{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return sqlc.User{}, err
	}
	return user, nil
}

func (s *Service) issueSessionForUser(ctx context.Context, user sqlc.User, rememberMe bool) (*SessionResult, error) {
	_ = s.queries.DeleteExpiredSessionsByUser(ctx, user.ID)

	sessionID, err := uuidutil.NewV7()
	if err != nil {
		return nil, err
	}
	rawToken, err := generateRawSessionToken()
	if err != nil {
		return nil, err
	}

	ttl := DefaultSessionTTL
	if rememberMe {
		ttl = RememberSessionTTL
	}
	expiresAt := time.Now().UTC().Add(ttl)

	_, err = s.queries.CreateUserSession(ctx, sqlc.CreateUserSessionParams{
		ID:           sessionID,
		UserID:       user.ID,
		TokenHash:    middleware.HashSessionToken(rawToken),
		IsRememberMe: rememberMe,
		ExpiresAt:    expiresAt,
	})
	if err != nil {
		return nil, err
	}

	prefs, err := s.ensureUserPreferences(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	return &SessionResult{
		Payload: AuthPayload{
			User:        ToUserDTO(user),
			Preferences: ToPreferencesDTO(prefs),
		},
		RawToken:  rawToken,
		ExpiresAt: expiresAt,
		Remember:  rememberMe,
	}, nil
}

func (s *Service) ensureUserPreferences(ctx context.Context, userID uuid.UUID) (sqlc.UserPreference, error) {
	prefs, err := s.queries.GetUserPreferences(ctx, userID)
	if err == nil {
		return prefs, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return sqlc.UserPreference{}, err
	}
	return s.queries.CreateUserPreferences(ctx, sqlc.CreateUserPreferencesParams{
		UserID:            userID,
		Timezone:          "Asia/Jakarta",
		Theme:             "system",
		WeekStart:         "monday",
		ShowAcademicSpace: true,
		ShowOrgSpace:      true,
	})
}

func (s *Service) Logout(ctx context.Context, userID uuid.UUID, tokenHash string) error {
	return s.queries.DeleteSessionByTokenHash(ctx, sqlc.DeleteSessionByTokenHashParams{
		TokenHash: tokenHash,
		UserID:    userID,
	})
}

func (s *Service) Me(ctx context.Context, userID uuid.UUID) (*AuthPayload, error) {
	user, err := s.queries.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	prefs, err := s.ensureUserPreferences(ctx, userID)
	if err != nil {
		return nil, err
	}

	return &AuthPayload{
		User:        ToUserDTO(user),
		Preferences: ToPreferencesDTO(prefs),
	}, nil
}

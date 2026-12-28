package middleware

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"

	"github.com/firdyridho/pleriva/backend/internal/db/sqlc"
	"github.com/firdyridho/pleriva/backend/internal/shared/response"
	"github.com/google/uuid"
)

const SessionCookieName = "pleriva_session"

type contextKey string

const (
	userIDKey    contextKey = "pleriva_user_id"
	tokenHashKey contextKey = "pleriva_token_hash"
)

type Auth struct {
	queries        sqlc.Querier
	cookieSecure   bool
	cookieSameSite http.SameSite
}

func NewAuth(queries sqlc.Querier, cookieSecure bool) *Auth {
	return &Auth{
		queries:        queries,
		cookieSecure:   cookieSecure,
		cookieSameSite: http.SameSiteLaxMode,
	}
}

func NewAuthWithSameSite(queries sqlc.Querier, cookieSecure bool, sameSite http.SameSite) *Auth {
	return &Auth{
		queries:        queries,
		cookieSecure:   cookieSecure,
		cookieSameSite: sameSite,
	}
}

func HashSessionToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func (a *Auth) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(SessionCookieName)
		if err != nil || cookie.Value == "" {
			response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi berakhir atau Anda belum masuk.")
			return
		}

		tokenHash := HashSessionToken(cookie.Value)
		session, err := a.queries.GetActiveSessionByTokenHash(r.Context(), tokenHash)
		if err != nil {
			http.SetCookie(w, &http.Cookie{
				Name:     SessionCookieName,
				Value:    "",
				Path:     "/",
				HttpOnly: true,
				Secure:   a.cookieSecure,
				SameSite: a.cookieSameSite,
				MaxAge:   -1,
			})
			response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi Anda tidak valid atau telah berakhir.")
			return
		}

		ctx := context.WithValue(r.Context(), userIDKey, session.UserID)
		ctx = context.WithValue(ctx, tokenHashKey, tokenHash)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func UserIDFromContext(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(userIDKey).(uuid.UUID)
	return id, ok
}

func TokenHashFromContext(ctx context.Context) (string, bool) {
	h, ok := ctx.Value(tokenHashKey).(string)
	return h, ok
}

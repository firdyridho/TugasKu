package middleware

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"net/http"

	"github.com/firdyridho/pleriva/backend/internal/shared/response"
)

const (
	CSRFCookieName = "pleriva_csrf"
	CSRFHeaderName = "X-CSRF-Token"
)

type CSRF struct {
	CookieSecure   bool
	CookieSameSite http.SameSite
}

func NewCSRF(cookieSecure bool) *CSRF {
	return &CSRF{
		CookieSecure:   cookieSecure,
		CookieSameSite: http.SameSiteLaxMode,
	}
}

func NewCSRFWithSameSite(cookieSecure bool, sameSite http.SameSite) *CSRF {
	return &CSRF{
		CookieSecure:   cookieSecure,
		CookieSameSite: sameSite,
	}
}

// IssueToken handles GET /api/v1/auth/csrf by setting a readable double-submit cookie and returning the token.
func (c *CSRF) IssueToken(w http.ResponseWriter, r *http.Request) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal membuat token CSRF.")
		return
	}
	token := hex.EncodeToString(b)

	http.SetCookie(w, &http.Cookie{
		Name:     CSRFCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: false,
		Secure:   c.CookieSecure,
		SameSite: c.CookieSameSite,
		MaxAge:   86400 * 7,
	})

	response.JSON(w, http.StatusOK, map[string]string{
		"csrf_token": token,
	})
}

// Protect validates the double-submit CSRF token on state-changing HTTP methods.
func (c *CSRF) Protect(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			next.ServeHTTP(w, r)
			return
		}

		cookie, err := r.Cookie(CSRFCookieName)
		if err != nil || cookie.Value == "" {
			response.Error(w, http.StatusForbidden, "CSRF_INVALID", "Token keamanan CSRF tidak ditemukan. Silakan muat ulang halaman.")
			return
		}

		headerToken := r.Header.Get(CSRFHeaderName)
		if headerToken == "" || len(cookie.Value) != len(headerToken) ||
			subtle.ConstantTimeCompare([]byte(cookie.Value), []byte(headerToken)) != 1 {
			response.Error(w, http.StatusForbidden, "CSRF_INVALID", "Token keamanan CSRF tidak valid.")
			return
		}

		next.ServeHTTP(w, r)
	})
}

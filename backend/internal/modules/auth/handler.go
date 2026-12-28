package auth

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/firdyridho/pleriva/backend/internal/shared/middleware"
	"github.com/firdyridho/pleriva/backend/internal/shared/response"
)

type Handler struct {
	service        *Service
	cookieSecure   bool
	cookieSameSite http.SameSite
}

func NewHandler(service *Service, cookieSecure bool) *Handler {
	return &Handler{
		service:        service,
		cookieSecure:   cookieSecure,
		cookieSameSite: http.SameSiteLaxMode,
	}
}

func NewHandlerWithSameSite(service *Service, cookieSecure bool, sameSite http.SameSite) *Handler {
	return &Handler{
		service:        service,
		cookieSecure:   cookieSecure,
		cookieSameSite: sameSite,
	}
}

func (h *Handler) setSessionCookie(w http.ResponseWriter, rawToken string, expiresAt time.Time, remember bool) {
	cookie := &http.Cookie{
		Name:     middleware.SessionCookieName,
		Value:    rawToken,
		Path:     "/",
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: h.cookieSameSite,
	}
	if remember {
		cookie.Expires = expiresAt
		cookie.MaxAge = int(time.Until(expiresAt).Seconds())
	}
	http.SetCookie(w, cookie)
}

func (h *Handler) clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     middleware.SessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: h.cookieSameSite,
		MaxAge:   -1,
	})
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
		return
	}

	res, err := h.service.Register(r.Context(), req)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Mohon periksa kembali data pendaftaran Anda.", valErr.Fields...)
			return
		}
		if errors.Is(err, ErrEmailAlreadyExists) {
			response.Error(w, http.StatusConflict, "EMAIL_EXISTS", "Alamat email ini sudah terdaftar. Silakan masuk.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal mendaftarkan akun.")
		return
	}

	h.setSessionCookie(w, res.RawToken, res.ExpiresAt, res.Remember)
	response.JSON(w, http.StatusCreated, res.Payload)
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Format body permintaan tidak valid.")
		return
	}

	res, err := h.service.Login(r.Context(), req)
	if err != nil {
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Email dan kata sandi wajib diisi.", valErr.Fields...)
			return
		}
		if errors.Is(err, ErrInvalidCredentials) {
			response.Error(w, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Email atau kata sandi tidak sesuai.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memproses login.")
		return
	}

	h.setSessionCookie(w, res.RawToken, res.ExpiresAt, res.Remember)
	response.JSON(w, http.StatusOK, res.Payload)
}

func (h *Handler) DemoLogin(w http.ResponseWriter, r *http.Request) {
	res, err := h.service.DemoLogin(r.Context())
	if err != nil {
		if errors.Is(err, ErrDemoDisabled) {
			response.Error(w, http.StatusForbidden, "DEMO_DISABLED", "Akun demo dinonaktifkan pada lingkungan ini.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal masuk dengan akun demo.")
		return
	}

	h.setSessionCookie(w, res.RawToken, res.ExpiresAt, res.Remember)
	response.JSON(w, http.StatusOK, res.Payload)
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	tokenHash, tokOk := middleware.TokenHashFromContext(r.Context())
	if !ok || !tokOk {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	if err := h.service.Logout(r.Context(), userID, tokenHash); err != nil {
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menutup sesi.")
		return
	}

	h.clearSessionCookie(w)
	response.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Anda belum masuk.")
		return
	}

	payload, err := h.service.Me(r.Context(), userID)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Akun tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memuat data akun.")
		return
	}

	response.JSON(w, http.StatusOK, payload)
}

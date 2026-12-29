package config

import (
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
)

// Config holds all runtime configuration loaded from environment variables.
type Config struct {
	AppEnv             string
	BindAddr           string
	AppPort            string
	FrontendOrigins    []string
	CookieSecure       bool
	CookieSameSite     http.SameSite
	DemoAccountEnabled bool
	DatabaseURL        string
	DBMaxConns         int32
	DBMinConns         int32
	SessionSecret      string
	CSRFSecret         string
	MigrationsDir      string
	UploadDir           string
	MaxUploadSizeMB     int64
	NvidiaAPIKey        string
	NvidiaPrimaryModel  string
	NvidiaFallbackModel string
	RedisAddr           string
	RedisPassword       string
	RedisDB             int
	AsynqEnabled        bool
}

// Load reads environment variables into a validated Config struct.
func Load() (*Config, error) {
	appEnv := getEnv("APP_ENV", "development")
	bindAddr := getEnv("BIND_ADDR", "127.0.0.1")
	appPort := getEnv("PORT", getEnv("APP_PORT", "8080"))
	rawOrigins := getEnv("APP_FRONTEND_ORIGIN", "http://localhost:5173,http://127.0.0.1:5173")
	frontendOrigins := splitCSV(rawOrigins)
	cookieSecure := parseBool(getEnv("APP_COOKIE_SECURE", "false"))
	cookieSameSite := parseSameSite(getEnv("APP_COOKIE_SAMESITE", "lax"))

	demoDefault := "true"
	if appEnv == "production" {
		demoDefault = "false"
	}
	demoAccountEnabled := parseBool(getEnv("DEMO_ACCOUNT_ENABLED", demoDefault))
	migrationsDir := getEnv("MIGRATIONS_DIR", "./migrations")
	uploadDir := getEnv("UPLOAD_DIR", "./storage/uploads")
	maxUploadSizeMB := int64(parseInt32(getEnv("MAX_UPLOAD_SIZE_MB", "25"), 25))
	nvidiaAPIKey := strings.TrimSpace(os.Getenv("NVIDIA_API_KEY"))
	nvidiaPrimaryModel := getEnv("NVIDIA_PRIMARY_MODEL", "meta/llama-3.2-11b-vision-instruct")
	nvidiaFallbackModel := getEnv("NVIDIA_FALLBACK_MODEL", "openai/gpt-oss-20b")
	redisAddr := getEnv("REDIS_ADDR", "127.0.0.1:6379")
	redisPassword := os.Getenv("REDIS_PASSWORD")
	redisDB := parseNonNegativeInt(getEnv("REDIS_DB", "0"), 0)
	asynqEnabled := parseBoolWithDefault(os.Getenv("ASYNQ_ENABLED"), true)

	dbMaxConns := parseInt32(getEnv("DB_MAX_CONNS", "5"), 5)
	dbMinConns := parseInt32(getEnv("DB_MIN_CONNS", "1"), 1)
	if dbMinConns > dbMaxConns {
		dbMinConns = dbMaxConns
	}

	dbURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if dbURL == "" {
		host := strings.TrimSpace(os.Getenv("DB_HOST"))
		port := getEnv("DB_PORT", "5432")
		user := strings.TrimSpace(os.Getenv("DB_USER"))
		pass := os.Getenv("DB_PASSWORD")
		name := strings.TrimSpace(os.Getenv("DB_NAME"))
		sslMode := getEnv("DB_SSLMODE", "disable")

		if host == "" || user == "" || name == "" {
			return nil, fmt.Errorf("missing database configuration: set DATABASE_URL or DB_HOST, DB_USER, DB_NAME")
		}
		dbURL = fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s", user, pass, host, port, name, sslMode)
	}

	sessionSecret := strings.TrimSpace(os.Getenv("SESSION_SECRET"))
	csrfSecret := strings.TrimSpace(os.Getenv("CSRF_SECRET"))

	if appEnv == "production" {
		if len(sessionSecret) < 32 {
			return nil, fmt.Errorf("SESSION_SECRET must be at least 32 characters in production")
		}
		if len(csrfSecret) < 32 {
			return nil, fmt.Errorf("CSRF_SECRET must be at least 32 characters in production")
		}
	}

	return &Config{
		AppEnv:             appEnv,
		BindAddr:           bindAddr,
		AppPort:            appPort,
		FrontendOrigins:    frontendOrigins,
		CookieSecure:       cookieSecure,
		CookieSameSite:     cookieSameSite,
		DemoAccountEnabled: demoAccountEnabled,
		DatabaseURL:        dbURL,
		DBMaxConns:         dbMaxConns,
		DBMinConns:         dbMinConns,
		SessionSecret:      sessionSecret,
		CSRFSecret:         csrfSecret,
		MigrationsDir:      migrationsDir,
		UploadDir:           uploadDir,
		MaxUploadSizeMB:     maxUploadSizeMB,
		NvidiaAPIKey:        nvidiaAPIKey,
		NvidiaPrimaryModel:  nvidiaPrimaryModel,
		NvidiaFallbackModel: nvidiaFallbackModel,
		RedisAddr:           redisAddr,
		RedisPassword:       redisPassword,
		RedisDB:             redisDB,
		AsynqEnabled:        asynqEnabled,
	}, nil
}

func getEnv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func parseBool(v string) bool {
	b, err := strconv.ParseBool(strings.TrimSpace(v))
	if err != nil {
		return false
	}
	return b
}

func parseBoolWithDefault(v string, fallback bool) bool {
	trimmed := strings.TrimSpace(v)
	if trimmed == "" {
		return fallback
	}
	b, err := strconv.ParseBool(trimmed)
	if err != nil {
		return fallback
	}
	return b
}

func parseNonNegativeInt(v string, fallback int) int {
	n, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil || n < 0 {
		return fallback
	}
	return n
}

func parseInt32(v string, fallback int32) int32 {
	n, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil || n <= 0 {
		return fallback
	}
	return int32(n)
}

func parseSameSite(v string) http.SameSite {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "none":
		return http.SameSiteNoneMode
	case "strict":
		return http.SameSiteStrictMode
	default:
		return http.SameSiteLaxMode
	}
}

func splitCSV(v string) []string {
	parts := strings.Split(v, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	if len(out) == 0 {
		return []string{"http://localhost:5173"}
	}
	return out
}

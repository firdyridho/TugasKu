package health

import (
	"context"
	"math"
	"net/http"
	"runtime"
	"time"

	"github.com/firdyridho/pleriva/backend/internal/shared/response"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RedisPinger interface {
	PingRedis(ctx context.Context) (string, int64, error)
}

type Handler struct {
	pool        *pgxpool.Pool
	redisPinger RedisPinger
	startedAt   time.Time
}

func NewHandler(pool *pgxpool.Pool) *Handler {
	return &Handler{
		pool:      pool,
		startedAt: time.Now().UTC(),
	}
}

func (h *Handler) SetRedisPinger(p RedisPinger) {
	h.redisPinger = p
}

func (h *Handler) Check(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	start := time.Now()
	var one int
	err := h.pool.QueryRow(ctx, "SELECT 1").Scan(&one)
	latencyMs := math.Round(float64(time.Since(start).Microseconds())/10.0) / 100.0

	dbConnected := err == nil && one == 1
	status := "ok"
	httpCode := http.StatusOK
	if !dbConnected {
		status = "degraded"
		httpCode = http.StatusServiceUnavailable
	}

	redisStatus := "disabled"
	var redisLatencyMs int64
	if h.redisPinger != nil {
		redisStatus, redisLatencyMs, _ = h.redisPinger.PingRedis(ctx)
	}

	response.JSON(w, httpCode, map[string]any{
		"status": status,
		"database": map[string]any{
			"connected":  dbConnected,
			"latency_ms": latencyMs,
		},
		"redis_status": redisStatus,
		"redis": map[string]any{
			"status":     redisStatus,
			"latency_ms": redisLatencyMs,
		},
		"service":        "pleriva-api",
		"arch":           runtime.GOARCH,
		"version":        "1.0.0",
		"uptime_seconds": int64(time.Since(h.startedAt).Seconds()),
		"timestamp":      time.Now().UTC().Format(time.RFC3339),
	})
}

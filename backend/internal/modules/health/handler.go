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

type Handler struct {
	pool      *pgxpool.Pool
	startedAt time.Time
}

func NewHandler(pool *pgxpool.Pool) *Handler {
	return &Handler{
		pool:      pool,
		startedAt: time.Now().UTC(),
	}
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

	response.JSON(w, httpCode, map[string]any{
		"status": status,
		"database": map[string]any{
			"connected":  dbConnected,
			"latency_ms": latencyMs,
		},
		"service":        "pleriva-api",
		"arch":           runtime.GOARCH,
		"version":        "1.0.0",
		"uptime_seconds": int64(time.Since(h.startedAt).Seconds()),
		"timestamp":      time.Now().UTC().Format(time.RFC3339),
	})
}

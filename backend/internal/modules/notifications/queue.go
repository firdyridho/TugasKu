package notifications

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/hibiken/asynq"
	"github.com/redis/go-redis/v9"
)

const (
	TaskTypeReminderDispatch = "reminder:dispatch"
	ReminderQueueName        = "reminders"
)

// DispatchPayload keeps the Redis payload minimal: only reminder_id.
// Workers re-read fresh state and permissions directly from PostgreSQL before sending.
type DispatchPayload struct {
	ReminderID string `json:"reminder_id"`
}

type QueueManager interface {
	Enabled() bool
	EnqueueDispatch(ctx context.Context, reminderID uuid.UUID, remindAt time.Time) (string, error)
	DeleteScheduledTask(ctx context.Context, taskID string) error
	PingRedis(ctx context.Context) (string, int64, error)
	StartWorker(handler func(context.Context, uuid.UUID) error) error
	Close() error
}

type AsynqManager struct {
	enabled     bool
	redisClient *redis.Client
	client      *asynq.Client
	inspector   *asynq.Inspector
	server      *asynq.Server
	redisOpt    asynq.RedisClientOpt
}

func NewAsynqManager(addr, password string, db int, enabled bool) *AsynqManager {
	if !enabled {
		return &AsynqManager{enabled: false}
	}

	opt := asynq.RedisClientOpt{
		Addr:     addr,
		Password: password,
		DB:       db,
	}
	rc := redis.NewClient(&redis.Options{
		Addr:         addr,
		Password:     password,
		DB:           db,
		DialTimeout:  2 * time.Second,
		ReadTimeout:  2 * time.Second,
		WriteTimeout: 2 * time.Second,
	})

	return &AsynqManager{
		enabled:     true,
		redisClient: rc,
		client:      asynq.NewClient(opt),
		inspector:   asynq.NewInspector(opt),
		redisOpt:    opt,
	}
}

func (m *AsynqManager) Enabled() bool {
	return m != nil && m.enabled
}

func (m *AsynqManager) PingRedis(ctx context.Context) (string, int64, error) {
	if m == nil || !m.enabled || m.redisClient == nil {
		return "disabled", 0, nil
	}
	pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	start := time.Now()
	if err := m.redisClient.Ping(pingCtx).Err(); err != nil {
		return "unreachable", time.Since(start).Milliseconds(), err
	}
	return "ok", time.Since(start).Milliseconds(), nil
}

func (m *AsynqManager) EnqueueDispatch(ctx context.Context, reminderID uuid.UUID, remindAt time.Time) (string, error) {
	if m == nil || !m.enabled || m.client == nil {
		return "", nil
	}

	payload, err := json.Marshal(DispatchPayload{ReminderID: reminderID.String()})
	if err != nil {
		return "", err
	}

	taskID := "rem:" + reminderID.String() + ":" + strconv.FormatInt(time.Now().UnixNano(), 36)
	processAt := remindAt.UTC()
	if processAt.Before(time.Now().UTC().Add(time.Second)) {
		processAt = time.Now().UTC().Add(2 * time.Second)
	}

	task := asynq.NewTask(
		TaskTypeReminderDispatch,
		payload,
		asynq.TaskID(taskID),
		asynq.Queue(ReminderQueueName),
		asynq.MaxRetry(2),
		asynq.Retention(1*time.Hour),
		asynq.ProcessAt(processAt),
	)

	info, err := m.client.EnqueueContext(ctx, task)
	if err != nil {
		return "", err
	}
	return info.ID, nil
}

func (m *AsynqManager) DeleteScheduledTask(_ context.Context, taskID string) error {
	if m == nil || !m.enabled || m.inspector == nil {
		return nil
	}
	trimmed := strings.TrimSpace(taskID)
	if trimmed == "" {
		return nil
	}
	err := m.inspector.DeleteTask(ReminderQueueName, trimmed)
	if err != nil && !errors.Is(err, asynq.ErrTaskNotFound) && !errors.Is(err, asynq.ErrQueueNotFound) {
		return err
	}
	return nil
}

func (m *AsynqManager) StartWorker(handler func(context.Context, uuid.UUID) error) error {
	if m == nil || !m.enabled {
		return nil
	}
	if _, _, err := m.PingRedis(context.Background()); err != nil {
		return fmt.Errorf("redis unreachable: %w", err)
	}

	srv := asynq.NewServer(m.redisOpt, asynq.Config{
		Concurrency: 2,
		Queues: map[string]int{
			ReminderQueueName: 1,
		},
		ShutdownTimeout: 10 * time.Second,
		ErrorHandler: asynq.ErrorHandlerFunc(func(ctx context.Context, task *asynq.Task, err error) {
			log.Printf("[asynq] task %s failed: %v", task.Type(), err)
		}),
	})

	mux := asynq.NewServeMux()
	mux.HandleFunc(TaskTypeReminderDispatch, func(ctx context.Context, t *asynq.Task) error {
		var p DispatchPayload
		if err := json.Unmarshal(t.Payload(), &p); err != nil {
			return fmt.Errorf("invalid payload: %w", err)
		}
		remID, err := uuid.Parse(strings.TrimSpace(p.ReminderID))
		if err != nil {
			return fmt.Errorf("invalid reminder_id: %w", err)
		}
		return handler(ctx, remID)
	})

	if err := srv.Start(mux); err != nil {
		return err
	}
	m.server = srv
	return nil
}

func (m *AsynqManager) Close() error {
	var errs []string
	if m != nil && m.server != nil {
		m.server.Shutdown()
	}
	if m != nil && m.client != nil {
		if err := m.client.Close(); err != nil {
			errs = append(errs, err.Error())
		}
	}
	if m != nil && m.redisClient != nil {
		if err := m.redisClient.Close(); err != nil {
			errs = append(errs, err.Error())
		}
	}
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "; "))
	}
	return nil
}

// NoopQueueManager allows tests or local Redis-disabled dev runs to exercise DB state cleanly.
type NoopQueueManager struct{}

func (n *NoopQueueManager) Enabled() bool { return false }
func (n *NoopQueueManager) EnqueueDispatch(_ context.Context, _ uuid.UUID, _ time.Time) (string, error) {
	return "", nil
}
func (n *NoopQueueManager) DeleteScheduledTask(_ context.Context, _ string) error { return nil }
func (n *NoopQueueManager) PingRedis(_ context.Context) (string, int64, error) {
	return "disabled", 0, nil
}
func (n *NoopQueueManager) StartWorker(_ func(context.Context, uuid.UUID) error) error { return nil }
func (n *NoopQueueManager) Close() error                                               { return nil }

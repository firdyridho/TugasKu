-- +goose Up
-- +goose StatementBegin
CREATE TABLE reminders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    task_id UUID NULL REFERENCES tasks(id) ON DELETE CASCADE,
    exam_id UUID NULL REFERENCES course_exams(id) ON DELETE CASCADE,
    org_agenda_id UUID NULL REFERENCES org_agendas(id) ON DELETE CASCADE,
    personal_event_id UUID NULL REFERENCES personal_events(id) ON DELETE CASCADE,
    title VARCHAR(255) NOT NULL,
    message TEXT NULL,
    remind_at TIMESTAMPTZ NOT NULL,
    offset_minutes INT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'scheduled' CHECK (status IN ('scheduled', 'sent', 'cancelled', 'failed')),
    asynq_task_id VARCHAR(120) NULL,
    sent_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL,
    CONSTRAINT chk_reminders_single_target CHECK (
        ((task_id IS NOT NULL)::int +
         (exam_id IS NOT NULL)::int +
         (org_agenda_id IS NOT NULL)::int +
         (personal_event_id IS NOT NULL)::int) = 1
    )
);

CREATE INDEX idx_reminders_user_status_remind_at
    ON reminders(user_id, status, remind_at)
    WHERE deleted_at IS NULL;

CREATE INDEX idx_reminders_task_scheduled
    ON reminders(task_id)
    WHERE task_id IS NOT NULL AND deleted_at IS NULL AND status = 'scheduled';

CREATE INDEX idx_reminders_exam_scheduled
    ON reminders(exam_id)
    WHERE exam_id IS NOT NULL AND deleted_at IS NULL AND status = 'scheduled';

CREATE INDEX idx_reminders_org_agenda_scheduled
    ON reminders(org_agenda_id)
    WHERE org_agenda_id IS NOT NULL AND deleted_at IS NULL AND status = 'scheduled';

CREATE INDEX idx_reminders_personal_event_scheduled
    ON reminders(personal_event_id)
    WHERE personal_event_id IS NOT NULL AND deleted_at IS NULL AND status = 'scheduled';

CREATE TABLE notifications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    reminder_id UUID NULL REFERENCES reminders(id) ON DELETE SET NULL,
    source_type VARCHAR(30) NOT NULL CHECK (source_type IN ('task', 'exam', 'org_agenda', 'personal_event', 'system')),
    source_id UUID NULL,
    title VARCHAR(255) NOT NULL,
    body TEXT NOT NULL,
    action_url VARCHAR(255) NULL,
    is_read BOOLEAN NOT NULL DEFAULT FALSE,
    read_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL
);

CREATE UNIQUE INDEX uq_notifications_reminder_idempotency
    ON notifications(reminder_id)
    WHERE reminder_id IS NOT NULL AND deleted_at IS NULL;

CREATE INDEX idx_notifications_user_unread_created
    ON notifications(user_id, is_read, created_at DESC)
    WHERE deleted_at IS NULL;

CREATE TABLE user_reminder_preferences (
    user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    in_app_enabled BOOLEAN NOT NULL DEFAULT TRUE,
    default_offset_minutes INT NOT NULL DEFAULT 30 CHECK (default_offset_minutes BETWEEN 0 AND 10080),
    remind_tasks BOOLEAN NOT NULL DEFAULT TRUE,
    remind_exams BOOLEAN NOT NULL DEFAULT TRUE,
    remind_org_agendas BOOLEAN NOT NULL DEFAULT TRUE,
    remind_personal_events BOOLEAN NOT NULL DEFAULT TRUE,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS user_reminder_preferences;
DROP INDEX IF EXISTS idx_notifications_user_unread_created;
DROP INDEX IF EXISTS uq_notifications_reminder_idempotency;
DROP TABLE IF EXISTS notifications;
DROP INDEX IF EXISTS idx_reminders_personal_event_scheduled;
DROP INDEX IF EXISTS idx_reminders_org_agenda_scheduled;
DROP INDEX IF EXISTS idx_reminders_exam_scheduled;
DROP INDEX IF EXISTS idx_reminders_task_scheduled;
DROP INDEX IF EXISTS idx_reminders_user_status_remind_at;
DROP TABLE IF EXISTS reminders;
-- +goose StatementEnd

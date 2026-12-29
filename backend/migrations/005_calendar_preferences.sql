-- +goose Up
-- +goose StatementBegin
CREATE TABLE personal_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    category_id UUID REFERENCES categories(id) ON DELETE SET NULL,
    title VARCHAR(200) NOT NULL,
    description TEXT,
    location VARCHAR(200),
    is_all_day BOOLEAN NOT NULL DEFAULT FALSE,
    event_date DATE,
    start_at TIMESTAMPTZ,
    end_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    CHECK (
        (is_all_day = TRUE AND event_date IS NOT NULL AND start_at IS NULL AND end_at IS NULL)
        OR
        (is_all_day = FALSE AND start_at IS NOT NULL AND end_at IS NOT NULL AND end_at > start_at)
    )
);

CREATE INDEX idx_personal_events_user_date
    ON personal_events (user_id, event_date)
    WHERE deleted_at IS NULL;

CREATE INDEX idx_personal_events_user_window
    ON personal_events (user_id, start_at, end_at)
    WHERE deleted_at IS NULL;

CREATE TABLE user_calendar_preferences (
    user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    default_view_mobile VARCHAR(10) NOT NULL DEFAULT 'month' CHECK (default_view_mobile IN ('day', 'week', 'month')),
    default_view_desktop VARCHAR(10) NOT NULL DEFAULT 'week' CHECK (default_view_desktop IN ('day', 'week', 'month')),
    saved_filters JSONB NOT NULL DEFAULT '{}'::jsonb,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Seed default calendar preferences for existing users safely
INSERT INTO user_calendar_preferences (user_id)
SELECT id FROM users WHERE deleted_at IS NULL
ON CONFLICT (user_id) DO NOTHING;

-- Composite calendar indexes across existing modules
CREATE INDEX IF NOT EXISTS idx_tasks_user_due_date
    ON tasks (user_id, due_date)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_task_work_sessions_user_window
    ON task_work_sessions (user_id, start_at, end_at);

CREATE INDEX IF NOT EXISTS idx_org_agendas_user_date
    ON org_agendas (user_id, agenda_date)
    WHERE deleted_at IS NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_org_agendas_user_date;
DROP TABLE IF EXISTS user_calendar_preferences;
DROP TABLE IF EXISTS personal_events;
-- +goose StatementEnd

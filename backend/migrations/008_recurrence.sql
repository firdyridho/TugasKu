-- +goose Up
-- +goose StatementBegin
CREATE TABLE recurrence_rules (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    task_id UUID NULL REFERENCES tasks(id) ON DELETE CASCADE,
    personal_event_id UUID NULL REFERENCES personal_events(id) ON DELETE CASCADE,
    frequency VARCHAR(20) NOT NULL CHECK (frequency IN ('daily', 'weekly', 'monthly')),
    interval_count INT NOT NULL DEFAULT 1 CHECK (interval_count >= 1 AND interval_count <= 365),
    weekdays JSONB NOT NULL DEFAULT '[]'::jsonb,
    day_of_month SMALLINT NULL CHECK (day_of_month BETWEEN 1 AND 31),
    end_type VARCHAR(20) NOT NULL DEFAULT 'never' CHECK (end_type IN ('never', 'until_date', 'count')),
    until_date DATE NULL,
    max_occurrences INT NULL CHECK (max_occurrences >= 1),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL,
    CONSTRAINT chk_recurrence_rules_target CHECK (
        (task_id IS NOT NULL AND personal_event_id IS NULL) OR
        (task_id IS NULL AND personal_event_id IS NOT NULL)
    ),
    CONSTRAINT chk_recurrence_rules_end CHECK (
        (end_type = 'never' AND until_date IS NULL AND max_occurrences IS NULL) OR
        (end_type = 'until_date' AND until_date IS NOT NULL AND max_occurrences IS NULL) OR
        (end_type = 'count' AND max_occurrences IS NOT NULL AND until_date IS NULL)
    )
);

CREATE UNIQUE INDEX idx_recurrence_rules_task_unique
    ON recurrence_rules (task_id)
    WHERE task_id IS NOT NULL AND deleted_at IS NULL;

CREATE UNIQUE INDEX idx_recurrence_rules_event_unique
    ON recurrence_rules (personal_event_id)
    WHERE personal_event_id IS NOT NULL AND deleted_at IS NULL;

CREATE INDEX idx_recurrence_rules_user_task
    ON recurrence_rules (user_id, task_id)
    WHERE deleted_at IS NULL;

CREATE INDEX idx_recurrence_rules_user_event
    ON recurrence_rules (user_id, personal_event_id)
    WHERE deleted_at IS NULL;

CREATE TABLE recurrence_exceptions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    rule_id UUID NOT NULL REFERENCES recurrence_rules(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    occurrence_date DATE NOT NULL,
    exception_type VARCHAR(20) NOT NULL CHECK (exception_type IN ('skipped', 'modified', 'completed')),
    override_title VARCHAR(255) NULL,
    override_date DATE NULL,
    override_start_at TIMESTAMPTZ NULL,
    override_end_at TIMESTAMPTZ NULL,
    override_status VARCHAR(20) NULL CHECK (override_status IN ('todo', 'in_progress', 'completed', 'cancelled')),
    notes TEXT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_recurrence_exceptions_rule_date UNIQUE (rule_id, occurrence_date),
    CONSTRAINT chk_recurrence_exceptions_time CHECK (
        override_start_at IS NULL OR override_end_at IS NULL OR override_end_at > override_start_at
    )
);

CREATE INDEX idx_recurrence_exceptions_user_rule_date
    ON recurrence_exceptions (user_id, rule_id, occurrence_date);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS recurrence_exceptions;
DROP TABLE IF EXISTS recurrence_rules;
-- +goose StatementEnd

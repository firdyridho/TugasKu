-- +goose Up
-- +goose StatementBegin
ALTER TABLE habits
    ADD COLUMN start_time TIME NULL,
    ADD COLUMN end_time TIME NULL,
    ADD CONSTRAINT chk_habits_time_window CHECK (
        (start_time IS NULL AND end_time IS NULL) OR
        (start_time IS NOT NULL AND end_time IS NOT NULL AND end_time > start_time)
    );

ALTER TABLE tasks
    ADD COLUMN start_time TIME NULL,
    ADD COLUMN end_time TIME NULL,
    ADD COLUMN habit_id UUID NULL REFERENCES habits(id) ON DELETE SET NULL,
    ADD CONSTRAINT chk_tasks_time_window CHECK (
        (start_time IS NULL AND end_time IS NULL) OR
        (start_time IS NOT NULL AND end_time IS NOT NULL AND end_time > start_time)
    );

CREATE INDEX idx_tasks_habit_id
    ON tasks (user_id, habit_id)
    WHERE habit_id IS NOT NULL AND deleted_at IS NULL;

CREATE TABLE habit_daily_states (
    habit_id UUID NOT NULL REFERENCES habits(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    state_date DATE NOT NULL,
    status VARCHAR(20) NOT NULL CHECK (status IN ('pending', 'in_progress', 'completed')),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (habit_id, state_date)
);

CREATE INDEX idx_habit_daily_states_user_date
    ON habit_daily_states (user_id, state_date DESC);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_habit_daily_states_user_date;
DROP TABLE IF EXISTS habit_daily_states;
DROP INDEX IF EXISTS idx_tasks_habit_id;
ALTER TABLE tasks
    DROP CONSTRAINT IF EXISTS chk_tasks_time_window,
    DROP COLUMN IF EXISTS habit_id,
    DROP COLUMN IF EXISTS end_time,
    DROP COLUMN IF EXISTS start_time;
ALTER TABLE habits
    DROP CONSTRAINT IF EXISTS chk_habits_time_window,
    DROP COLUMN IF EXISTS end_time,
    DROP COLUMN IF EXISTS start_time;
-- +goose StatementEnd

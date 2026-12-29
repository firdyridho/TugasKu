-- +goose Up
-- +goose StatementBegin
CREATE TABLE habits (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    category_id UUID REFERENCES categories(id) ON DELETE SET NULL,
    title VARCHAR(200) NOT NULL,
    habit_type VARCHAR(20) NOT NULL CHECK (habit_type IN ('binary', 'measurable')),
    schedule_type VARCHAR(20) NOT NULL CHECK (schedule_type IN ('daily', 'selected_days', 'weekly_quota')),
    target_value NUMERIC(10, 2) CHECK (target_value IS NULL OR target_value > 0),
    unit VARCHAR(40),
    weekly_quota INT CHECK (weekly_quota IS NULL OR (weekly_quota BETWEEN 1 AND 7)),
    notes TEXT,
    archived_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX idx_habits_user_id ON habits (user_id, created_at DESC) WHERE deleted_at IS NULL;

CREATE TABLE habit_schedule_days (
    habit_id UUID NOT NULL REFERENCES habits(id) ON DELETE CASCADE,
    day_of_week VARCHAR(10) NOT NULL CHECK (day_of_week IN ('monday', 'tuesday', 'wednesday', 'thursday', 'friday', 'saturday', 'sunday')),
    is_rest_day BOOLEAN NOT NULL DEFAULT FALSE,
    PRIMARY KEY (habit_id, day_of_week)
);

CREATE TABLE habit_schedule_exceptions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    habit_id UUID NOT NULL REFERENCES habits(id) ON DELETE CASCADE,
    exception_date DATE NOT NULL,
    exception_type VARCHAR(20) NOT NULL CHECK (exception_type IN ('rest_day', 'skip_day')),
    notes TEXT,
    UNIQUE (habit_id, exception_date)
);

CREATE INDEX idx_habit_exceptions_habit_date ON habit_schedule_exceptions (habit_id, exception_date DESC);

CREATE TABLE habit_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    habit_id UUID NOT NULL REFERENCES habits(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    log_date DATE NOT NULL,
    value NUMERIC(10, 2) NOT NULL DEFAULT 1 CHECK (value > 0),
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_habit_logs_habit_date ON habit_logs (habit_id, log_date DESC);
CREATE INDEX idx_habit_logs_user_date ON habit_logs (user_id, log_date DESC);

CREATE TABLE weekly_routines (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    category_id UUID REFERENCES categories(id) ON DELETE SET NULL,
    title VARCHAR(200) NOT NULL,
    description TEXT,
    day_of_week VARCHAR(10) NOT NULL CHECK (day_of_week IN ('monday', 'tuesday', 'wednesday', 'thursday', 'friday', 'saturday', 'sunday')),
    start_time TIME NOT NULL,
    end_time TIME NOT NULL,
    location VARCHAR(200),
    routine_type VARCHAR(20) NOT NULL DEFAULT 'personal' CHECK (routine_type IN ('personal', 'activity', 'other')),
    color_hex VARCHAR(7) NOT NULL DEFAULT '#5B2633',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    CHECK (end_time > start_time)
);

CREATE INDEX idx_weekly_routines_user_id ON weekly_routines (user_id, day_of_week, start_time) WHERE deleted_at IS NULL;

CREATE TABLE goals (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    parent_goal_id UUID REFERENCES goals(id) ON DELETE SET NULL,
    category_id UUID REFERENCES categories(id) ON DELETE SET NULL,
    title VARCHAR(200) NOT NULL,
    description TEXT,
    goal_type VARCHAR(20) NOT NULL DEFAULT 'custom' CHECK (goal_type IN ('yearly', 'semester', 'monthly', 'weekly', 'custom')),
    start_date DATE,
    target_date DATE,
    status VARCHAR(20) NOT NULL DEFAULT 'not_started' CHECK (status IN ('not_started', 'in_progress', 'completed', 'on_hold', 'cancelled')),
    progress_mode VARCHAR(20) NOT NULL DEFAULT 'milestone' CHECK (progress_mode IN ('milestone', 'numeric', 'manual')),
    current_value NUMERIC(12, 2) NOT NULL DEFAULT 0,
    target_value NUMERIC(12, 2),
    manual_progress SMALLINT NOT NULL DEFAULT 0 CHECK (manual_progress BETWEEN 0 AND 100),
    archived_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX idx_goals_user_id ON goals (user_id, created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX idx_goals_parent_id ON goals (parent_goal_id) WHERE deleted_at IS NULL;

CREATE TABLE goal_milestones (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    goal_id UUID NOT NULL REFERENCES goals(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title VARCHAR(200) NOT NULL,
    target_date DATE,
    status VARCHAR(20) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'completed', 'cancelled', 'archived')),
    position INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_goal_milestones_goal_id ON goal_milestones (goal_id, position ASC);

CREATE TABLE monthly_plans (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    year SMALLINT NOT NULL CHECK (year BETWEEN 2000 AND 2100),
    month SMALLINT NOT NULL CHECK (month BETWEEN 1 AND 12),
    main_focus TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX idx_monthly_plans_unique ON monthly_plans (user_id, year, month) WHERE deleted_at IS NULL;

CREATE TABLE monthly_plan_sections (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    monthly_plan_id UUID NOT NULL REFERENCES monthly_plans(id) ON DELETE CASCADE,
    title VARCHAR(120) NOT NULL,
    position INT NOT NULL DEFAULT 0
);

CREATE INDEX idx_monthly_plan_sections_plan_id ON monthly_plan_sections (monthly_plan_id, position ASC);

CREATE TABLE monthly_goals (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    monthly_plan_id UUID NOT NULL REFERENCES monthly_plans(id) ON DELETE CASCADE,
    section_id UUID REFERENCES monthly_plan_sections(id) ON DELETE SET NULL,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    global_goal_id UUID REFERENCES goals(id) ON DELETE SET NULL,
    origin_monthly_goal_id UUID REFERENCES monthly_goals(id) ON DELETE SET NULL,
    title VARCHAR(200) NOT NULL,
    notes TEXT,
    target_date DATE,
    status VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'completed', 'archived', 'cancelled')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX idx_monthly_goals_plan_id ON monthly_goals (monthly_plan_id, created_at ASC) WHERE deleted_at IS NULL;

CREATE TABLE monthly_checklist_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    monthly_goal_id UUID NOT NULL REFERENCES monthly_goals(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    linked_task_id UUID REFERENCES tasks(id) ON DELETE SET NULL,
    title VARCHAR(255) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'in_progress', 'completed', 'cancelled', 'archived')),
    unlinked_reason VARCHAR(40),
    position INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_monthly_checklists_goal_id ON monthly_checklist_items (monthly_goal_id, position ASC);
CREATE INDEX idx_monthly_checklists_task_id ON monthly_checklist_items (linked_task_id) WHERE linked_task_id IS NOT NULL;

ALTER TABLE tasks
    ADD CONSTRAINT fk_tasks_goal_id FOREIGN KEY (goal_id) REFERENCES goals(id) ON DELETE SET NULL,
    ADD CONSTRAINT fk_tasks_milestone_id FOREIGN KEY (milestone_id) REFERENCES goal_milestones(id) ON DELETE SET NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE tasks
    DROP CONSTRAINT IF EXISTS fk_tasks_milestone_id,
    DROP CONSTRAINT IF EXISTS fk_tasks_goal_id;

DROP TABLE IF EXISTS monthly_checklist_items;
DROP TABLE IF EXISTS monthly_goals;
DROP TABLE IF EXISTS monthly_plan_sections;
DROP TABLE IF EXISTS monthly_plans;
DROP TABLE IF EXISTS goal_milestones;
DROP TABLE IF EXISTS goals;
DROP TABLE IF EXISTS weekly_routines;
DROP TABLE IF EXISTS habit_logs;
DROP TABLE IF EXISTS habit_schedule_exceptions;
DROP TABLE IF EXISTS habit_schedule_days;
DROP TABLE IF EXISTS habits;
-- +goose StatementEnd

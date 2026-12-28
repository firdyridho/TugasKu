-- +goose Up
-- +goose StatementBegin
CREATE TABLE categories (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name VARCHAR(80) NOT NULL,
    slug VARCHAR(80),
    color_hex VARCHAR(7) NOT NULL,
    is_default BOOLEAN NOT NULL DEFAULT FALSE,
    archived_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX idx_categories_user_name_active
    ON categories (user_id, LOWER(name))
    WHERE deleted_at IS NULL;

CREATE INDEX idx_categories_user_id
    ON categories (user_id)
    WHERE deleted_at IS NULL;

CREATE TABLE tasks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    category_id UUID REFERENCES categories(id) ON DELETE SET NULL,
    course_id UUID NULL,
    org_id UUID NULL,
    goal_id UUID NULL,
    milestone_id UUID NULL,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    notes TEXT,
    submission_location VARCHAR(255),
    priority VARCHAR(10) NOT NULL DEFAULT 'medium' CHECK (priority IN ('low', 'medium', 'high')),
    status VARCHAR(20) NOT NULL DEFAULT 'todo' CHECK (status IN ('inbox', 'todo', 'in_progress', 'completed', 'cancelled')),
    due_date DATE,
    due_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    archived_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    CHECK (NOT (course_id IS NOT NULL AND org_id IS NOT NULL)),
    CHECK (NOT (due_date IS NOT NULL AND due_at IS NOT NULL))
);

CREATE INDEX idx_tasks_user_status ON tasks (user_id, status) WHERE deleted_at IS NULL;
CREATE INDEX idx_tasks_user_due_date ON tasks (user_id, due_date) WHERE deleted_at IS NULL;
CREATE INDEX idx_tasks_user_due_at ON tasks (user_id, due_at) WHERE deleted_at IS NULL;
CREATE INDEX idx_tasks_course_id ON tasks (course_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_tasks_org_id ON tasks (org_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_tasks_user_category_id ON tasks (user_id, category_id) WHERE deleted_at IS NULL;

CREATE TABLE task_work_sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    task_id UUID NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    start_at TIMESTAMPTZ NOT NULL,
    end_at TIMESTAMPTZ NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'planned' CHECK (status IN ('planned', 'completed', 'cancelled')),
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (end_at > start_at)
);

CREATE INDEX idx_task_work_sessions_user_window ON task_work_sessions (user_id, start_at, end_at);
CREATE INDEX idx_task_work_sessions_task_id ON task_work_sessions (task_id);

CREATE TABLE task_checklist_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    task_id UUID NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    title VARCHAR(255) NOT NULL,
    is_completed BOOLEAN NOT NULL DEFAULT FALSE,
    position INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_task_checklist_items_task_id ON task_checklist_items (task_id, position);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS task_checklist_items;
DROP TABLE IF EXISTS task_work_sessions;
DROP TABLE IF EXISTS tasks;
DROP TABLE IF EXISTS categories;
-- +goose StatementEnd

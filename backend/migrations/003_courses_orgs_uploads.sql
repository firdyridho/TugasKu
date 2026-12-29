-- +goose Up
-- +goose StatementBegin
CREATE TABLE courses (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title VARCHAR(150) NOT NULL,
    lecturer VARCHAR(120),
    day_of_week VARCHAR(10) NOT NULL CHECK (day_of_week IN ('monday', 'tuesday', 'wednesday', 'thursday', 'friday', 'saturday', 'sunday')),
    start_time TIME NOT NULL,
    end_time TIME NOT NULL,
    room VARCHAR(60),
    class_code VARCHAR(20),
    notes TEXT,
    color_hex VARCHAR(7),
    archived_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    CHECK (end_time > start_time)
);

CREATE INDEX idx_courses_user_id ON courses (user_id, day_of_week, start_time) WHERE deleted_at IS NULL;

CREATE TABLE course_exams (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    course_id UUID NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    exam_type VARCHAR(10) NOT NULL CHECK (exam_type IN ('uts', 'uas')),
    title VARCHAR(150) NOT NULL,
    exam_at TIMESTAMPTZ,
    description TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX idx_course_exams_unique ON course_exams (course_id, exam_type) WHERE deleted_at IS NULL;
CREATE INDEX idx_course_exams_user_id ON course_exams (user_id, exam_at) WHERE deleted_at IS NULL;

CREATE TABLE organisations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name VARCHAR(150) NOT NULL,
    description TEXT,
    org_type VARCHAR(20) NOT NULL DEFAULT 'ukm' CHECK (org_type IN ('ukm', 'ormawa', 'community', 'other')),
    archived_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX idx_organisations_user_id ON organisations (user_id) WHERE deleted_at IS NULL;

CREATE TABLE org_agendas (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id UUID NOT NULL REFERENCES organisations(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title VARCHAR(200) NOT NULL,
    description TEXT,
    agenda_date DATE NOT NULL,
    start_time TIME,
    end_time TIME,
    location VARCHAR(200),
    agenda_type VARCHAR(20) NOT NULL DEFAULT 'event' CHECK (agenda_type IN ('meeting', 'event', 'deadline', 'other')),
    status VARCHAR(20) NOT NULL DEFAULT 'planned' CHECK (status IN ('planned', 'completed')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX idx_org_agendas_user_date ON org_agendas (user_id, agenda_date) WHERE deleted_at IS NULL;
CREATE INDEX idx_org_agendas_org_id ON org_agendas (org_id) WHERE deleted_at IS NULL;

-- uploads MUST be created before org_materials because org_materials.upload_id references uploads(id)
CREATE TABLE uploads (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    course_id UUID REFERENCES courses(id) ON DELETE SET NULL,
    org_id UUID REFERENCES organisations(id) ON DELETE SET NULL,
    task_id UUID REFERENCES tasks(id) ON DELETE SET NULL,
    exam_id UUID REFERENCES course_exams(id) ON DELETE SET NULL,
    upload_type VARCHAR(20) NOT NULL DEFAULT 'material' CHECK (upload_type IN ('material', 'question', 'answer', 'other')),
    title VARCHAR(255) NOT NULL,
    original_filename VARCHAR(255),
    storage_path VARCHAR(255),
    link_url TEXT,
    notes TEXT,
    extra_links JSONB NOT NULL DEFAULT '[]'::jsonb,
    file_size BIGINT NOT NULL DEFAULT 0,
    mime_type VARCHAR(120),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX idx_uploads_user_id ON uploads (user_id, created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX idx_uploads_course_id ON uploads (course_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_uploads_org_id ON uploads (org_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_uploads_task_id ON uploads (task_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_uploads_exam_id ON uploads (exam_id) WHERE deleted_at IS NULL;

CREATE TABLE org_materials (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id UUID NOT NULL REFERENCES organisations(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    task_id UUID REFERENCES tasks(id) ON DELETE SET NULL,
    upload_id UUID REFERENCES uploads(id) ON DELETE SET NULL,
    title VARCHAR(255) NOT NULL,
    material_type VARCHAR(20) NOT NULL DEFAULT 'minutes' CHECK (material_type IN ('minutes', 'material', 'guide', 'document', 'other')),
    material_date DATE,
    content TEXT,
    link_url TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX idx_org_materials_org_id ON org_materials (org_id, created_at DESC) WHERE deleted_at IS NULL;

CREATE TABLE study_questions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    course_id UUID REFERENCES courses(id) ON DELETE CASCADE,
    org_id UUID REFERENCES organisations(id) ON DELETE CASCADE,
    task_id UUID REFERENCES tasks(id) ON DELETE SET NULL,
    exam_id UUID REFERENCES course_exams(id) ON DELETE SET NULL,
    title VARCHAR(255) NOT NULL,
    question_text TEXT,
    question_file_path VARCHAR(255),
    question_file_name VARCHAR(255),
    question_link TEXT,
    answer_text TEXT,
    answer_file_path VARCHAR(255),
    answer_file_name VARCHAR(255),
    answer_link TEXT,
    notes TEXT,
    source_ref VARCHAR(255),
    difficulty VARCHAR(10) NOT NULL DEFAULT 'medium' CHECK (difficulty IN ('easy', 'medium', 'hard')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    CHECK (NOT (course_id IS NOT NULL AND org_id IS NOT NULL))
);

CREATE INDEX idx_study_questions_user_id ON study_questions (user_id, created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX idx_study_questions_course_id ON study_questions (course_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_study_questions_task_id ON study_questions (task_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_study_questions_exam_id ON study_questions (exam_id) WHERE deleted_at IS NULL;

ALTER TABLE tasks
    ADD CONSTRAINT fk_tasks_course_id FOREIGN KEY (course_id) REFERENCES courses(id) ON DELETE CASCADE,
    ADD CONSTRAINT fk_tasks_org_id FOREIGN KEY (org_id) REFERENCES organisations(id) ON DELETE CASCADE;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE tasks
    DROP CONSTRAINT IF EXISTS fk_tasks_org_id,
    DROP CONSTRAINT IF EXISTS fk_tasks_course_id;

DROP TABLE IF EXISTS study_questions;
DROP TABLE IF EXISTS org_materials;
DROP TABLE IF EXISTS uploads;
DROP TABLE IF EXISTS org_agendas;
DROP TABLE IF EXISTS organisations;
DROP TABLE IF EXISTS course_exams;
DROP TABLE IF EXISTS courses;
-- +goose StatementEnd

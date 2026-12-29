-- +goose Up
-- +goose StatementBegin
CREATE TABLE reflection_templates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    title VARCHAR(150) NOT NULL,
    slug VARCHAR(80),
    description TEXT,
    prompts JSONB NOT NULL DEFAULT '[]'::jsonb,
    is_system BOOLEAN NOT NULL DEFAULT FALSE,
    archived_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT chk_reflection_templates_system_user CHECK (
        (is_system = TRUE AND user_id IS NULL) OR
        (is_system = FALSE AND user_id IS NOT NULL)
    )
);

CREATE UNIQUE INDEX idx_reflection_templates_system_slug
    ON reflection_templates (slug)
    WHERE is_system = TRUE AND deleted_at IS NULL;

CREATE INDEX idx_reflection_templates_user
    ON reflection_templates (user_id)
    WHERE deleted_at IS NULL;

INSERT INTO reflection_templates (
    id,
    user_id,
    title,
    slug,
    description,
    prompts,
    is_system
) VALUES (
    '00000000-0000-7000-8000-000000000001',
    NULL,
    'Refleksi SSCC',
    'sscc',
    'Kerangka reflektif sederhana untuk meninjau langkah dengan tenang tanpa menghakimi.',
    '[
        {
            "key": "start",
            "label": "Start",
            "placeholder": "Hal baik apa yang ingin mulai dilakukan?"
        },
        {
            "key": "stop",
            "label": "Stop",
            "placeholder": "Kebiasaan atau hambatan apa yang perlu dikurangi/dihentikan?"
        },
        {
            "key": "continue",
            "label": "Continue",
            "placeholder": "Hal positif apa yang sudah berjalan baik dan layak diteruskan?"
        },
        {
            "key": "change",
            "label": "Change",
            "placeholder": "Penyesuaian kecil apa yang ingin dicoba ke depan?"
        }
    ]'::jsonb,
    TRUE
)
ON CONFLICT (slug) WHERE is_system = TRUE AND deleted_at IS NULL DO NOTHING;

CREATE TABLE reflection_entries (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    template_id UUID REFERENCES reflection_templates(id) ON DELETE SET NULL,
    title VARCHAR(200) NOT NULL,
    entry_date DATE NOT NULL,
    period_type VARCHAR(20) NOT NULL DEFAULT 'freeform' CHECK (period_type IN ('daily', 'weekly', 'monthly', 'freeform')),
    responses JSONB NOT NULL DEFAULT '{}'::jsonb,
    is_draft BOOLEAN NOT NULL DEFAULT TRUE,
    archived_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX idx_reflection_entries_user_date
    ON reflection_entries (user_id, entry_date DESC)
    WHERE deleted_at IS NULL;

CREATE INDEX idx_reflection_entries_template
    ON reflection_entries (template_id)
    WHERE deleted_at IS NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS reflection_entries;
DROP TABLE IF EXISTS reflection_templates;
-- +goose StatementEnd

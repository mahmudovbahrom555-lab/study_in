-- Пара для будущего обучения своей модели: что выдал ИИ (raw_output, версия
-- промпта) и что репетитор в итоге опубликовал (final_snapshot, тот же JSON-формат,
-- что у генератора). edited_count считается из этой пары при публикации.
ALTER TABLE ai_generation_sessions
    ADD COLUMN prompt_version VARCHAR(40),
    ADD COLUMN raw_output     TEXT,
    ADD COLUMN final_snapshot JSONB,
    ADD COLUMN finalized_at   TIMESTAMPTZ;

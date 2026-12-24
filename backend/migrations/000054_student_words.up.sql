-- Мой словарь (docs/design/DICTIONARY.md): слова, которые ученик добавил сам.
CREATE TABLE student_words (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    student_id      UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    word            VARCHAR(100) NOT NULL,
    translation     VARCHAR(200) NOT NULL,
    -- «Похожие» неверные переводы для проверки парами, по одному в строке.
    decoys          TEXT NOT NULL DEFAULT '',
    -- Правильные ответы в разные дни подряд; ошибка обнуляет. 3 — выучено.
    streak          SMALLINT NOT NULL DEFAULT 0,
    last_correct_on DATE,
    learned_at      TIMESTAMPTZ,
    answered_at     TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE UNIQUE INDEX idx_student_words_word ON student_words(student_id, lower(word));
CREATE INDEX idx_student_words_student ON student_words(student_id, created_at DESC);

-- Волна 1 видов вопросов: пропуски в тексте (cloze), порядок слов (order),
-- пары (match). Ограничение из 041 безымянное — Postgres назвал его
-- questions_kind_check.
ALTER TABLE questions DROP CONSTRAINT IF EXISTS questions_kind_check;
ALTER TABLE questions ADD CONSTRAINT questions_kind_check
    CHECK (kind IN ('single', 'multiple', 'text', 'cloze', 'order', 'match'));

-- cloze: номер пропуска, к которому относится допустимый ответ (1, 2, …);
-- match: правая часть пары (левая — body).
ALTER TABLE options ADD COLUMN blank SMALLINT;
ALTER TABLE options ADD COLUMN match_text TEXT;

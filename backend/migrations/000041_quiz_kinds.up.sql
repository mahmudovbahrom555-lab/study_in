-- Виды вопросов: один верный (как было), несколько верных, впишите ответ.
-- Для «впишите ответ» допустимые ответы хранятся вариантами с is_correct.
ALTER TABLE questions ADD COLUMN kind VARCHAR(10) NOT NULL DEFAULT 'single'
    CHECK (kind IN ('single', 'multiple', 'text'));

-- Ответ ученика: option_id — для «один верный»; answer_text — вписанный
-- ответ или id выбранных вариантов через запятую («несколько верных»);
-- is_correct — итог проверки (у старых строк NULL — верность по option_id).
ALTER TABLE student_answers ALTER COLUMN option_id DROP NOT NULL;
ALTER TABLE student_answers ADD COLUMN answer_text TEXT;
ALTER TABLE student_answers ADD COLUMN is_correct BOOLEAN;

-- Результат теста — сразу в журнал оценок (как оценка за ДЗ): лучшая попытка
-- ученика, одна строка на тест и ученика.
ALTER TABLE grades DROP CONSTRAINT IF EXISTS grades_kind_check;
ALTER TABLE grades ADD CONSTRAINT grades_kind_check CHECK (kind IN ('class', 'homework', 'quiz'));
ALTER TABLE grades ADD COLUMN quiz_id UUID REFERENCES quizzes(id) ON DELETE CASCADE;
CREATE UNIQUE INDEX idx_grades_quiz_student ON grades(quiz_id, student_id) WHERE quiz_id IS NOT NULL;

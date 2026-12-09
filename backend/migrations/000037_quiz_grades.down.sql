DELETE FROM grades WHERE kind = 'quiz';
DROP INDEX IF EXISTS idx_grades_quiz_student;
ALTER TABLE grades DROP COLUMN IF EXISTS quiz_id;
ALTER TABLE grades DROP CONSTRAINT IF EXISTS grades_kind_check;
ALTER TABLE grades ADD CONSTRAINT grades_kind_check CHECK (kind IN ('class', 'homework'));

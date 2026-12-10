DELETE FROM student_answers WHERE option_id IS NULL;
ALTER TABLE student_answers DROP COLUMN IF EXISTS is_correct;
ALTER TABLE student_answers DROP COLUMN IF EXISTS answer_text;
ALTER TABLE student_answers ALTER COLUMN option_id SET NOT NULL;
ALTER TABLE questions DROP COLUMN IF EXISTS kind;

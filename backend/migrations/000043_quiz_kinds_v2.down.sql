DELETE FROM questions WHERE kind IN ('cloze', 'order', 'match');
ALTER TABLE options DROP COLUMN IF EXISTS match_text;
ALTER TABLE options DROP COLUMN IF EXISTS blank;
ALTER TABLE questions DROP CONSTRAINT IF EXISTS questions_kind_check;
ALTER TABLE questions ADD CONSTRAINT questions_kind_check
    CHECK (kind IN ('single', 'multiple', 'text'));

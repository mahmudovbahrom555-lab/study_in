DROP TABLE IF EXISTS certificates;
ALTER TABLE courses DROP COLUMN IF EXISTS pass_percent, DROP COLUMN IF EXISTS final_quiz_id;

ALTER TABLE quizzes DROP COLUMN IF EXISTS audio_file_id;
DELETE FROM files WHERE purpose = 'quiz_audio';
ALTER TABLE files DROP CONSTRAINT IF EXISTS files_purpose_check;
ALTER TABLE files ADD CONSTRAINT files_purpose_check CHECK (purpose IN ('submission'));

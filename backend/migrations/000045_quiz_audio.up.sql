-- Аудирование: запись к тесту (часть Listening). Репетитор загружает файл
-- с назначением quiz_audio, тест ссылается на него.
ALTER TABLE files DROP CONSTRAINT IF EXISTS files_purpose_check;
ALTER TABLE files ADD CONSTRAINT files_purpose_check CHECK (purpose IN ('submission', 'quiz_audio'));

ALTER TABLE quizzes ADD COLUMN audio_file_id UUID REFERENCES files(id) ON DELETE SET NULL;

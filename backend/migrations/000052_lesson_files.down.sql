DROP TABLE IF EXISTS lesson_files;
DELETE FROM files WHERE purpose = 'lesson_material';
ALTER TABLE files DROP CONSTRAINT IF EXISTS files_purpose_check;
ALTER TABLE files ADD CONSTRAINT files_purpose_check CHECK (purpose IN ('submission', 'quiz_audio'));

-- Материалы к видео-урокам (docs/design/COURSES.md, этап 3): файлы из общего
-- хранилища (files, назначение lesson_material) прикреплены к уроку.
ALTER TABLE files DROP CONSTRAINT IF EXISTS files_purpose_check;
ALTER TABLE files ADD CONSTRAINT files_purpose_check
    CHECK (purpose IN ('submission', 'quiz_audio', 'lesson_material'));

CREATE TABLE lesson_files (
    lesson_id  UUID NOT NULL REFERENCES course_lessons(id) ON DELETE CASCADE,
    file_id    UUID NOT NULL REFERENCES files(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (lesson_id, file_id)
);

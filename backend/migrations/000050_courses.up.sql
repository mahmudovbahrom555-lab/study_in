-- Курсы с видео (docs/design/COURSES.md): курс группы → модули → уроки.
-- Уроки проходят по порядку; прогресс ученика засчитывает сервер.
CREATE TABLE courses (
    id           UUID PRIMARY KEY,
    group_id     UUID NOT NULL REFERENCES groups(id) ON DELETE CASCADE,
    title        TEXT NOT NULL,
    description  TEXT NOT NULL DEFAULT '',
    published_at TIMESTAMPTZ, -- NULL — черновик, ученики не видят
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_courses_group ON courses(group_id, created_at);

CREATE TABLE course_modules (
    id        UUID PRIMARY KEY,
    course_id UUID NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
    position  INT  NOT NULL,
    title     TEXT NOT NULL
);
CREATE INDEX idx_course_modules_course ON course_modules(course_id, position);

CREATE TABLE course_lessons (
    id           UUID PRIMARY KEY,
    module_id    UUID NOT NULL REFERENCES course_modules(id) ON DELETE CASCADE,
    position     INT  NOT NULL,
    title        TEXT NOT NULL,
    youtube_id   TEXT NOT NULL,
    duration_sec INT  NOT NULL DEFAULT 0 -- узнаём из плеера при первом просмотре
);
CREATE INDEX idx_course_lessons_module ON course_lessons(module_id, position);

CREATE TABLE lesson_progress (
    lesson_id    UUID NOT NULL REFERENCES course_lessons(id) ON DELETE CASCADE,
    student_id   UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    watched_sec  INT  NOT NULL DEFAULT 0, -- досмотрено до (без перемотки вперёд)
    updated_at   TIMESTAMPTZ NOT NULL,
    completed_at TIMESTAMPTZ,
    PRIMARY KEY (lesson_id, student_id)
);

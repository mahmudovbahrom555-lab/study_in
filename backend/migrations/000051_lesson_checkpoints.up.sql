-- Вопросы внутри видео (docs/design/COURSES.md, этап 2): на минуте at_sec видео
-- останавливается; дальше — только с верным ответом.
CREATE TABLE lesson_checkpoints (
    id        UUID PRIMARY KEY,
    lesson_id UUID NOT NULL REFERENCES course_lessons(id) ON DELETE CASCADE,
    at_sec    INT  NOT NULL,
    body      TEXT NOT NULL
);
CREATE INDEX idx_lesson_checkpoints_lesson ON lesson_checkpoints(lesson_id, at_sec);

CREATE TABLE lesson_checkpoint_options (
    id            UUID PRIMARY KEY,
    checkpoint_id UUID NOT NULL REFERENCES lesson_checkpoints(id) ON DELETE CASCADE,
    position      INT  NOT NULL,
    body          TEXT NOT NULL,
    is_correct    BOOLEAN NOT NULL
);
CREATE INDEX idx_lesson_checkpoint_options_cp ON lesson_checkpoint_options(checkpoint_id, position);

-- Ученик ответил верно (неверные попытки не храним: вопрос просто повторяется).
CREATE TABLE lesson_checkpoint_passes (
    checkpoint_id UUID NOT NULL REFERENCES lesson_checkpoints(id) ON DELETE CASCADE,
    student_id    UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    passed_at     TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (checkpoint_id, student_id)
);

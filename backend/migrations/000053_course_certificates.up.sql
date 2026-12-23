-- Итоговый тест и сертификат курса (docs/design/COURSES.md, этап 4).
-- Итоговый тест — обычный тест группы; курс пройден, когда пройдены все уроки
-- и тест сдан не ниже pass_percent.
ALTER TABLE courses
    ADD COLUMN final_quiz_id UUID REFERENCES quizzes(id) ON DELETE SET NULL,
    ADD COLUMN pass_percent  INT NOT NULL DEFAULT 70 CHECK (pass_percent BETWEEN 1 AND 100);

-- Сертификат «теория пройдена». Номер случайный (по порядковому номеру можно
-- было бы перебрать имена всех учеников). Имена и названия — на момент выдачи:
-- переименование курса сертификат не меняет.
CREATE TABLE certificates (
    id           UUID PRIMARY KEY,
    number       TEXT NOT NULL UNIQUE,
    course_id    UUID NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
    student_id   UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    student_name TEXT NOT NULL,
    course_title TEXT NOT NULL,
    group_name   TEXT NOT NULL,
    teacher_name TEXT NOT NULL,
    issued_at    TIMESTAMPTZ NOT NULL,
    UNIQUE (course_id, student_id)
);

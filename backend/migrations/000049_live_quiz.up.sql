-- Живой тест на уроке (docs/design/LIVE-QUIZ.md): игра и ответы — для
-- истории репетитора и «Сохранить в журнал». Ход игры — в памяти сервера.
CREATE TABLE live_sessions (
    id               UUID PRIMARY KEY,
    group_id         UUID NOT NULL REFERENCES groups(id) ON DELETE CASCADE,
    quiz_id          UUID NOT NULL REFERENCES quizzes(id) ON DELETE CASCADE,
    teacher_id       UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    question_seconds INT  NOT NULL,
    show_ranking     BOOLEAN NOT NULL DEFAULT true,
    started_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    ended_at         TIMESTAMPTZ,
    saved_at         TIMESTAMPTZ -- «Сохранить в журнал» нажато
);
CREATE INDEX idx_live_sessions_group ON live_sessions(group_id, started_at DESC);

CREATE TABLE live_answers (
    session_id  UUID NOT NULL REFERENCES live_sessions(id) ON DELETE CASCADE,
    question_id UUID NOT NULL REFERENCES questions(id) ON DELETE CASCADE,
    student_id  UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    answer      TEXT NOT NULL,
    is_correct  BOOLEAN NOT NULL,
    points      INT  NOT NULL,
    answered_ms INT  NOT NULL, -- от начала вопроса
    PRIMARY KEY (session_id, question_id, student_id)
);

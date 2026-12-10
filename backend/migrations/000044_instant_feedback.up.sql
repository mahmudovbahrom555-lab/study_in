-- «Ответ сразу» (как в Duolingo): ученик проверяет каждый вопрос по ходу
-- попытки. Проверенный ответ фиксируется — после подсказки его не изменить.
ALTER TABLE quizzes ADD COLUMN instant_feedback BOOLEAN NOT NULL DEFAULT FALSE;

CREATE TABLE attempt_checks (
    attempt_id  UUID NOT NULL REFERENCES quiz_attempts(id) ON DELETE CASCADE,
    question_id UUID NOT NULL REFERENCES questions(id) ON DELETE CASCADE,
    answer      TEXT NOT NULL,
    checked_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (attempt_id, question_id)
);

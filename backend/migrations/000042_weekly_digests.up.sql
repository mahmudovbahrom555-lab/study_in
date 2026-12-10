-- Итог недели родителю: одна отправка на пару «родитель — ребёнок» в неделю,
-- даже если сервер перезапускался в момент рассылки.
CREATE TABLE weekly_digests (
    parent_id  UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    student_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    week_start DATE NOT NULL,
    sent_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (parent_id, student_id, week_start)
);

-- Расписание группы: дни недели и время уроков (время — по Ташкенту, как
-- живут пользователи). На нём строятся напоминания и «ближайший урок».
CREATE TABLE group_schedule (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    group_id     UUID     NOT NULL REFERENCES groups(id) ON DELETE CASCADE,
    weekday      SMALLINT NOT NULL CHECK (weekday BETWEEN 1 AND 7), -- 1 — понедельник (ISO)
    start_time   TIME     NOT NULL,
    duration_min SMALLINT NOT NULL DEFAULT 60 CHECK (duration_min BETWEEN 15 AND 300),
    UNIQUE (group_id, weekday, start_time)
);
CREATE INDEX idx_group_schedule_weekday ON group_schedule(weekday, start_time);

-- Ссылка на онлайн-урок (Zoom, Google Meet, Telegram) — видят участники группы.
ALTER TABLE groups ADD COLUMN online_url TEXT;

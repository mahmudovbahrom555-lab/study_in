-- Напоминание «урок через час» (идея Асили №4): отправленное отмечаем, чтобы
-- перезапуск сервера или второй экземпляр не прислали его ещё раз.
CREATE TABLE lesson_reminders (
    group_id    UUID NOT NULL REFERENCES groups(id) ON DELETE CASCADE,
    lesson_date DATE NOT NULL,
    start_time  TIME NOT NULL,
    sent_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (group_id, lesson_date, start_time)
);

-- «Опаздываю» / «Не приду» (идея №5): одно сообщение каждого вида в день.
CREATE TABLE lesson_notices (
    group_id    UUID NOT NULL REFERENCES groups(id) ON DELETE CASCADE,
    student_id  UUID NOT NULL REFERENCES users(id)  ON DELETE CASCADE,
    lesson_date DATE NOT NULL,
    kind        VARCHAR(10) NOT NULL CHECK (kind IN ('late', 'absent')),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (group_id, student_id, lesson_date, kind)
);

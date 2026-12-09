-- Абонемент ученика в группе (идеи Асили №2, 3, 8): «купил 8 занятий —
-- осталось 3». Храним только размер пакета и день оплаты; остаток считается
-- по посещаемости с этого дня, поэтому правка журнала сама исправляет остаток.
ALTER TABLE group_members
    ADD COLUMN package_lessons SMALLINT CHECK (package_lessons BETWEEN 1 AND 200),
    ADD COLUMN package_started DATE;
-- Правило группы: пропуск без уважительной причины списывает занятие.
ALTER TABLE groups ADD COLUMN absence_burns BOOLEAN NOT NULL DEFAULT FALSE;

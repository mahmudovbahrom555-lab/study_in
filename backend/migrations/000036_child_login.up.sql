-- Вход ребёнка без своего телефона (решение владельцев 2026-12-08): родитель
-- создаёт аккаунт ребёнку и выдаёт одноразовый код входа на его устройство.
-- Храним только SHA-256 кода; код живёт 10 минут и срабатывает один раз.
CREATE TABLE child_login_codes (
    code_hash  TEXT PRIMARY KEY,
    child_id   UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    parent_id  UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expires_at TIMESTAMPTZ NOT NULL,
    used_at    TIMESTAMPTZ
);
CREATE INDEX idx_child_login_codes_child ON child_login_codes(child_id);

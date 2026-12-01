-- Жалобы пользователей на контент (требование Google Play к приложениям с
-- пользовательским контентом): пост в ленте, группа, пользователь.
-- Причина — из фиксированного списка: свободного текста от детей не берём.
CREATE TABLE complaints (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    reporter_id UUID REFERENCES users(id) ON DELETE SET NULL,
    target_type VARCHAR(10) NOT NULL CHECK (target_type IN ('post', 'group', 'user')),
    target_id   UUID        NOT NULL,
    reason      VARCHAR(10) NOT NULL CHECK (reason IN ('spam', 'abuse', 'adult', 'danger', 'other')),
    status      VARCHAR(10) NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'resolved')),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (reporter_id, target_type, target_id)
);
CREATE INDEX idx_complaints_open ON complaints(created_at) WHERE status = 'open';
CREATE INDEX idx_complaints_reporter ON complaints(reporter_id, created_at);

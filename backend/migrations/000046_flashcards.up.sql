-- Карточки слов (как DuoCards): колода в группе, у каждого ученика своё
-- расписание повторений по каждой карточке.
CREATE TABLE decks (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    group_id   UUID NOT NULL REFERENCES groups(id) ON DELETE CASCADE,
    teacher_id UUID NOT NULL REFERENCES users(id)  ON DELETE CASCADE,
    title      VARCHAR(200) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_decks_group ON decks(group_id, created_at DESC);

CREATE TABLE cards (
    id       UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    deck_id  UUID NOT NULL REFERENCES decks(id) ON DELETE CASCADE,
    front    VARCHAR(300) NOT NULL,
    back     VARCHAR(300) NOT NULL,
    position INT NOT NULL DEFAULT 0
);
CREATE INDEX idx_cards_deck ON cards(deck_id, position);

-- Нет строки — карточка ученику ещё не показывалась (новая).
CREATE TABLE card_reviews (
    card_id       UUID NOT NULL REFERENCES cards(id) ON DELETE CASCADE,
    student_id    UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    ease          REAL NOT NULL DEFAULT 2.5,
    interval_days INT  NOT NULL DEFAULT 0,
    reps          INT  NOT NULL DEFAULT 0,
    lapses        INT  NOT NULL DEFAULT 0,
    due_at        TIMESTAMPTZ NOT NULL,
    reviewed_at   TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (card_id, student_id)
);
CREATE INDEX idx_card_reviews_due ON card_reviews(student_id, due_at);

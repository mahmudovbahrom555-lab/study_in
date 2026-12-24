-- Общая база переводов «Моего словаря»: слово, которое уже переводил ИИ,
-- следующий ученик получает сразу и бесплатно. Строки — по одной в строке.
CREATE TABLE word_translations (
    word         VARCHAR(100) NOT NULL, -- в нижнем регистре
    lang         VARCHAR(5)   NOT NULL, -- ru | uz
    translations TEXT         NOT NULL,
    decoys       TEXT         NOT NULL DEFAULT '',
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    PRIMARY KEY (word, lang)
);

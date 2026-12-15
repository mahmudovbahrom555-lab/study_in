-- Перемешивать вопросы и варианты у каждого ученика (против списывания).
-- По выбору репетитора: в аудировании и пронумерованном Reading порядок важен.
ALTER TABLE quizzes ADD COLUMN shuffle BOOLEAN NOT NULL DEFAULT false;

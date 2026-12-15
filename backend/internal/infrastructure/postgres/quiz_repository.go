package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/features/quizzes"
)

// QuizRepository implements quizzes.Repository.
type QuizRepository struct {
	db *sqlx.DB
}

func NewQuizRepository(db *sqlx.DB) quizzes.Repository {
	return &QuizRepository{db: db}
}

func (r *QuizRepository) CreateQuiz(ctx context.Context, q *domain.Quiz) error {
	_, err := r.db.NamedExecContext(ctx, `
		INSERT INTO quizzes (id, group_id, teacher_id, title, description, time_limit, max_attempts, open_at, close_at, is_published, instant_feedback, shuffle, created_at, updated_at)
		VALUES (:id, :group_id, :teacher_id, :title, :description, :time_limit, :max_attempts, :open_at, :close_at, :is_published, :instant_feedback, :shuffle, :created_at, :updated_at)`, q)
	if err != nil {
		return fmt.Errorf("QuizRepository.CreateQuiz: %w", err)
	}
	return nil
}

func (r *QuizRepository) GetQuizByID(ctx context.Context, id uuid.UUID) (*domain.Quiz, error) {
	var q domain.Quiz
	err := r.db.GetContext(ctx, &q, `SELECT * FROM quizzes WHERE id=$1 AND deleted_at IS NULL`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("QuizRepository.GetQuizByID: %w", err)
	}
	return &q, nil
}

func (r *QuizRepository) ListGroupQuizzes(ctx context.Context, groupID uuid.UUID) ([]*domain.Quiz, error) {
	var qs []*domain.Quiz
	err := r.db.SelectContext(ctx, &qs,
		`SELECT * FROM quizzes WHERE group_id=$1 AND deleted_at IS NULL ORDER BY created_at DESC`, groupID)
	if err != nil {
		return nil, fmt.Errorf("QuizRepository.ListGroupQuizzes: %w", err)
	}
	return qs, nil
}

func (r *QuizRepository) UpdateQuiz(ctx context.Context, q *domain.Quiz) error {
	_, err := r.db.NamedExecContext(ctx, `
		UPDATE quizzes
		SET title=:title, description=:description, time_limit=:time_limit,
		    max_attempts=:max_attempts, open_at=:open_at, close_at=:close_at, updated_at=:updated_at
		WHERE id=:id AND deleted_at IS NULL`, q)
	if err != nil {
		return fmt.Errorf("QuizRepository.UpdateQuiz: %w", err)
	}
	return nil
}

func (r *QuizRepository) SoftDeleteQuiz(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE quizzes SET deleted_at=NOW() WHERE id=$1 AND deleted_at IS NULL`, id)
	if err != nil {
		return fmt.Errorf("QuizRepository.SoftDeleteQuiz: %w", err)
	}
	return nil
}

func (r *QuizRepository) PublishQuiz(ctx context.Context, id uuid.UUID, published bool) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE quizzes SET is_published=$1, updated_at=NOW() WHERE id=$2 AND deleted_at IS NULL`,
		published, id)
	if err != nil {
		return fmt.Errorf("QuizRepository.PublishQuiz: %w", err)
	}
	return nil
}

func (r *QuizRepository) CreateQuestion(ctx context.Context, q *domain.Question) error {
	_, err := r.db.NamedExecContext(ctx, `
		INSERT INTO questions (id, quiz_id, body, explanation, position, points, kind)
		VALUES (:id, :quiz_id, :body, :explanation, :position, :points,
		        COALESCE(NULLIF(:kind, ''), 'single'))`, q)
	if err != nil {
		return fmt.Errorf("QuizRepository.CreateQuestion: %w", err)
	}
	return nil
}

func (r *QuizRepository) GetQuestion(ctx context.Context, id uuid.UUID) (*domain.Question, error) {
	var q domain.Question
	err := r.db.GetContext(ctx, &q, `SELECT * FROM questions WHERE id=$1`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("QuizRepository.GetQuestion: %w", err)
	}
	return &q, nil
}

func (r *QuizRepository) ListQuestions(ctx context.Context, quizID uuid.UUID) ([]*domain.Question, error) {
	var qs []*domain.Question
	err := r.db.SelectContext(ctx, &qs,
		`SELECT * FROM questions WHERE quiz_id=$1 ORDER BY position ASC`, quizID)
	if err != nil {
		return nil, fmt.Errorf("QuizRepository.ListQuestions: %w", err)
	}
	return qs, nil
}

func (r *QuizRepository) UpdateQuestion(ctx context.Context, q *domain.Question) error {
	_, err := r.db.NamedExecContext(ctx, `
		UPDATE questions SET body=:body, explanation=:explanation, position=:position, points=:points
		WHERE id=:id`, q)
	if err != nil {
		return fmt.Errorf("QuizRepository.UpdateQuestion: %w", err)
	}
	return nil
}

func (r *QuizRepository) DeleteQuestion(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM questions WHERE id=$1`, id)
	if err != nil {
		return fmt.Errorf("QuizRepository.DeleteQuestion: %w", err)
	}
	return nil
}

func (r *QuizRepository) CreateOption(ctx context.Context, o *domain.Option) error {
	_, err := r.db.NamedExecContext(ctx, `
		INSERT INTO options (id, question_id, body, is_correct, position, blank, match_text)
		VALUES (:id, :question_id, :body, :is_correct, :position, :blank, :match_text)`, o)
	if err != nil {
		return fmt.Errorf("QuizRepository.CreateOption: %w", err)
	}
	return nil
}

func (r *QuizRepository) ListOptions(ctx context.Context, questionID uuid.UUID) ([]*domain.Option, error) {
	var os []*domain.Option
	err := r.db.SelectContext(ctx, &os,
		`SELECT * FROM options WHERE question_id=$1 ORDER BY position ASC`, questionID)
	if err != nil {
		return nil, fmt.Errorf("QuizRepository.ListOptions: %w", err)
	}
	return os, nil
}

func (r *QuizRepository) DeleteOption(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM options WHERE id=$1`, id)
	if err != nil {
		return fmt.Errorf("QuizRepository.DeleteOption: %w", err)
	}
	return nil
}

func (r *QuizRepository) CreateAttempt(ctx context.Context, a *domain.QuizAttempt) error {
	_, err := r.db.NamedExecContext(ctx, `
		INSERT INTO quiz_attempts (id, quiz_id, student_id, started_at, max_score)
		VALUES (:id, :quiz_id, :student_id, :started_at, :max_score)`, a)
	if err != nil {
		return fmt.Errorf("QuizRepository.CreateAttempt: %w", err)
	}
	return nil
}

func (r *QuizRepository) GetAttempt(ctx context.Context, id uuid.UUID) (*domain.QuizAttempt, error) {
	var a domain.QuizAttempt
	err := r.db.GetContext(ctx, &a, `SELECT * FROM quiz_attempts WHERE id=$1`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("QuizRepository.GetAttempt: %w", err)
	}
	return &a, nil
}

func (r *QuizRepository) ListAttempts(ctx context.Context, quizID uuid.UUID, studentID *uuid.UUID) ([]*domain.QuizAttempt, error) {
	var out []*domain.QuizAttempt
	err := r.db.SelectContext(ctx, &out,
		`SELECT * FROM quiz_attempts WHERE quiz_id=$1 AND ($2::uuid IS NULL OR student_id=$2)
		 ORDER BY started_at`, quizID, studentID)
	if err != nil {
		return nil, fmt.Errorf("QuizRepository.ListAttempts: %w", err)
	}
	return out, nil
}

func (r *QuizRepository) CountAttempts(ctx context.Context, quizID, studentID uuid.UUID) (int, error) {
	var count int
	err := r.db.GetContext(ctx, &count,
		`SELECT COUNT(*) FROM quiz_attempts WHERE quiz_id=$1 AND student_id=$2`, quizID, studentID)
	if err != nil {
		return 0, fmt.Errorf("QuizRepository.CountAttempts: %w", err)
	}
	return count, nil
}

// FinishAttempt завершает попытку и ставит результат в журнал оценок одной
// транзакцией. В журнале — лучшая попытка ученика по этому тесту.
func (r *QuizRepository) FinishAttempt(ctx context.Context, id uuid.UUID, score, maxScore int16) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("QuizRepository.FinishAttempt begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }() // после Commit — no-op
	now := time.Now()
	if _, err := tx.ExecContext(ctx,
		`UPDATE quiz_attempts SET finished_at=$1, score=$2, max_score=$3 WHERE id=$4`,
		now, score, maxScore, id); err != nil {
		return fmt.Errorf("QuizRepository.FinishAttempt: %w", err)
	}
	if maxScore > 0 {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO grades (id, group_id, student_id, teacher_id, subject, value, max_value,
			                    kind, quiz_id, graded_at, created_at)
			SELECT gen_random_uuid(), q.group_id, a.student_id, q.teacher_id, LEFT(q.title, 100),
			       $1::numeric, $2::numeric, 'quiz', q.id, $3, $3
			FROM quiz_attempts a JOIN quizzes q ON q.id = a.quiz_id
			WHERE a.id = $4
			ON CONFLICT (quiz_id, student_id) WHERE quiz_id IS NOT NULL
			DO UPDATE SET value = EXCLUDED.value, max_value = EXCLUDED.max_value,
			              subject = EXCLUDED.subject, graded_at = EXCLUDED.graded_at
			WHERE EXCLUDED.value / EXCLUDED.max_value >= grades.value / NULLIF(grades.max_value, 0)`,
			score, maxScore, now, id); err != nil {
			return fmt.Errorf("QuizRepository.FinishAttempt journal: %w", err)
		}
	}
	return tx.Commit()
}

func (r *QuizRepository) SaveAnswers(ctx context.Context, answers []*domain.StudentAnswer) error {
	for _, a := range answers {
		_, err := r.db.ExecContext(ctx, `
			INSERT INTO student_answers (attempt_id, question_id, option_id, answer_text, is_correct)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (attempt_id, question_id) DO UPDATE SET option_id=EXCLUDED.option_id`,
			a.AttemptID, a.QuestionID, a.OptionID, a.AnswerText, a.IsCorrect)
		if err != nil {
			return fmt.Errorf("QuizRepository.SaveAnswers: %w", err)
		}
	}
	return nil
}

func (r *QuizRepository) GetAnswers(ctx context.Context, attemptID uuid.UUID) ([]*domain.StudentAnswer, error) {
	var ans []*domain.StudentAnswer
	err := r.db.SelectContext(ctx, &ans,
		`SELECT * FROM student_answers WHERE attempt_id=$1`, attemptID)
	if err != nil {
		return nil, fmt.Errorf("QuizRepository.GetAnswers: %w", err)
	}
	return ans, nil
}

func (r *QuizRepository) StudentResults(ctx context.Context, quizID uuid.UUID) ([]quizzes.StudentResult, error) {
	var out []quizzes.StudentResult
	err := r.db.SelectContext(ctx, &out, `
		SELECT a.student_id, u.name, MAX(a.score) AS best, MAX(a.max_score) AS max_score, COUNT(*) AS attempts
		FROM quiz_attempts a JOIN users u ON u.id = a.student_id
		WHERE a.quiz_id = $1 AND a.finished_at IS NOT NULL
		GROUP BY a.student_id, u.name
		ORDER BY u.name`, quizID)
	if err != nil {
		return nil, fmt.Errorf("QuizRepository.StudentResults: %w", err)
	}
	return out, nil
}

// QuestionStats считает по лучшей попытке каждого ученика — иначе ученик с
// тремя попытками весил бы втрое больше.
func (r *QuizRepository) QuestionStats(ctx context.Context, quizID uuid.UUID) ([]quizzes.QuestionStat, error) {
	var out []quizzes.QuestionStat
	err := r.db.SelectContext(ctx, &out, `
		WITH best AS (
			SELECT DISTINCT ON (student_id) id
			FROM quiz_attempts
			WHERE quiz_id = $1 AND finished_at IS NOT NULL
			ORDER BY student_id, score DESC, finished_at DESC
		)
		SELECT q.id AS question_id, q.body,
		       COUNT(sa.attempt_id) AS answered,
		       COUNT(*) FILTER (WHERE COALESCE(sa.is_correct, o.is_correct)) AS correct
		FROM questions q
		LEFT JOIN student_answers sa ON sa.question_id = q.id AND sa.attempt_id IN (SELECT id FROM best)
		LEFT JOIN options o ON o.id = sa.option_id
		WHERE q.quiz_id = $1
		GROUP BY q.id, q.body, q.position
		ORDER BY q.position, q.id`, quizID)
	if err != nil {
		return nil, fmt.Errorf("QuizRepository.QuestionStats: %w", err)
	}
	return out, nil
}

func (r *QuizRepository) CountGroupStudents(ctx context.Context, groupID uuid.UUID) (int, error) {
	var n int
	if err := r.db.GetContext(ctx, &n, `SELECT COUNT(*) FROM group_members WHERE group_id = $1`, groupID); err != nil {
		return 0, fmt.Errorf("QuizRepository.CountGroupStudents: %w", err)
	}
	return n, nil
}

// SetQuizAudio — запись к тесту (nil — убрать).
func (r *QuizRepository) SetQuizAudio(ctx context.Context, quizID uuid.UUID, fileID *uuid.UUID) error {
	if _, err := r.db.ExecContext(ctx,
		`UPDATE quizzes SET audio_file_id = $2, updated_at = NOW() WHERE id = $1`, quizID, fileID); err != nil {
		return fmt.Errorf("QuizRepository.SetQuizAudio: %w", err)
	}
	return nil
}

// LockCheck фиксирует ответ на вопрос при «Проверить». Повторная проверка
// возвращает первый ответ: подсказку не обойти новым ответом.
func (r *QuizRepository) LockCheck(ctx context.Context, attemptID, questionID uuid.UUID, answer string) (string, error) {
	var locked string
	err := r.db.GetContext(ctx, &locked, `
		WITH ins AS (
			INSERT INTO attempt_checks (attempt_id, question_id, answer) VALUES ($1, $2, $3)
			ON CONFLICT DO NOTHING RETURNING answer
		)
		SELECT answer FROM ins
		UNION ALL
		SELECT answer FROM attempt_checks WHERE attempt_id = $1 AND question_id = $2
		LIMIT 1`, attemptID, questionID, answer)
	if err != nil {
		return "", fmt.Errorf("QuizRepository.LockCheck: %w", err)
	}
	return locked, nil
}

// LockedAnswers — проверенные по ходу попытки ответы: при отправке они главнее.
func (r *QuizRepository) LockedAnswers(ctx context.Context, attemptID uuid.UUID) (map[uuid.UUID]string, error) {
	var rows []struct {
		QuestionID uuid.UUID `db:"question_id"`
		Answer     string    `db:"answer"`
	}
	if err := r.db.SelectContext(ctx, &rows,
		`SELECT question_id, answer FROM attempt_checks WHERE attempt_id = $1`, attemptID); err != nil {
		return nil, fmt.Errorf("QuizRepository.LockedAnswers: %w", err)
	}
	out := make(map[uuid.UUID]string, len(rows))
	for _, r := range rows {
		out[r.QuestionID] = r.Answer
	}
	return out, nil
}

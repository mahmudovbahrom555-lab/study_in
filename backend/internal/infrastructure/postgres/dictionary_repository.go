package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jmoiron/sqlx"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/features/dictionary"
)

// DictionaryRepository — «Мой словарь» (student_words).
type DictionaryRepository struct{ db *sqlx.DB }

func NewDictionaryRepository(db *sqlx.DB) *DictionaryRepository {
	return &DictionaryRepository{db: db}
}

func (r *DictionaryRepository) Add(ctx context.Context, w *domain.StudentWord) error {
	_, err := r.db.NamedExecContext(ctx, `
		INSERT INTO student_words (id, student_id, word, translation, decoys, created_at)
		VALUES (:id, :student_id, :word, :translation, :decoys, :created_at)`, w)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "idx_student_words_word" {
		return dictionary.ErrWordExists
	}
	if err != nil {
		return fmt.Errorf("DictionaryRepository.Add: %w", err)
	}
	return nil
}

func (r *DictionaryRepository) List(ctx context.Context, studentID uuid.UUID) ([]*domain.StudentWord, error) {
	var ws []*domain.StudentWord
	if err := r.db.SelectContext(ctx, &ws, `
		SELECT id, student_id, word, translation, decoys, streak, last_correct_on,
		       learned_at, answered_at, created_at
		FROM student_words WHERE student_id = $1
		ORDER BY created_at DESC`, studentID); err != nil {
		return nil, fmt.Errorf("DictionaryRepository.List: %w", err)
	}
	return ws, nil
}

func (r *DictionaryRepository) Count(ctx context.Context, studentID uuid.UUID) (int, error) {
	var n int
	if err := r.db.GetContext(ctx, &n, `SELECT COUNT(*) FROM student_words WHERE student_id = $1`, studentID); err != nil {
		return 0, fmt.Errorf("DictionaryRepository.Count: %w", err)
	}
	return n, nil
}

func (r *DictionaryRepository) Delete(ctx context.Context, id, studentID uuid.UUID) (bool, error) {
	res, err := r.db.ExecContext(ctx, `DELETE FROM student_words WHERE id = $1 AND student_id = $2`, id, studentID)
	if err != nil {
		return false, fmt.Errorf("DictionaryRepository.Delete: %w", err)
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

func (r *DictionaryRepository) Update(ctx context.Context, w *domain.StudentWord) error {
	_, err := r.db.NamedExecContext(ctx, `
		UPDATE student_words
		SET word = :word, translation = :translation, decoys = :decoys, streak = :streak,
		    last_correct_on = :last_correct_on, learned_at = :learned_at
		WHERE id = :id AND student_id = :student_id`, w)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "idx_student_words_word" {
		return dictionary.ErrWordExists
	}
	if err != nil {
		return fmt.Errorf("DictionaryRepository.Update: %w", err)
	}
	return nil
}

func (r *DictionaryRepository) SaveProgress(ctx context.Context, w *domain.StudentWord) error {
	if _, err := r.db.NamedExecContext(ctx, `
		UPDATE student_words
		SET streak = :streak, last_correct_on = :last_correct_on,
		    learned_at = :learned_at, answered_at = :answered_at
		WHERE id = :id AND student_id = :student_id`, w); err != nil {
		return fmt.Errorf("DictionaryRepository.SaveProgress: %w", err)
	}
	return nil
}

func (r *DictionaryRepository) Summaries(ctx context.Context, studentIDs []uuid.UUID, since time.Time) (map[uuid.UUID]dictionary.Summary, error) {
	out := make(map[uuid.UUID]dictionary.Summary, len(studentIDs))
	if len(studentIDs) == 0 {
		return out, nil
	}
	q, args, err := sqlx.In(`
		SELECT student_id,
		       COUNT(*) AS words,
		       COUNT(*) FILTER (WHERE created_at >= ?) AS added_7d,
		       COUNT(*) FILTER (WHERE learned_at IS NOT NULL) AS learned,
		       COUNT(*) FILTER (WHERE answered_at >= ?) AS answered_7d
		FROM student_words WHERE student_id IN (?)
		GROUP BY student_id`, since, since, studentIDs)
	if err != nil {
		return nil, fmt.Errorf("DictionaryRepository.Summaries in: %w", err)
	}
	var rows []struct {
		StudentID uuid.UUID `db:"student_id"`
		dictionary.Summary
	}
	if err := r.db.SelectContext(ctx, &rows, r.db.Rebind(q), args...); err != nil {
		return nil, fmt.Errorf("DictionaryRepository.Summaries: %w", err)
	}
	for _, row := range rows {
		out[row.StudentID] = row.Summary
	}
	return out, nil
}

// Weeks — недели по Ташкенту (понедельник 00:00 UTC+5), как и день серии.
func (r *DictionaryRepository) Weeks(ctx context.Context, studentIDs []uuid.UUID, from time.Time) ([]dictionary.Week, error) {
	if len(studentIDs) == 0 {
		return nil, nil
	}
	q, args, err := sqlx.In(`
		WITH ev AS (
			SELECT date_trunc('week', created_at AT TIME ZONE 'Asia/Tashkent') AS week, 1 AS added, 0 AS learned
			FROM student_words WHERE student_id IN (?)
			UNION ALL
			SELECT date_trunc('week', learned_at AT TIME ZONE 'Asia/Tashkent'), 0, 1
			FROM student_words WHERE student_id IN (?) AND learned_at IS NOT NULL
		)
		SELECT week, SUM(added) AS added, SUM(learned) AS learned
		FROM ev WHERE week >= ?
		GROUP BY week ORDER BY week`, studentIDs, studentIDs, from)
	if err != nil {
		return nil, fmt.Errorf("DictionaryRepository.Weeks in: %w", err)
	}
	var out []dictionary.Week
	if err := r.db.SelectContext(ctx, &out, r.db.Rebind(q), args...); err != nil {
		return nil, fmt.Errorf("DictionaryRepository.Weeks: %w", err)
	}
	return out, nil
}

func (r *DictionaryRepository) CachedLookup(ctx context.Context, word, lang string) (*dictionary.Lookup, error) {
	var row struct {
		Translations string `db:"translations"`
		Decoys       string `db:"decoys"`
	}
	err := r.db.GetContext(ctx, &row, `
		SELECT translations, decoys FROM word_translations WHERE word = $1 AND lang = $2`, word, lang)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("DictionaryRepository.CachedLookup: %w", err)
	}
	lines := func(s string) []string {
		if s == "" {
			return []string{}
		}
		return strings.Split(s, "\n")
	}
	return &dictionary.Lookup{Translations: lines(row.Translations), Decoys: lines(row.Decoys)}, nil
}

// SaveLookup — первый перевод слова остаётся: его могли уже проверить.
func (r *DictionaryRepository) SaveLookup(ctx context.Context, word, lang string, l *dictionary.Lookup) error {
	if _, err := r.db.ExecContext(ctx, `
		INSERT INTO word_translations (word, lang, translations, decoys)
		VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING`,
		word, lang, strings.Join(l.Translations, "\n"), strings.Join(l.Decoys, "\n")); err != nil {
		return fmt.Errorf("DictionaryRepository.SaveLookup: %w", err)
	}
	return nil
}

package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jmoiron/sqlx"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/features/courses"
)

type CourseRepository struct{ db *sqlx.DB }

func NewCourseRepository(db *sqlx.DB) *CourseRepository { return &CourseRepository{db: db} }

func (r *CourseRepository) CreateCourse(ctx context.Context, c *domain.Course) error {
	if _, err := r.db.NamedExecContext(ctx, `
		INSERT INTO courses (id, group_id, title, description, published_at, created_at, final_quiz_id, pass_percent)
		VALUES (:id, :group_id, :title, :description, :published_at, :created_at, :final_quiz_id, :pass_percent)`, c); err != nil {
		return fmt.Errorf("CourseRepository.CreateCourse: %w", err)
	}
	return nil
}

func (r *CourseRepository) GetCourse(ctx context.Context, id uuid.UUID) (*domain.Course, error) {
	var c domain.Course
	err := r.db.GetContext(ctx, &c, `SELECT * FROM courses WHERE id = $1`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("CourseRepository.GetCourse: %w", err)
	}
	return &c, nil
}

func (r *CourseRepository) ListCourses(ctx context.Context, groupID uuid.UUID) ([]*domain.Course, error) {
	var out []*domain.Course
	if err := r.db.SelectContext(ctx, &out,
		`SELECT * FROM courses WHERE group_id = $1 ORDER BY created_at`, groupID); err != nil {
		return nil, fmt.Errorf("CourseRepository.ListCourses: %w", err)
	}
	return out, nil
}

func (r *CourseRepository) UpdateCourse(ctx context.Context, c *domain.Course) error {
	if _, err := r.db.NamedExecContext(ctx, `
		UPDATE courses SET title = :title, description = :description, published_at = :published_at,
			final_quiz_id = :final_quiz_id, pass_percent = :pass_percent
		WHERE id = :id`, c); err != nil {
		return fmt.Errorf("CourseRepository.UpdateCourse: %w", err)
	}
	return nil
}

func (r *CourseRepository) DeleteCourse(ctx context.Context, id uuid.UUID) error {
	if _, err := r.db.ExecContext(ctx, `DELETE FROM courses WHERE id = $1`, id); err != nil {
		return fmt.Errorf("CourseRepository.DeleteCourse: %w", err)
	}
	return nil
}

func (r *CourseRepository) AddModule(ctx context.Context, m *domain.CourseModule) error {
	if err := r.db.GetContext(ctx, &m.Position, `
		INSERT INTO course_modules (id, course_id, position, title)
		SELECT $1, $2, COALESCE(MAX(position) + 1, 0), $3 FROM course_modules WHERE course_id = $2
		RETURNING position`, m.ID, m.CourseID, m.Title); err != nil {
		return fmt.Errorf("CourseRepository.AddModule: %w", err)
	}
	return nil
}

func (r *CourseRepository) ListModules(ctx context.Context, courseID uuid.UUID) ([]*domain.CourseModule, error) {
	var out []*domain.CourseModule
	if err := r.db.SelectContext(ctx, &out,
		`SELECT * FROM course_modules WHERE course_id = $1 ORDER BY position`, courseID); err != nil {
		return nil, fmt.Errorf("CourseRepository.ListModules: %w", err)
	}
	return out, nil
}

func (r *CourseRepository) RenameModule(ctx context.Context, id uuid.UUID, title string) error {
	if _, err := r.db.ExecContext(ctx, `UPDATE course_modules SET title = $2 WHERE id = $1`, id, title); err != nil {
		return fmt.Errorf("CourseRepository.RenameModule: %w", err)
	}
	return nil
}

func (r *CourseRepository) DeleteModule(ctx context.Context, id uuid.UUID) error {
	if _, err := r.db.ExecContext(ctx, `DELETE FROM course_modules WHERE id = $1`, id); err != nil {
		return fmt.Errorf("CourseRepository.DeleteModule: %w", err)
	}
	return nil
}

func (r *CourseRepository) AddLesson(ctx context.Context, l *domain.CourseLesson) error {
	if err := r.db.GetContext(ctx, &l.Position, `
		INSERT INTO course_lessons (id, module_id, position, title, youtube_id, duration_sec)
		SELECT $1, $2, COALESCE(MAX(position) + 1, 0), $3, $4, $5 FROM course_lessons WHERE module_id = $2
		RETURNING position`, l.ID, l.ModuleID, l.Title, l.YouTubeID, l.DurationSec); err != nil {
		return fmt.Errorf("CourseRepository.AddLesson: %w", err)
	}
	return nil
}

func (r *CourseRepository) ListLessons(ctx context.Context, courseID uuid.UUID) ([]*domain.CourseLesson, error) {
	var out []*domain.CourseLesson
	if err := r.db.SelectContext(ctx, &out, `
		SELECT l.* FROM course_lessons l JOIN course_modules m ON m.id = l.module_id
		WHERE m.course_id = $1 ORDER BY m.position, l.position`, courseID); err != nil {
		return nil, fmt.Errorf("CourseRepository.ListLessons: %w", err)
	}
	return out, nil
}

func (r *CourseRepository) UpdateLesson(ctx context.Context, l *domain.CourseLesson) error {
	if _, err := r.db.NamedExecContext(ctx, `
		UPDATE course_lessons SET title = :title, youtube_id = :youtube_id, duration_sec = :duration_sec
		WHERE id = :id`, l); err != nil {
		return fmt.Errorf("CourseRepository.UpdateLesson: %w", err)
	}
	return nil
}

func (r *CourseRepository) DeleteLesson(ctx context.Context, id uuid.UUID) error {
	if _, err := r.db.ExecContext(ctx, `DELETE FROM course_lessons WHERE id = $1`, id); err != nil {
		return fmt.Errorf("CourseRepository.DeleteLesson: %w", err)
	}
	return nil
}

func (r *CourseRepository) LessonCounts(ctx context.Context, courseIDs []uuid.UUID, studentID uuid.UUID) (map[uuid.UUID]courses.Counts, error) {
	out := make(map[uuid.UUID]courses.Counts, len(courseIDs))
	if len(courseIDs) == 0 {
		return out, nil
	}
	var rows []struct {
		CourseID uuid.UUID `db:"course_id"`
		courses.Counts
	}
	q, args, err := sqlx.In(`
		SELECT m.course_id, COUNT(l.id) AS total, COUNT(p.completed_at) AS done
		FROM course_modules m
		JOIN course_lessons l ON l.module_id = m.id
		LEFT JOIN lesson_progress p ON p.lesson_id = l.id AND p.student_id = ?
		WHERE m.course_id IN (?)
		GROUP BY m.course_id`, studentID, courseIDs)
	if err != nil {
		return nil, err
	}
	if err := r.db.SelectContext(ctx, &rows, r.db.Rebind(q), args...); err != nil {
		return nil, fmt.Errorf("CourseRepository.LessonCounts: %w", err)
	}
	for _, row := range rows {
		out[row.CourseID] = row.Counts
	}
	return out, nil
}

func (r *CourseRepository) ListProgress(ctx context.Context, courseID, studentID uuid.UUID) (map[uuid.UUID]*domain.LessonProgress, error) {
	var rows []*domain.LessonProgress
	if err := r.db.SelectContext(ctx, &rows, `
		SELECT p.* FROM lesson_progress p
		JOIN course_lessons l ON l.id = p.lesson_id
		JOIN course_modules m ON m.id = l.module_id
		WHERE m.course_id = $1 AND p.student_id = $2`, courseID, studentID); err != nil {
		return nil, fmt.Errorf("CourseRepository.ListProgress: %w", err)
	}
	out := make(map[uuid.UUID]*domain.LessonProgress, len(rows))
	for _, p := range rows {
		out[p.LessonID] = p
	}
	return out, nil
}

func (r *CourseRepository) SaveProgress(ctx context.Context, p *domain.LessonProgress) error {
	if _, err := r.db.NamedExecContext(ctx, `
		INSERT INTO lesson_progress (lesson_id, student_id, watched_sec, updated_at, completed_at)
		VALUES (:lesson_id, :student_id, :watched_sec, :updated_at, :completed_at)
		ON CONFLICT (lesson_id, student_id) DO UPDATE SET
			watched_sec = EXCLUDED.watched_sec, updated_at = EXCLUDED.updated_at,
			completed_at = EXCLUDED.completed_at`, p); err != nil {
		return fmt.Errorf("CourseRepository.SaveProgress: %w", err)
	}
	return nil
}

func (r *CourseRepository) ReplaceCheckpoints(ctx context.Context, lessonID uuid.UUID, cps []*domain.LessonCheckpoint, opts []*domain.CheckpointOption) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("CourseRepository.ReplaceCheckpoints begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `DELETE FROM lesson_checkpoints WHERE lesson_id = $1`, lessonID); err != nil {
		return fmt.Errorf("CourseRepository.ReplaceCheckpoints delete: %w", err)
	}
	if len(cps) > 0 {
		if _, err := tx.NamedExecContext(ctx, `
			INSERT INTO lesson_checkpoints (id, lesson_id, at_sec, body)
			VALUES (:id, :lesson_id, :at_sec, :body)`, cps); err != nil {
			return fmt.Errorf("CourseRepository.ReplaceCheckpoints checkpoints: %w", err)
		}
	}
	if len(opts) > 0 {
		if _, err := tx.NamedExecContext(ctx, `
			INSERT INTO lesson_checkpoint_options (id, checkpoint_id, position, body, is_correct)
			VALUES (:id, :checkpoint_id, :position, :body, :is_correct)`, opts); err != nil {
			return fmt.Errorf("CourseRepository.ReplaceCheckpoints options: %w", err)
		}
	}
	return tx.Commit()
}

func (r *CourseRepository) ListCheckpoints(ctx context.Context, courseID uuid.UUID) ([]*domain.LessonCheckpoint, error) {
	var out []*domain.LessonCheckpoint
	if err := r.db.SelectContext(ctx, &out, `
		SELECT c.* FROM lesson_checkpoints c
		JOIN course_lessons l ON l.id = c.lesson_id
		JOIN course_modules m ON m.id = l.module_id
		WHERE m.course_id = $1 ORDER BY c.lesson_id, c.at_sec`, courseID); err != nil {
		return nil, fmt.Errorf("CourseRepository.ListCheckpoints: %w", err)
	}
	return out, nil
}

func (r *CourseRepository) ListCheckpointOptions(ctx context.Context, courseID uuid.UUID) ([]*domain.CheckpointOption, error) {
	var out []*domain.CheckpointOption
	if err := r.db.SelectContext(ctx, &out, `
		SELECT o.* FROM lesson_checkpoint_options o
		JOIN lesson_checkpoints c ON c.id = o.checkpoint_id
		JOIN course_lessons l ON l.id = c.lesson_id
		JOIN course_modules m ON m.id = l.module_id
		WHERE m.course_id = $1 ORDER BY o.checkpoint_id, o.position`, courseID); err != nil {
		return nil, fmt.Errorf("CourseRepository.ListCheckpointOptions: %w", err)
	}
	return out, nil
}

func (r *CourseRepository) ListPasses(ctx context.Context, courseID, studentID uuid.UUID) (map[uuid.UUID]bool, error) {
	var ids []uuid.UUID
	if err := r.db.SelectContext(ctx, &ids, `
		SELECT p.checkpoint_id FROM lesson_checkpoint_passes p
		JOIN lesson_checkpoints c ON c.id = p.checkpoint_id
		JOIN course_lessons l ON l.id = c.lesson_id
		JOIN course_modules m ON m.id = l.module_id
		WHERE m.course_id = $1 AND p.student_id = $2`, courseID, studentID); err != nil {
		return nil, fmt.Errorf("CourseRepository.ListPasses: %w", err)
	}
	out := make(map[uuid.UUID]bool, len(ids))
	for _, id := range ids {
		out[id] = true
	}
	return out, nil
}

func (r *CourseRepository) SavePass(ctx context.Context, checkpointID, studentID uuid.UUID, at time.Time) error {
	if _, err := r.db.ExecContext(ctx, `
		INSERT INTO lesson_checkpoint_passes (checkpoint_id, student_id, passed_at)
		VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`, checkpointID, studentID, at); err != nil {
		return fmt.Errorf("CourseRepository.SavePass: %w", err)
	}
	return nil
}

func (r *CourseRepository) AddLessonFile(ctx context.Context, lessonID, fileID uuid.UUID) error {
	if _, err := r.db.ExecContext(ctx, `
		INSERT INTO lesson_files (lesson_id, file_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, lessonID, fileID); err != nil {
		return fmt.Errorf("CourseRepository.AddLessonFile: %w", err)
	}
	return nil
}

func (r *CourseRepository) RemoveLessonFile(ctx context.Context, lessonID, fileID uuid.UUID) error {
	if _, err := r.db.ExecContext(ctx, `DELETE FROM lesson_files WHERE lesson_id = $1 AND file_id = $2`, lessonID, fileID); err != nil {
		return fmt.Errorf("CourseRepository.RemoveLessonFile: %w", err)
	}
	return nil
}

func (r *CourseRepository) ListLessonFiles(ctx context.Context, courseID uuid.UUID) ([]courses.LessonFile, error) {
	var out []courses.LessonFile
	if err := r.db.SelectContext(ctx, &out, `
		SELECT lf.lesson_id, f.* FROM lesson_files lf
		JOIN files f ON f.id = lf.file_id
		JOIN course_lessons l ON l.id = lf.lesson_id
		JOIN course_modules m ON m.id = l.module_id
		WHERE m.course_id = $1 ORDER BY lf.created_at`, courseID); err != nil {
		return nil, fmt.Errorf("CourseRepository.ListLessonFiles: %w", err)
	}
	return out, nil
}

func (r *CourseRepository) getCertificate(ctx context.Context, where string, args ...any) (*domain.Certificate, error) {
	var c domain.Certificate
	err := r.db.GetContext(ctx, &c, `SELECT * FROM certificates WHERE `+where, args...)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("CourseRepository.getCertificate: %w", err)
	}
	return &c, nil
}

func (r *CourseRepository) GetCertificate(ctx context.Context, courseID, studentID uuid.UUID) (*domain.Certificate, error) {
	return r.getCertificate(ctx, `course_id = $1 AND student_id = $2`, courseID, studentID)
}

func (r *CourseRepository) GetCertificateByNumber(ctx context.Context, number string) (*domain.Certificate, error) {
	return r.getCertificate(ctx, `number = $1`, number)
}

func (r *CourseRepository) CreateCertificate(ctx context.Context, c *domain.Certificate) error {
	_, err := r.db.NamedExecContext(ctx, `
		INSERT INTO certificates (id, number, course_id, student_id, student_name, course_title, group_name, teacher_name, issued_at)
		VALUES (:id, :number, :course_id, :student_id, :student_name, :course_title, :group_name, :teacher_name, :issued_at)`, c)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "certificates_number_key" {
		return courses.ErrNumberTaken
	}
	if err != nil {
		return fmt.Errorf("CourseRepository.CreateCertificate: %w", err)
	}
	return nil
}

func (r *CourseRepository) ListCourseProgress(ctx context.Context, courseID uuid.UUID) ([]*domain.LessonProgress, error) {
	var out []*domain.LessonProgress
	if err := r.db.SelectContext(ctx, &out, `
		SELECT p.* FROM lesson_progress p
		JOIN course_lessons l ON l.id = p.lesson_id
		JOIN course_modules m ON m.id = l.module_id
		WHERE m.course_id = $1`, courseID); err != nil {
		return nil, fmt.Errorf("CourseRepository.ListCourseProgress: %w", err)
	}
	return out, nil
}

func (r *CourseRepository) ListCertificates(ctx context.Context, courseID uuid.UUID) ([]*domain.Certificate, error) {
	var out []*domain.Certificate
	if err := r.db.SelectContext(ctx, &out, `SELECT * FROM certificates WHERE course_id = $1`, courseID); err != nil {
		return nil, fmt.Errorf("CourseRepository.ListCertificates: %w", err)
	}
	return out, nil
}

package domain

import (
	"time"

	"github.com/google/uuid"
)

// Course — курс группы с видео-уроками (docs/design/COURSES.md).
type Course struct {
	ID          uuid.UUID  `db:"id"`
	GroupID     uuid.UUID  `db:"group_id"`
	Title       string     `db:"title"`
	Description string     `db:"description"`
	PublishedAt *time.Time `db:"published_at"` // nil — черновик
	CreatedAt   time.Time  `db:"created_at"`
}

// CourseModule — раздел курса; модули идут по Position.
type CourseModule struct {
	ID       uuid.UUID `db:"id"`
	CourseID uuid.UUID `db:"course_id"`
	Position int       `db:"position"`
	Title    string    `db:"title"`
}

// CourseLesson — видео-урок модуля.
type CourseLesson struct {
	ID          uuid.UUID `db:"id"`
	ModuleID    uuid.UUID `db:"module_id"`
	Position    int       `db:"position"`
	Title       string    `db:"title"`
	YouTubeID   string    `db:"youtube_id"`
	DurationSec int       `db:"duration_sec"` // 0 — ещё неизвестна
}

// LessonProgress — сколько урока ученик досмотрел без перемотки вперёд.
type LessonProgress struct {
	LessonID    uuid.UUID  `db:"lesson_id"`
	StudentID   uuid.UUID  `db:"student_id"`
	WatchedSec  int        `db:"watched_sec"`
	UpdatedAt   time.Time  `db:"updated_at"`
	CompletedAt *time.Time `db:"completed_at"`
}

// LessonCheckpoint — вопрос на минуте AtSec видео-урока.
type LessonCheckpoint struct {
	ID       uuid.UUID `db:"id"`
	LessonID uuid.UUID `db:"lesson_id"`
	AtSec    int       `db:"at_sec"`
	Body     string    `db:"body"`
}

// CheckpointOption — вариант ответа; верный один.
type CheckpointOption struct {
	ID           uuid.UUID `db:"id"`
	CheckpointID uuid.UUID `db:"checkpoint_id"`
	Position     int       `db:"position"`
	Body         string    `db:"body"`
	IsCorrect    bool      `db:"is_correct"`
}

package domain

import (
	"time"

	"github.com/google/uuid"
)

// LiveSession — живой тест на уроке (docs/design/LIVE-QUIZ.md).
type LiveSession struct {
	ID              uuid.UUID  `db:"id" json:"id"`
	GroupID         uuid.UUID  `db:"group_id" json:"group_id"`
	QuizID          uuid.UUID  `db:"quiz_id" json:"quiz_id"`
	TeacherID       uuid.UUID  `db:"teacher_id" json:"teacher_id"`
	QuestionSeconds int        `db:"question_seconds" json:"question_seconds"`
	ShowRanking     bool       `db:"show_ranking" json:"show_ranking"`
	StartedAt       time.Time  `db:"started_at" json:"started_at"`
	EndedAt         *time.Time `db:"ended_at" json:"ended_at,omitempty"`
	SavedAt         *time.Time `db:"saved_at" json:"saved_at,omitempty"`
}

// LiveAnswer — ответ ученика в живом тесте.
type LiveAnswer struct {
	Answer     string `db:"answer"`
	IsCorrect  bool   `db:"is_correct"`
	Points     int    `db:"points"`
	AnsweredMs int    `db:"answered_ms"`
}

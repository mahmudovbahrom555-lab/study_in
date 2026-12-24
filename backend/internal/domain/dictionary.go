package domain

import (
	"time"

	"github.com/google/uuid"
)

// StudentWord — слово, которое ученик добавил в свой словарь
// (docs/design/DICTIONARY.md).
type StudentWord struct {
	ID          uuid.UUID `db:"id"`
	StudentID   uuid.UUID `db:"student_id"`
	Word        string    `db:"word"`
	Translation string    `db:"translation"`
	// Decoys — «похожие» неверные переводы для проверки, по одному в строке.
	Decoys        string     `db:"decoys"`
	Streak        int        `db:"streak"` // правильных ответов в разные дни подряд
	LastCorrectOn *time.Time `db:"last_correct_on"`
	LearnedAt     *time.Time `db:"learned_at"`
	AnsweredAt    *time.Time `db:"answered_at"`
	CreatedAt     time.Time  `db:"created_at"`
}

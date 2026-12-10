package domain

import (
	"time"

	"github.com/google/uuid"
)

// Deck — колода карточек слов в группе.
type Deck struct {
	ID        uuid.UUID `db:"id"`
	GroupID   uuid.UUID `db:"group_id"`
	TeacherID uuid.UUID `db:"teacher_id"`
	Title     string    `db:"title"`
	CreatedAt time.Time `db:"created_at"`
}

// Card — слово и перевод (или вопрос и ответ).
type Card struct {
	ID       uuid.UUID `db:"id"`
	DeckID   uuid.UUID `db:"deck_id"`
	Front    string    `db:"front"`
	Back     string    `db:"back"`
	Position int       `db:"position"`
}

// CardReview — расписание повторений карточки у одного ученика.
type CardReview struct {
	CardID       uuid.UUID `db:"card_id"`
	StudentID    uuid.UUID `db:"student_id"`
	Ease         float64   `db:"ease"`
	IntervalDays int       `db:"interval_days"`
	Reps         int       `db:"reps"`
	Lapses       int       `db:"lapses"`
	DueAt        time.Time `db:"due_at"`
	ReviewedAt   time.Time `db:"reviewed_at"`
}

// CardLearnedDays — карточка считается выученной, когда до следующего
// повтора не меньше недели.
const CardLearnedDays = 7

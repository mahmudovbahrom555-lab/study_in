package flashcards

import (
	"math"
	"time"

	"github.com/google/uuid"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
)

// Grade — самооценка ученика после показа ответа.
type Grade string

const (
	GradeAgain Grade = "again" // не вспомнил — показать снова через 10 минут
	GradeHard  Grade = "hard"  // вспомнил с трудом
	GradeGood  Grade = "good"  // вспомнил
	GradeEasy  Grade = "easy"  // знаю отлично
)

func (g Grade) valid() bool {
	return g == GradeAgain || g == GradeHard || g == GradeGood || g == GradeEasy
}

const (
	startEase   = 2.5
	minEase     = 1.3
	maxInterval = 365
	againDelay  = 10 * time.Minute
)

// newReview — расписание карточки, которую ученик видит впервые.
func newReview(cardID, studentID uuid.UUID) domain.CardReview {
	return domain.CardReview{CardID: cardID, StudentID: studentID, Ease: startEase}
}

// next — SM-2 с шагами как у Anki: «не помню» возвращает слово через 10 минут
// и обнуляет серию; новые слова — 1 день («помню») или 4 дня («легко»),
// дальше интервал растёт в «лёгкость» раз.
func next(r domain.CardReview, g Grade, now time.Time) domain.CardReview {
	switch g {
	case GradeAgain:
		r.Reps = 0
		r.Lapses++
		r.Ease = math.Max(minEase, r.Ease-0.2)
		r.IntervalDays = 0
		r.DueAt = now.Add(againDelay)
		r.ReviewedAt = now
		return r
	case GradeHard:
		r.Ease = math.Max(minEase, r.Ease-0.15)
		r.IntervalDays = max(1, int(math.Round(float64(r.IntervalDays)*1.2)))
	case GradeGood:
		switch r.Reps {
		case 0:
			r.IntervalDays = 1
		case 1:
			r.IntervalDays = 3
		default:
			r.IntervalDays = int(math.Round(float64(r.IntervalDays) * r.Ease))
		}
	case GradeEasy:
		if r.Reps == 0 {
			r.IntervalDays = 4
		} else {
			r.IntervalDays = int(math.Round(float64(r.IntervalDays) * r.Ease * 1.3))
		}
		r.Ease += 0.15
	}
	r.Reps++
	r.IntervalDays = min(max(r.IntervalDays, 1), maxInterval)
	r.DueAt = now.AddDate(0, 0, r.IntervalDays)
	r.ReviewedAt = now
	return r
}

package domain

import (
	"time"

	"github.com/google/uuid"
)

type Quiz struct {
	ID          uuid.UUID  `db:"id"`
	GroupID     uuid.UUID  `db:"group_id"`
	TeacherID   uuid.UUID  `db:"teacher_id"`
	Title       string     `db:"title"`
	Description *string    `db:"description"`
	TimeLimit   *int       `db:"time_limit"` // минуты на попытку; nil — без лимита
	MaxAttempts int16      `db:"max_attempts"`
	OpenAt      *time.Time `db:"open_at"`
	CloseAt     *time.Time `db:"close_at"`
	IsPublished bool       `db:"is_published"`
	// InstantFeedback — ученик проверяет каждый вопрос по ходу попытки.
	InstantFeedback bool `db:"instant_feedback"`
	// Shuffle — у каждого ученика свой порядок вопросов и вариантов.
	Shuffle bool `db:"shuffle"`
	// AudioFileID — запись к тесту (аудирование), файл с назначением quiz_audio.
	AudioFileID *uuid.UUID `db:"audio_file_id"`
	CreatedAt   time.Time  `db:"created_at"`
	UpdatedAt   time.Time  `db:"updated_at"`
	DeletedAt   *time.Time `db:"deleted_at"`
}

type Question struct {
	ID          uuid.UUID `db:"id"`
	QuizID      uuid.UUID `db:"quiz_id"`
	Body        string    `db:"body"`
	Explanation *string   `db:"explanation"`
	Position    int16     `db:"position"`
	Points      int16     `db:"points"`
	Kind        string    `db:"kind"` // Question* ниже: single, multiple, text, cloze, order, match
}

// Виды вопросов.
const (
	QuestionSingle   = "single"   // один верный вариант
	QuestionMultiple = "multiple" // несколько верных — засчитывается, если отмечены ровно они
	QuestionText     = "text"     // впишите ответ; допустимые ответы — варианты с IsCorrect
	// Волна 1 (флаг quiz_kinds_v2). Баллов у cloze и match — по числу пропусков/пар.
	QuestionCloze = "cloze" // пропуски {1},{2} в тексте; варианты — ответы с Blank
	QuestionOrder = "order" // соберите предложение: варианты в верном порядке
	QuestionMatch = "match" // пары: Body — левая часть, Match — правая
)

type Option struct {
	ID         uuid.UUID `db:"id"`
	QuestionID uuid.UUID `db:"question_id"`
	Body       string    `db:"body"`
	IsCorrect  bool      `db:"is_correct"`
	Position   int16     `db:"position"`
	Blank      *int16    `db:"blank"`      // cloze: номер пропуска
	Match      *string   `db:"match_text"` // match: правая часть пары
}

// OptionForStudent — вариант без IsCorrect (показывается студентам во время теста).
type OptionForStudent struct {
	ID       uuid.UUID `db:"id"`
	Body     string    `db:"body"`
	Position int16     `db:"position"`
}

type QuizAttempt struct {
	ID         uuid.UUID  `db:"id"`
	QuizID     uuid.UUID  `db:"quiz_id"`
	StudentID  uuid.UUID  `db:"student_id"`
	StartedAt  time.Time  `db:"started_at"`
	FinishedAt *time.Time `db:"finished_at"`
	Score      *int16     `db:"score"`
	MaxScore   int16      `db:"max_score"`
}

type StudentAnswer struct {
	AttemptID  uuid.UUID  `db:"attempt_id"`
	QuestionID uuid.UUID  `db:"question_id"`
	OptionID   *uuid.UUID `db:"option_id"`   // «один верный»
	AnswerText *string    `db:"answer_text"` // вписанный ответ или id вариантов через запятую
	IsCorrect  *bool      `db:"is_correct"`
}

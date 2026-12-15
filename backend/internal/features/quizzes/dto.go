package quizzes

import (
	"time"

	"github.com/google/uuid"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
)

// --- Requests ---

type CreateQuizRequest struct {
	Title       string     `json:"title"        validate:"required,min=2,max=300"`
	Description *string    `json:"description"`
	TimeLimit   *int       `json:"time_limit"   validate:"omitempty,min=1,max=300"` // минуты
	MaxAttempts int16      `json:"max_attempts" validate:"min=1,max=10"`
	OpenAt      *time.Time `json:"open_at"`
	CloseAt     *time.Time `json:"close_at"`
	// InstantFeedback — ответ и пояснение сразу после каждого вопроса.
	InstantFeedback bool `json:"instant_feedback"`
	// Shuffle — свой порядок вопросов и вариантов у каждого ученика.
	Shuffle bool `json:"shuffle"`
}

// SetAudioRequest — запись к тесту: id файла с назначением quiz_audio, null — убрать.
type SetAudioRequest struct {
	FileID *uuid.UUID `json:"file_id"`
}

// CheckAnswerRequest — «Проверить» один вопрос по ходу попытки.
type CheckAnswerRequest struct {
	QuestionID uuid.UUID `json:"question_id" validate:"required"`
	Answer     string    `json:"answer"      validate:"required,max=5000"`
}

type UpdateQuizRequest struct {
	Title       *string    `json:"title"        validate:"omitempty,min=2,max=300"`
	Description *string    `json:"description"`
	TimeLimit   *int       `json:"time_limit"   validate:"omitempty,min=1,max=300"` // минуты
	MaxAttempts *int16     `json:"max_attempts" validate:"omitempty,min=1,max=10"`
	OpenAt      *time.Time `json:"open_at"`
	CloseAt     *time.Time `json:"close_at"`
}

type CreateQuestionRequest struct {
	Body        string  `json:"body"     validate:"required,min=1,max=2000"`
	Explanation *string `json:"explanation"`
	Position    int16   `json:"position"`
	Points      int16   `json:"points"   validate:"min=1,max=100"`
}

type CreateOptionRequest struct {
	Body      string `json:"body"       validate:"required,min=1,max=500"`
	IsCorrect bool   `json:"is_correct"`
	Position  int16  `json:"position"`
}

// SubmitAnswersRequest maps question_id → option_id.
type SubmitAnswersRequest struct {
	Answers map[string]string `json:"answers" validate:"required"` // question_id → option_id (string UUIDs)
}

// QuizResultItem carries per-question feedback returned after submission.
type QuizResultItem struct {
	QuestionID       uuid.UUID  `json:"question_id"`
	QuestionBody     string     `json:"question_body"`
	Points           int16      `json:"points"`
	Explanation      *string    `json:"explanation,omitempty"`
	SelectedOptionID *uuid.UUID `json:"selected_option_id,omitempty"`
	SelectedBody     *string    `json:"selected_body,omitempty"`
	CorrectOptionID  *uuid.UUID `json:"correct_option_id,omitempty"`
	CorrectBody      string     `json:"correct_body"` // несколько верных/ответов — через «; »
	IsCorrect        bool       `json:"is_correct"`
	Kind             string     `json:"kind"`
	// Answered — ученик ответил (у «впишите ответ» и «несколько верных» нет SelectedOptionID).
	Answered bool `json:"answered"`
	// Earned — баллов за ответ (у пропусков и пар бывает часть от Points).
	Earned int16 `json:"earned"`
}

// SubmitAttemptFullResponse wraps the attempt result + per-question feedback.
type SubmitAttemptFullResponse struct {
	Attempt         AttemptResponse  `json:"attempt"`
	QuestionResults []QuizResultItem `json:"question_results"`
}

// SubmitAttemptResult is returned by the service after scoring.
type SubmitAttemptResult struct {
	Attempt         *domain.QuizAttempt
	QuestionResults []QuizResultItem
}

// --- Responses ---

type OptionResponse struct {
	ID        uuid.UUID `json:"id"`
	Body      string    `json:"body"`
	Position  int16     `json:"position"`
	IsCorrect *bool     `json:"is_correct,omitempty"` // nil for students during active attempt
	// Только репетитору: номер пропуска (cloze) и правая часть пары (match).
	Blank *int16  `json:"blank,omitempty"`
	Match *string `json:"match,omitempty"`
}

type QuestionResponse struct {
	ID          uuid.UUID        `json:"id"`
	Body        string           `json:"body"`
	Explanation *string          `json:"explanation,omitempty"`
	Position    int16            `json:"position"`
	Points      int16            `json:"points"`
	Options     []OptionResponse `json:"options"`
	// Kind — single | multiple | text. У text ученику варианты не приходят:
	// это допустимые ответы.
	Kind string `json:"kind"`
	// Ученику: число пропусков (cloze, ответы не приходят) и правые части
	// пар вперемешку (match).
	Blanks  int      `json:"blanks,omitempty"`
	Matches []string `json:"matches,omitempty"`
}

type QuizResponse struct {
	ID          uuid.UUID  `json:"id"`
	GroupID     uuid.UUID  `json:"group_id"`
	TeacherID   uuid.UUID  `json:"teacher_id"`
	Title       string     `json:"title"`
	Description *string    `json:"description"`
	TimeLimit   *int       `json:"time_limit"`
	MaxAttempts int16      `json:"max_attempts"`
	OpenAt      *time.Time `json:"open_at"`
	CloseAt     *time.Time `json:"close_at"`
	IsPublished bool       `json:"is_published"`
	// InstantFeedback — проверять каждый вопрос по ходу (как в Duolingo).
	InstantFeedback bool `json:"instant_feedback"`
	Shuffle         bool `json:"shuffle"`
	// AudioURL — временная ссылка на запись к тесту (аудирование).
	AudioURL  string             `json:"audio_url,omitempty"`
	Questions []QuestionResponse `json:"questions,omitempty"`
	// MyAttempts — попытки ученика, который смотрит тест (репетитору не приходит).
	MyAttempts []AttemptResponse `json:"my_attempts,omitempty"`
	CreatedAt  time.Time         `json:"created_at"`
}

type AttemptResponse struct {
	ID         uuid.UUID  `json:"id"`
	QuizID     uuid.UUID  `json:"quiz_id"`
	StudentID  uuid.UUID  `json:"student_id"`
	StartedAt  time.Time  `json:"started_at"`
	FinishedAt *time.Time `json:"finished_at"`
	Score      *int16     `json:"score"`
	MaxScore   int16      `json:"max_score"`
	// SecondsLeft — сколько осталось по часам сервера (часы телефона могут
	// врать); только у начатой попытки теста с лимитом.
	SecondsLeft *int `json:"seconds_left,omitempty"`
}

func quizToResponse(q *domain.Quiz) QuizResponse {
	return QuizResponse{
		ID:          q.ID,
		GroupID:     q.GroupID,
		TeacherID:   q.TeacherID,
		Title:       q.Title,
		Description: q.Description,
		TimeLimit:   q.TimeLimit,
		MaxAttempts: q.MaxAttempts,
		OpenAt:      q.OpenAt,
		CloseAt:     q.CloseAt,
		IsPublished: q.IsPublished,
		CreatedAt:   q.CreatedAt,

		InstantFeedback: q.InstantFeedback,
		Shuffle:         q.Shuffle,
	}
}

func attemptToResponse(a *domain.QuizAttempt) AttemptResponse {
	return AttemptResponse{
		ID:         a.ID,
		QuizID:     a.QuizID,
		StudentID:  a.StudentID,
		StartedAt:  a.StartedAt,
		FinishedAt: a.FinishedAt,
		Score:      a.Score,
		MaxScore:   a.MaxScore,
	}
}

// ImportRequest — тест, вставленный текстом. DryRun — только показать разбор.
type ImportRequest struct {
	Text   string `json:"text"    validate:"required,max=50000"`
	DryRun bool   `json:"dry_run"`
}

// ImportResponse — разобранные вопросы; Added — сколько сохранено (0 при DryRun).
type ImportResponse struct {
	Questions []ParsedQuestion `json:"questions"`
	Added     int              `json:"added"`
}

// StudentResult — лучшая попытка ученика.
type StudentResult struct {
	StudentID uuid.UUID `db:"student_id" json:"student_id"`
	Name      string    `db:"name"       json:"name"`
	Best      int16     `db:"best"       json:"best"`
	MaxScore  int16     `db:"max_score"  json:"max_score"`
	Attempts  int       `db:"attempts"   json:"attempts"`
	// History — все попытки ученика по порядку, с баллом каждой.
	History []AttemptResponse `db:"-" json:"history"`
}

// QuestionStat — сколько учеников ответили на вопрос и сколько верно.
type QuestionStat struct {
	QuestionID uuid.UUID `db:"question_id" json:"question_id"`
	Body       string    `db:"body"        json:"body"`
	Answered   int       `db:"answered"    json:"answered"`
	Correct    int       `db:"correct"     json:"correct"`
}

// StatsResponse — сводка по тесту для репетитора.
type StatsResponse struct {
	GroupStudents int             `json:"group_students"`
	Students      []StudentResult `json:"students"`
	// AveragePercent — средний лучший результат, 0–100; nil — никто не прошёл.
	AveragePercent *float64       `json:"average_percent"`
	Questions      []QuestionStat `json:"questions"`
}

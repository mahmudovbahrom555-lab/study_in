package quizzes

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
)

type Service struct {
	repo     Repository
	groups   GroupChecker
	observer AnswerObserver  // optional; nil = no SM-2 updates
	publish  PublishObserver // optional; nil = published versions not recorded
	// kinds — новые виды вопросов (несколько верных, впишите ответ) включены
	// флагом quiz_kinds: старые версии приложения их не покажут ученику.
	kinds bool
	// kinds2 — волна 1 (пропуски, порядок, пары), флаг quiz_kinds_v2.
	kinds2 bool
	audio  AudioFiles // nil — аудио к тестам недоступно
	// changes — сообщить группе, что опубликован или скрыт тест (живое
	// обновление списка у учеников); nil — только по запросу.
	changes GroupChanges
	// timer — лимит времени строгий: после срока ответы не принимаются.
	// Флаг quiz_timer: включать, когда приложение с отсчётом есть в Play,
	// иначе ученик со старой версией не видит таймер и теряет ответы.
	timer bool
	xp    XPAwarder // nil — без очков
}

// WithXP начисляет ученику очки за верные ответы в завершённом тесте.
func (s *Service) WithXP(x XPAwarder) *Service {
	s.xp = x
	return s
}

// WithAudio подключает записи к тестам (аудирование).
func (s *Service) WithAudio(a AudioFiles) *Service {
	s.audio = a
	return s
}

// GroupChanges — сообщить группе по сокету, что её задания изменились.
type GroupChanges interface {
	AssignmentsChanged(ctx context.Context, groupID uuid.UUID)
}

// WithChanges включает живое обновление списка у учеников при публикации.
func (s *Service) WithChanges(c GroupChanges) *Service {
	s.changes = c
	return s
}

var errAudioFile = domain.NewError("AUDIO_FILE_INVALID", "upload an audio file for this quiz first", domain.ErrValidation)

// SetAudio — прикрепить запись к черновику теста (fileID nil — убрать).
func (s *Service) SetAudio(ctx context.Context, quizID, teacherID uuid.UUID, fileID *uuid.UUID) (*domain.Quiz, error) {
	q, err := s.ownedQuiz(ctx, quizID, teacherID)
	if err != nil {
		return nil, err
	}
	if q.IsPublished {
		return nil, domain.ErrConflict // ученики уже проходят этот тест
	}
	if s.audio == nil {
		return nil, domain.ErrNotFound
	}
	if fileID != nil {
		f, err := s.audio.GetFile(ctx, *fileID)
		if err != nil {
			return nil, fmt.Errorf("quizzes.SetAudio file: %w", err)
		}
		if f == nil || f.OwnerID != teacherID || f.Purpose != domain.FilePurposeQuizAudio {
			return nil, errAudioFile
		}
		if err := s.audio.MarkAttached(ctx, f.ID); err != nil {
			return nil, err
		}
	}
	if err := s.repo.SetQuizAudio(ctx, quizID, fileID); err != nil {
		return nil, err
	}
	q.AudioFileID = fileID
	return q, nil
}

// AudioURL — временная ссылка на запись теста ("" — записи нет).
func (s *Service) AudioURL(ctx context.Context, q *domain.Quiz) (string, error) {
	if q.AudioFileID == nil || s.audio == nil {
		return "", nil
	}
	f, err := s.audio.GetFile(ctx, *q.AudioFileID)
	if err != nil || f == nil {
		return "", err
	}
	return s.audio.SignedURL(ctx, f)
}

// AttemptSecondsLeft — остаток времени попытки по часам сервера; nil — без лимита.
func (s *Service) AttemptSecondsLeft(ctx context.Context, a *domain.QuizAttempt) (*int, error) {
	q, err := s.repo.GetQuizByID(ctx, a.QuizID)
	if err != nil {
		return nil, fmt.Errorf("quizzes.AttemptSecondsLeft: %w", err)
	}
	if q == nil {
		return nil, nil
	}
	return SecondsLeft(q, a, time.Now()), nil
}

// WithTimer делает лимит времени строгим (флаг quiz_timer).
func (s *Service) WithTimer(on bool) *Service {
	s.timer = on
	return s
}

// timeGrace — запас после срока: ответы, отправленные в последнюю секунду,
// успевают дойти по медленному интернету.
const timeGrace = time.Minute

// deadline — до какого момента идёт попытка; ok=false — лимита нет.
func deadline(q *domain.Quiz, a *domain.QuizAttempt) (at time.Time, ok bool) {
	if q.TimeLimit == nil || *q.TimeLimit <= 0 {
		return time.Time{}, false
	}
	return a.StartedAt.Add(time.Duration(*q.TimeLimit) * time.Minute), true
}

// SecondsLeft — сколько секунд осталось у попытки; nil — лимита нет.
func SecondsLeft(q *domain.Quiz, a *domain.QuizAttempt, now time.Time) *int {
	end, ok := deadline(q, a)
	if !ok {
		return nil
	}
	left := max(0, int(end.Sub(now).Seconds()))
	return &left
}

// timeIsUp — срок вышел (с запасом), и лимит строгий.
func (s *Service) timeIsUp(q *domain.Quiz, a *domain.QuizAttempt, now time.Time) bool {
	end, ok := deadline(q, a)
	return s.timer && ok && now.After(end.Add(timeGrace))
}

// WithKindsV2 включает пропуски в тексте, порядок слов и пары при вставке.
func (s *Service) WithKindsV2(on bool) *Service {
	s.kinds2 = on
	return s
}

// WithKinds включает новые виды вопросов при вставке текстом.
func (s *Service) WithKinds(on bool) *Service {
	s.kinds = on
	return s
}

func NewService(repo Repository, groups GroupChecker, observer AnswerObserver) *Service {
	return &Service{repo: repo, groups: groups, observer: observer}
}

// SetObserver wires in the SM-2 observer after construction (breaks circular init order).
func (s *Service) SetObserver(o AnswerObserver) { s.observer = o }

// SetPublishObserver wires in the recorder of published quiz versions.
func (s *Service) SetPublishObserver(o PublishObserver) { s.publish = o }

// CreateQuiz creates a new quiz (teacher only, unpublished by default).
func (s *Service) CreateQuiz(ctx context.Context, teacherID, groupID uuid.UUID, req CreateQuizRequest) (*domain.Quiz, error) {
	g, err := s.groups.GetGroupByID(ctx, groupID)
	if err != nil {
		return nil, fmt.Errorf("quizzes.CreateQuiz fetch group: %w", err)
	}
	if g == nil {
		return nil, domain.ErrNotFound
	}
	if g.TeacherID != teacherID {
		return nil, domain.ErrForbidden
	}

	maxAttempts := req.MaxAttempts
	if maxAttempts == 0 {
		maxAttempts = 1
	}

	now := time.Now()
	q := &domain.Quiz{
		ID:          uuid.New(),
		GroupID:     groupID,
		TeacherID:   teacherID,
		Title:       strings.TrimSpace(req.Title),
		Description: req.Description,
		TimeLimit:   req.TimeLimit,
		MaxAttempts: maxAttempts,
		OpenAt:      req.OpenAt,
		CloseAt:     req.CloseAt,
		IsPublished: false,

		InstantFeedback: req.InstantFeedback,
		Shuffle:         req.Shuffle,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := s.repo.CreateQuiz(ctx, q); err != nil {
		return nil, fmt.Errorf("quizzes.CreateQuiz: %w", err)
	}
	return q, nil
}

// ListGroupQuizzes returns all quizzes for a group.
// Students only see published quizzes that are currently open.
func (s *Service) ListGroupQuizzes(ctx context.Context, groupID, callerID uuid.UUID, role domain.Role) ([]*domain.Quiz, error) {
	if err := s.assertVisible(ctx, groupID, callerID, role); err != nil {
		return nil, err
	}

	qs, err := s.repo.ListGroupQuizzes(ctx, groupID)
	if err != nil {
		return nil, fmt.Errorf("quizzes.ListGroupQuizzes: %w", err)
	}

	if role == domain.RoleTeacher {
		return qs, nil
	}

	// Students see only published quizzes.
	now := time.Now()
	var visible []*domain.Quiz
	for _, q := range qs {
		if !q.IsPublished {
			continue
		}
		if q.OpenAt != nil && now.Before(*q.OpenAt) {
			continue
		}
		if q.CloseAt != nil && now.After(*q.CloseAt) {
			continue
		}
		visible = append(visible, q)
	}
	return visible, nil
}

// GetQuiz returns quiz detail including questions.
// For students: options are returned without IsCorrect flag.
func (s *Service) GetQuiz(ctx context.Context, quizID, callerID uuid.UUID, role domain.Role) (*domain.Quiz, []*domain.Question, map[uuid.UUID][]*domain.Option, error) {
	q, err := s.repo.GetQuizByID(ctx, quizID)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("quizzes.GetQuiz: %w", err)
	}
	if q == nil {
		return nil, nil, nil, domain.ErrNotFound
	}

	if err := s.assertVisible(ctx, q.GroupID, callerID, role); err != nil {
		return nil, nil, nil, err
	}
	if role != domain.RoleTeacher && !q.IsPublished {
		return nil, nil, nil, domain.ErrForbidden
	}

	questions, err := s.repo.ListQuestions(ctx, quizID)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("quizzes.GetQuiz questions: %w", err)
	}

	optMap := make(map[uuid.UUID][]*domain.Option, len(questions))
	for _, qst := range questions {
		opts, err := s.repo.ListOptions(ctx, qst.ID)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("quizzes.GetQuiz options: %w", err)
		}
		optMap[qst.ID] = opts
	}
	return q, questions, optMap, nil
}

// AddQuestion adds a question to a quiz (teacher, quiz must be unpublished).
func (s *Service) AddQuestion(ctx context.Context, quizID, teacherID uuid.UUID, req CreateQuestionRequest) (*domain.Question, error) {
	q, err := s.repo.GetQuizByID(ctx, quizID)
	if err != nil {
		return nil, fmt.Errorf("quizzes.AddQuestion fetch: %w", err)
	}
	if q == nil {
		return nil, domain.ErrNotFound
	}
	if q.TeacherID != teacherID {
		return nil, domain.ErrForbidden
	}
	if q.IsPublished {
		return nil, domain.ErrConflict // can't edit published quiz
	}

	points := req.Points
	if points == 0 {
		points = 1
	}

	qst := &domain.Question{
		ID:          uuid.New(),
		QuizID:      quizID,
		Body:        strings.TrimSpace(req.Body),
		Explanation: req.Explanation,
		Position:    req.Position,
		Points:      points,
	}
	if err := s.repo.CreateQuestion(ctx, qst); err != nil {
		return nil, fmt.Errorf("quizzes.AddQuestion: %w", err)
	}
	return qst, nil
}

// AddOption adds an answer option to a question (teacher, quiz must be unpublished).
func (s *Service) AddOption(ctx context.Context, questionID, teacherID uuid.UUID, req CreateOptionRequest) (*domain.Option, error) {
	qst, err := s.repo.GetQuestion(ctx, questionID)
	if err != nil {
		return nil, fmt.Errorf("quizzes.AddOption fetch question: %w", err)
	}
	if qst == nil {
		return nil, domain.ErrNotFound
	}

	quiz, err := s.repo.GetQuizByID(ctx, qst.QuizID)
	if err != nil {
		return nil, fmt.Errorf("quizzes.AddOption fetch quiz: %w", err)
	}
	if quiz == nil || quiz.TeacherID != teacherID {
		return nil, domain.ErrForbidden
	}
	if quiz.IsPublished {
		return nil, domain.ErrConflict
	}

	o := &domain.Option{
		ID:         uuid.New(),
		QuestionID: questionID,
		Body:       strings.TrimSpace(req.Body),
		IsCorrect:  req.IsCorrect,
		Position:   req.Position,
	}
	if err := s.repo.CreateOption(ctx, o); err != nil {
		return nil, fmt.Errorf("quizzes.AddOption: %w", err)
	}
	return o, nil
}

// Publish toggles published state (teacher only).
func (s *Service) Publish(ctx context.Context, quizID, teacherID uuid.UUID, published bool) (*domain.Quiz, error) {
	q, err := s.repo.GetQuizByID(ctx, quizID)
	if err != nil {
		return nil, fmt.Errorf("quizzes.Publish fetch: %w", err)
	}
	if q == nil {
		return nil, domain.ErrNotFound
	}
	if q.TeacherID != teacherID {
		return nil, domain.ErrForbidden
	}

	if published {
		// Пустой тест ученик открывал и видел «Вопросов нет» с кнопкой «Начать».
		qs, err := s.repo.ListQuestions(ctx, quizID)
		if err != nil {
			return nil, fmt.Errorf("quizzes.Publish questions: %w", err)
		}
		if len(qs) == 0 {
			return nil, errQuizEmpty
		}
	}
	if err := s.repo.PublishQuiz(ctx, quizID, published); err != nil {
		return nil, fmt.Errorf("quizzes.Publish: %w", err)
	}
	q.IsPublished = published
	if s.changes != nil {
		s.changes.AssignmentsChanged(ctx, q.GroupID)
	}
	if published && s.publish != nil {
		if snap, err := s.snapshot(ctx, quizID); err == nil {
			s.publish.OnPublish(ctx, quizID, snap)
		} else {
			slog.WarnContext(ctx, "quizzes: publish snapshot", slog.String("quiz", quizID.String()), slog.Any("err", err))
		}
	}
	return q, nil
}

// snapshot — the quiz as students will see it, in the generator's JSON shape.
func (s *Service) snapshot(ctx context.Context, quizID uuid.UUID) ([]domain.QuizSnapshotQuestion, error) {
	qs, err := s.repo.ListQuestions(ctx, quizID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.QuizSnapshotQuestion, 0, len(qs))
	for _, q := range qs {
		opts, err := s.repo.ListOptions(ctx, q.ID)
		if err != nil {
			return nil, err
		}
		sq := domain.QuizSnapshotQuestion{Text: q.Body, Options: make([]domain.QuizSnapshotOption, 0, len(opts))}
		for _, o := range opts {
			sq.Options = append(sq.Options, domain.QuizSnapshotOption{Text: o.Body, IsCorrect: o.IsCorrect})
		}
		out = append(out, sq)
	}
	return out, nil
}

// StartAttempt begins a new quiz attempt for a student.
func (s *Service) StartAttempt(ctx context.Context, quizID, studentID uuid.UUID) (*domain.QuizAttempt, error) {
	q, err := s.repo.GetQuizByID(ctx, quizID)
	if err != nil {
		return nil, fmt.Errorf("quizzes.StartAttempt fetch: %w", err)
	}
	if q == nil || !q.IsPublished {
		return nil, domain.ErrNotFound
	}

	m, err := s.groups.GetMember(ctx, q.GroupID, studentID)
	if err != nil {
		return nil, fmt.Errorf("quizzes.StartAttempt member: %w", err)
	}
	if m == nil {
		return nil, domain.ErrForbidden
	}

	attempts, err := s.repo.ListAttempts(ctx, quizID, &studentID)
	if err != nil {
		return nil, fmt.Errorf("quizzes.StartAttempt attempts: %w", err)
	}
	// Начатая и не сданная попытка продолжается: закрыл приложение или
	// пропала сеть — вернулся к тому же тесту. Время идёт от её начала.
	for _, a := range attempts {
		if a.FinishedAt == nil {
			return a, nil
		}
	}
	if int16(len(attempts)) >= q.MaxAttempts {
		return nil, domain.ErrConflict // attempts exhausted
	}

	// Compute max score from questions.
	questions, err := s.repo.ListQuestions(ctx, quizID)
	if err != nil {
		return nil, fmt.Errorf("quizzes.StartAttempt questions: %w", err)
	}
	var maxScore int16
	for _, qst := range questions {
		maxScore += qst.Points
	}

	a := &domain.QuizAttempt{
		ID:        uuid.New(),
		QuizID:    quizID,
		StudentID: studentID,
		StartedAt: time.Now(),
		MaxScore:  maxScore,
	}
	if err := s.repo.CreateAttempt(ctx, a); err != nil {
		return nil, fmt.Errorf("quizzes.StartAttempt: %w", err)
	}
	return a, nil
}

// SubmitAttempt grades the attempt and saves student answers.
func (s *Service) SubmitAttempt(ctx context.Context, attemptID, studentID uuid.UUID, req SubmitAnswersRequest) (*SubmitAttemptResult, error) {
	attempt, err := s.repo.GetAttempt(ctx, attemptID)
	if err != nil {
		return nil, fmt.Errorf("quizzes.SubmitAttempt fetch: %w", err)
	}
	if attempt == nil {
		return nil, domain.ErrNotFound
	}
	if attempt.StudentID != studentID {
		return nil, domain.ErrForbidden
	}
	if attempt.FinishedAt != nil {
		return nil, domain.ErrConflict // already submitted
	}
	q, err := s.repo.GetQuizByID(ctx, attempt.QuizID)
	if err != nil {
		return nil, fmt.Errorf("quizzes.SubmitAttempt quiz: %w", err)
	}
	// После срока присланное не считается: иначе лимит обходится, если
	// не нажимать «Сдать». Остаются ответы, проверенные по ходу («ответ сразу»).
	if q != nil && s.timeIsUp(q, attempt, time.Now()) {
		req.Answers = nil
	}

	questions, err := s.repo.ListQuestions(ctx, attempt.QuizID)
	if err != nil {
		return nil, fmt.Errorf("quizzes.SubmitAttempt questions: %w", err)
	}

	var score int16
	var answers []*domain.StudentAnswer
	var resultItems []QuizResultItem

	// «Ответ сразу»: проверенные по ходу ответы главнее присланных — после
	// подсказки ответ не поменять.
	locked, err := s.repo.LockedAnswers(ctx, attemptID)
	if err != nil {
		return nil, fmt.Errorf("quizzes.SubmitAttempt locked: %w", err)
	}

	for _, qst := range questions {
		opts, err := s.repo.ListOptions(ctx, qst.ID)
		if err != nil {
			return nil, fmt.Errorf("quizzes.SubmitAttempt options: %w", err)
		}
		raw, ok := req.Answers[qst.ID.String()]
		if l, isLocked := locked[qst.ID]; isLocked {
			raw, ok = l, true
		}
		item, earned, answer := gradeQuestion(attemptID, qst, opts, raw, ok)
		score += earned
		if answer != nil {
			answers = append(answers, answer)
		}
		resultItems = append(resultItems, item)
	}

	// Notify AI layer for SM-2 updates (fire-and-forget, non-blocking).
	if s.observer != nil {
		for _, item := range resultItems {
			if item.Answered {
				s.observer.OnAnswer(ctx, attempt.StudentID, item.QuestionID, item.IsCorrect)
			}
		}
	}

	if len(answers) > 0 {
		if err := s.repo.SaveAnswers(ctx, answers); err != nil {
			return nil, fmt.Errorf("quizzes.SubmitAttempt save answers: %w", err)
		}
	}

	if err := s.repo.FinishAttempt(ctx, attemptID, score, attempt.MaxScore); err != nil {
		return nil, fmt.Errorf("quizzes.SubmitAttempt finish: %w", err)
	}

	s.awardQuizXP(ctx, attempt.StudentID, resultItems)

	attempt.Score = &score
	now := time.Now()
	attempt.FinishedAt = &now
	return &SubmitAttemptResult{Attempt: attempt, QuestionResults: resultItems}, nil
}

// awardQuizXP — очки за верные ответы; день засчитывается и без них.
// Ошибка не мешает сдать тест.
func (s *Service) awardQuizXP(ctx context.Context, studentID uuid.UUID, items []QuizResultItem) {
	if s.xp == nil {
		return
	}
	correct := 0
	for _, it := range items {
		if it.IsCorrect {
			correct++
		}
	}
	if err := s.xp.AwardXP(ctx, studentID, correct*domain.XPQuizCorrect, "quiz"); err != nil {
		slog.WarnContext(ctx, "award xp failed", slog.String("reason", "quiz"), slog.Any("err", err))
	}
}

// gradeQuestion проверяет ответ на один вопрос: одинаково для «Проверить»
// по ходу попытки и для итоговой отправки. answered=false — ответа нет.
func gradeQuestion(attemptID uuid.UUID, qst *domain.Question, opts []*domain.Option, raw string, answered bool) (QuizResultItem, int16, *domain.StudentAnswer) {
	item := QuizResultItem{
		QuestionID:   qst.ID,
		QuestionBody: qst.Body,
		Points:       qst.Points,
		Explanation:  qst.Explanation,
		Kind:         kindOrSingle(qst.Kind),
	}
	for _, o := range opts {
		if o.IsCorrect {
			cid := o.ID
			item.CorrectOptionID = &cid
			break
		}
	}
	item.CorrectBody = correctText(item.Kind, opts)
	if !answered {
		return item, 0, nil
	}
	ans := checkAnswer(item.Kind, raw, opts)
	if ans == nil {
		return item, 0, nil
	}
	item.Answered = true
	item.IsCorrect = ans.correct
	item.Almost = ans.almost
	item.SelectedOptionID = ans.optionID
	item.SelectedBody = &ans.body
	// Пропуски и пары — балл за каждый верный; остальное — всё или ничего.
	var earned int16
	switch {
	case partialKind(item.Kind):
		earned = min(ans.earned, qst.Points)
	case ans.correct:
		earned = qst.Points
	}
	item.Earned = earned
	correct := ans.correct
	return item, earned, &domain.StudentAnswer{
		AttemptID: attemptID, QuestionID: qst.ID,
		OptionID: ans.optionID, AnswerText: ans.text, IsCorrect: &correct,
	}
}

var errNoInstantFeedback = domain.NewError("NO_INSTANT_FEEDBACK", "this quiz shows answers only at the end", domain.ErrForbidden)

// errTimeUp — лимит времени вышел: проверять ответы больше нельзя, только сдать.
var errTimeUp = domain.NewError("TIME_UP", "time is up", domain.ErrConflict)

// CheckAnswer — «Проверить» один вопрос по ходу попытки (тест с ответом
// сразу). Первый проверенный ответ фиксируется: повторная проверка вернёт
// его же, а при отправке попытки он заменит присланный.
func (s *Service) CheckAnswer(ctx context.Context, attemptID, studentID uuid.UUID, req CheckAnswerRequest) (*QuizResultItem, error) {
	attempt, err := s.repo.GetAttempt(ctx, attemptID)
	if err != nil {
		return nil, fmt.Errorf("quizzes.CheckAnswer attempt: %w", err)
	}
	if attempt == nil {
		return nil, domain.ErrNotFound
	}
	if attempt.StudentID != studentID {
		return nil, domain.ErrForbidden
	}
	if attempt.FinishedAt != nil {
		return nil, domain.ErrConflict
	}
	q, err := s.repo.GetQuizByID(ctx, attempt.QuizID)
	if err != nil {
		return nil, fmt.Errorf("quizzes.CheckAnswer quiz: %w", err)
	}
	if q == nil || !q.InstantFeedback {
		return nil, errNoInstantFeedback
	}
	if s.timeIsUp(q, attempt, time.Now()) {
		return nil, errTimeUp
	}
	qst, err := s.repo.GetQuestion(ctx, req.QuestionID)
	if err != nil {
		return nil, fmt.Errorf("quizzes.CheckAnswer question: %w", err)
	}
	if qst == nil || qst.QuizID != attempt.QuizID {
		return nil, domain.ErrNotFound
	}
	opts, err := s.repo.ListOptions(ctx, qst.ID)
	if err != nil {
		return nil, fmt.Errorf("quizzes.CheckAnswer options: %w", err)
	}
	if checkAnswer(kindOrSingle(qst.Kind), req.Answer, opts) == nil {
		return nil, domain.NewError("EMPTY_ANSWER", "answer the question first", domain.ErrValidation)
	}
	answer, err := s.repo.LockCheck(ctx, attemptID, qst.ID, req.Answer)
	if err != nil {
		return nil, err
	}
	item, _, _ := gradeQuestion(attemptID, qst, opts, answer, true)
	return &item, nil
}

func (s *Service) assertVisible(ctx context.Context, groupID, callerID uuid.UUID, role domain.Role) error {
	g, err := s.groups.GetGroupByID(ctx, groupID)
	if err != nil {
		return fmt.Errorf("assertVisible: %w", err)
	}
	if g == nil {
		return domain.ErrNotFound
	}
	if role == domain.RoleTeacher {
		if g.TeacherID != callerID {
			return domain.ErrForbidden
		}
		return nil
	}
	m, err := s.groups.GetMember(ctx, groupID, callerID)
	if err != nil {
		return fmt.Errorf("assertVisible: %w", err)
	}
	if m == nil {
		return domain.ErrForbidden
	}
	return nil
}

// ownedQuiz — тест этого репетитора.
func (s *Service) ownedQuiz(ctx context.Context, quizID, teacherID uuid.UUID) (*domain.Quiz, error) {
	q, err := s.repo.GetQuizByID(ctx, quizID)
	if err != nil {
		return nil, fmt.Errorf("quizzes.ownedQuiz: %w", err)
	}
	if q == nil {
		return nil, domain.ErrNotFound
	}
	if q.TeacherID != teacherID {
		return nil, domain.ErrForbidden
	}
	return q, nil
}

var errQuizEmpty = domain.NewError("QUIZ_EMPTY", "add questions before publishing", domain.ErrValidation)

var errImportProblems = domain.NewError("QUIZ_IMPORT_PROBLEMS", "fix the marked questions before saving", domain.ErrValidation)

// Import разбирает вставленный текст. DryRun — только черновик для проверки;
// иначе вопросы дописываются в тест, но только если в разборе нет проблем:
// неверный ключ ответа хуже, чем ещё одна правка текста.
func (s *Service) Import(ctx context.Context, quizID, teacherID uuid.UUID, req ImportRequest) (*ImportResponse, error) {
	q, err := s.ownedQuiz(ctx, quizID, teacherID)
	if err != nil {
		return nil, err
	}
	parsed := ParseQuizText(req.Text)
	if !s.kinds {
		for i := range parsed {
			switch parsed[i].Kind {
			case domain.QuestionMultiple: // так это и называлось до видов вопросов
				parsed[i].Problems = appendOnce(parsed[i].Problems, problemManyCorrect)
			case domain.QuestionText:
				parsed[i].Problems = appendOnce(parsed[i].Problems, problemKindOff)
			}
		}
	}
	if !s.kinds2 {
		for i := range parsed {
			switch parsed[i].Kind {
			case domain.QuestionCloze, domain.QuestionOrder, domain.QuestionMatch:
				parsed[i].Problems = appendOnce(parsed[i].Problems, problemKindOff)
			}
		}
	}
	resp := &ImportResponse{Questions: parsed}
	if req.DryRun {
		return resp, nil
	}
	if q.IsPublished {
		return nil, domain.ErrConflict
	}
	if len(parsed) == 0 {
		return nil, errImportProblems
	}
	for _, pq := range parsed {
		if len(pq.Problems) > 0 {
			return nil, errImportProblems
		}
	}
	existing, err := s.repo.ListQuestions(ctx, quizID)
	if err != nil {
		return nil, fmt.Errorf("quizzes.Import list: %w", err)
	}
	pos := int16(len(existing))
	for _, pq := range parsed {
		qst := &domain.Question{ID: uuid.New(), QuizID: quizID, Body: pq.Body, Position: pos, Points: QuestionPoints(pq), Kind: pq.Kind}
		if err := s.repo.CreateQuestion(ctx, qst); err != nil {
			return nil, fmt.Errorf("quizzes.Import question: %w", err)
		}
		for i, o := range pq.Options {
			opt := &domain.Option{ID: uuid.New(), QuestionID: qst.ID, Body: o.Body, IsCorrect: o.IsCorrect, Position: int16(i)}
			if o.Blank > 0 {
				b := int16(o.Blank)
				opt.Blank = &b
			}
			if o.Match != "" {
				m := o.Match
				opt.Match = &m
			}
			if err := s.repo.CreateOption(ctx, opt); err != nil {
				return nil, fmt.Errorf("quizzes.Import option: %w", err)
			}
		}
		pos++
		resp.Added++
	}
	return resp, nil
}

// MyAttempts — попытки ученика в тесте, который он может видеть.
func (s *Service) MyAttempts(ctx context.Context, quizID, studentID uuid.UUID) ([]AttemptResponse, error) {
	attempts, err := s.repo.ListAttempts(ctx, quizID, &studentID)
	if err != nil {
		return nil, err
	}
	out := make([]AttemptResponse, 0, len(attempts))
	for _, a := range attempts {
		out = append(out, attemptToResponse(a))
	}
	return out, nil
}

// Stats — сводка по тесту для репетитора.
func (s *Service) Stats(ctx context.Context, quizID, teacherID uuid.UUID) (*StatsResponse, error) {
	q, err := s.ownedQuiz(ctx, quizID, teacherID)
	if err != nil {
		return nil, err
	}
	students, err := s.repo.StudentResults(ctx, quizID)
	if err != nil {
		return nil, err
	}
	questions, err := s.repo.QuestionStats(ctx, quizID)
	if err != nil {
		return nil, err
	}
	total, err := s.repo.CountGroupStudents(ctx, q.GroupID)
	if err != nil {
		return nil, err
	}
	attempts, err := s.repo.ListAttempts(ctx, quizID, nil)
	if err != nil {
		return nil, err
	}
	byStudent := map[uuid.UUID][]AttemptResponse{}
	for _, a := range attempts {
		byStudent[a.StudentID] = append(byStudent[a.StudentID], attemptToResponse(a))
	}
	for i := range students {
		students[i].History = byStudent[students[i].StudentID]
	}
	resp := &StatsResponse{GroupStudents: total, Students: students, Questions: questions}
	if resp.Students == nil {
		resp.Students = []StudentResult{}
	}
	if resp.Questions == nil {
		resp.Questions = []QuestionStat{}
	}
	var sum float64
	n := 0
	for _, st := range students {
		if st.MaxScore > 0 {
			sum += float64(st.Best) * 100 / float64(st.MaxScore)
			n++
		}
	}
	if n > 0 {
		avg := sum / float64(n)
		resp.AveragePercent = &avg
	}
	return resp, nil
}

package live

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/features/grades"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/features/quizzes"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/features/realtime"
)

// Quizzes — тест и его вопросы (модуль quizzes).
type Quizzes interface {
	GetQuizByID(ctx context.Context, id uuid.UUID) (*domain.Quiz, error)
	ListQuestions(ctx context.Context, quizID uuid.UUID) ([]*domain.Question, error)
	ListOptions(ctx context.Context, questionID uuid.UUID) ([]*domain.Option, error)
}

// Groups — группа и её ученики.
type Groups interface {
	GetGroupByID(ctx context.Context, id uuid.UUID) (*domain.Group, error)
	ListMembers(ctx context.Context, groupID uuid.UUID) ([]*domain.GroupMemberDetail, error)
}

// Publisher — события в приложения (realtime.Hub).
type Publisher interface {
	PublishGroup(ctx context.Context, groupID uuid.UUID, e realtime.Event)
	PublishUser(ctx context.Context, userID uuid.UUID, e realtime.Event)
}

// Gradebook — оценка в журнал (grades).
type Gradebook interface {
	CreateGrade(ctx context.Context, teacherID, groupID uuid.UUID, req grades.CreateGradeRequest) (*domain.Grade, error)
}

// XPAwarder — очки ученику за занятие (модуль ai).
type XPAwarder interface {
	AwardXP(ctx context.Context, studentID uuid.UUID, amount int, reason string) error
}

// Repository — история игр.
type Repository interface {
	CreateSession(ctx context.Context, s *domain.LiveSession) error
	SaveAnswer(ctx context.Context, sessionID, questionID, studentID uuid.UUID, a domain.LiveAnswer) error
	EndSession(ctx context.Context, id uuid.UUID, at time.Time) error
	MarkSaved(ctx context.Context, id uuid.UUID, at time.Time) error
}

// Живой тест — только вопросы с выбором: на скорость с телефона вписывать
// неудобно (docs/design/LIVE-QUIZ.md, раздел 3).
var liveKinds = map[string]bool{domain.QuestionSingle: true, domain.QuestionMultiple: true}

// keepEnded — сколько игра живёт в памяти после конца: посмотреть итоги и
// сохранить в журнал.
const keepEnded = 2 * time.Hour

var (
	errNoLiveQuestions = domain.NewError("LIVE_NO_QUESTIONS", "no choice questions for a live quiz", domain.ErrValidation)
	errLimit           = domain.NewError("VALIDATION", "seconds must be 10, 20, 30 or 60", domain.ErrValidation)
)

// session — игра с данными для рассылки.
type session struct {
	mu        sync.Mutex
	meta      domain.LiveSession
	title     string
	questions []*domain.Question
	options   [][]*domain.Option
	game      *Game
	timer     *time.Timer
	answers   map[uuid.UUID]int // верных ответов у ученика — для журнала и XP
}

type Service struct {
	repo    Repository
	quizzes Quizzes
	groups  Groups
	pub     Publisher
	grades  Gradebook
	xp      XPAwarder
	now     func() time.Time

	mu       sync.Mutex
	sessions map[uuid.UUID]*session
}

func NewService(repo Repository, q Quizzes, g Groups, pub Publisher, gb Gradebook, xp XPAwarder) *Service {
	return &Service{repo: repo, quizzes: q, groups: g, pub: pub, grades: gb, xp: xp, now: time.Now, sessions: map[uuid.UUID]*session{}}
}

// Create — репетитор запускает опубликованный тест вживую.
func (s *Service) Create(ctx context.Context, teacherID, groupID, quizID uuid.UUID, seconds int, showRanking bool) (*domain.LiveSession, error) {
	if seconds != 10 && seconds != 20 && seconds != 30 && seconds != 60 {
		return nil, errLimit
	}
	g, err := s.groups.GetGroupByID(ctx, groupID)
	if err != nil {
		return nil, fmt.Errorf("live.Create group: %w", err)
	}
	if g == nil {
		return nil, domain.ErrNotFound
	}
	if g.TeacherID != teacherID {
		return nil, domain.ErrForbidden
	}
	q, err := s.quizzes.GetQuizByID(ctx, quizID)
	if err != nil {
		return nil, fmt.Errorf("live.Create quiz: %w", err)
	}
	if q == nil || q.GroupID != groupID || !q.IsPublished {
		return nil, domain.ErrNotFound
	}
	all, err := s.quizzes.ListQuestions(ctx, quizID)
	if err != nil {
		return nil, fmt.Errorf("live.Create questions: %w", err)
	}
	sess := &session{title: q.Title, answers: map[uuid.UUID]int{}}
	var game []Question
	for _, qst := range all {
		kind := qst.Kind
		if kind == "" {
			kind = domain.QuestionSingle
		}
		if !liveKinds[kind] {
			continue
		}
		opts, err := s.quizzes.ListOptions(ctx, qst.ID)
		if err != nil {
			return nil, fmt.Errorf("live.Create options: %w", err)
		}
		sess.questions = append(sess.questions, qst)
		sess.options = append(sess.options, opts)
		game = append(game, Question{ID: qst.ID, Check: func(raw string) bool { return quizzes.IsCorrect(kind, raw, opts) }})
	}
	if len(game) == 0 {
		return nil, errNoLiveQuestions
	}
	sess.meta = domain.LiveSession{
		ID: uuid.New(), GroupID: groupID, QuizID: quizID, TeacherID: teacherID,
		QuestionSeconds: seconds, ShowRanking: showRanking, StartedAt: s.now(),
	}
	sess.game = NewGame(game, time.Duration(seconds)*time.Second)
	if err := s.repo.CreateSession(ctx, &sess.meta); err != nil {
		return nil, err
	}
	// Начал заново, не закончив прежнюю (вышел, передумал) — прежняя
	// заканчивается: иначе в группе две игры и ученик попадает в брошенную.
	s.mu.Lock()
	var open []*session
	for _, old := range s.sessions {
		if old.meta.GroupID == groupID && old.meta.EndedAt == nil {
			open = append(open, old)
		}
	}
	s.sessions[sess.meta.ID] = sess
	s.mu.Unlock()
	for _, old := range open {
		old.mu.Lock()
		if old.game.Phase != PhaseEnded {
			if old.timer != nil {
				old.timer.Stop()
			}
			old.game.End()
			s.finish(ctx, old)
		}
		old.mu.Unlock()
	}
	s.pub.PublishGroup(ctx, groupID, realtime.Event{Type: "live.started", GroupID: groupID.String(),
		Data: map[string]any{"session_id": sess.meta.ID, "title": q.Title}})
	return &sess.meta, nil
}

// get — игра и проверка, что пользователь в её группе.
func (s *Service) get(ctx context.Context, id, userID uuid.UUID) (*session, bool, error) {
	s.mu.Lock()
	sess := s.sessions[id]
	s.mu.Unlock()
	if sess == nil {
		return nil, false, domain.ErrNotFound
	}
	if sess.meta.TeacherID == userID {
		return sess, true, nil
	}
	members, err := s.groups.ListMembers(ctx, sess.meta.GroupID)
	if err != nil {
		return nil, false, fmt.Errorf("live members: %w", err)
	}
	for _, m := range members {
		if m.StudentID == userID {
			return sess, false, nil
		}
	}
	return nil, false, domain.ErrForbidden
}

// Join — ученик входит в игру; имя — из состава группы.
func (s *Service) Join(ctx context.Context, id, studentID uuid.UUID) (*Snapshot, error) {
	sess, owner, err := s.get(ctx, id, studentID)
	if err != nil {
		return nil, err
	}
	if owner {
		return nil, domain.ErrForbidden // ведёт игру, а не играет
	}
	members, err := s.groups.ListMembers(ctx, sess.meta.GroupID)
	if err != nil {
		return nil, fmt.Errorf("live.Join members: %w", err)
	}
	name := ""
	for _, m := range members {
		if m.StudentID == studentID {
			name = firstName(m.Name)
		}
	}
	sess.mu.Lock()
	defer sess.mu.Unlock()
	sess.game.Join(studentID, name)
	s.pub.PublishUser(ctx, sess.meta.TeacherID, realtime.Event{Type: "live.lobby", Data: sess.lobby()})
	return sess.snapshot(studentID, false, s.now()), nil
}

// Next — первый или следующий вопрос; после последнего — конец.
func (s *Service) Next(ctx context.Context, id, teacherID uuid.UUID) error {
	sess, owner, err := s.get(ctx, id, teacherID)
	if err != nil {
		return err
	}
	if !owner {
		return domain.ErrForbidden
	}
	sess.mu.Lock()
	defer sess.mu.Unlock()
	if err := sess.game.Next(s.now()); err != nil {
		return domain.ErrConflict
	}
	if sess.game.Phase == PhaseEnded {
		s.finish(ctx, sess)
		return nil
	}
	idx := sess.game.Index
	sess.timer = time.AfterFunc(sess.game.Limit, func() {
		sess.mu.Lock()
		defer sess.mu.Unlock()
		if sess.game.Phase == PhaseQuestion && sess.game.Index == idx {
			s.reveal(context.Background(), sess)
		}
	})
	s.pub.PublishGroup(ctx, sess.meta.GroupID, realtime.Event{Type: "live.question", GroupID: sess.meta.GroupID.String(), Data: sess.question(s.now())})
	return nil
}

// Answer — ответ ученика. Ответили все — вопрос закрывается раньше.
func (s *Service) Answer(ctx context.Context, id, studentID uuid.UUID, raw string) error {
	sess, owner, err := s.get(ctx, id, studentID)
	if err != nil {
		return err
	}
	if owner {
		return domain.ErrForbidden
	}
	sess.mu.Lock()
	defer sess.mu.Unlock()
	a, err := sess.game.Answer(studentID, raw, s.now())
	if err != nil {
		return domain.NewError("LIVE_ANSWER", err.Error(), domain.ErrConflict)
	}
	qid := sess.game.Questions[sess.game.Index].ID
	if err := s.repo.SaveAnswer(ctx, sess.meta.ID, qid, studentID, domain.LiveAnswer{
		Answer: raw, IsCorrect: a.Correct, Points: a.Points, AnsweredMs: int(a.After.Milliseconds()),
	}); err != nil {
		slog.WarnContext(ctx, "live: save answer", slog.Any("err", err))
	}
	if a.Correct {
		sess.answers[studentID]++
	}
	s.pub.PublishUser(ctx, sess.meta.TeacherID, realtime.Event{Type: "live.answered",
		Data: map[string]int{"answered": len(sess.game.Answers[sess.game.Index]), "players": len(sess.game.Players)}})
	if sess.game.AllAnswered() {
		s.reveal(ctx, sess)
	}
	return nil
}

// Reveal — репетитор закрывает вопрос раньше времени.
func (s *Service) Reveal(ctx context.Context, id, teacherID uuid.UUID) error {
	sess, owner, err := s.get(ctx, id, teacherID)
	if err != nil {
		return err
	}
	if !owner {
		return domain.ErrForbidden
	}
	sess.mu.Lock()
	defer sess.mu.Unlock()
	if sess.game.Phase != PhaseQuestion {
		return domain.ErrConflict
	}
	s.reveal(ctx, sess)
	return nil
}

// reveal: правильный ответ и распределение — всем; очки и место — каждому
// только своё. Вызывается под sess.mu.
func (s *Service) reveal(ctx context.Context, sess *session) {
	if sess.timer != nil {
		sess.timer.Stop()
	}
	if err := sess.game.Reveal(); err != nil {
		return
	}
	s.pub.PublishGroup(ctx, sess.meta.GroupID, realtime.Event{Type: "live.reveal", GroupID: sess.meta.GroupID.String(), Data: sess.reveal()})
	for id, p := range sess.game.Players {
		a := sess.game.Answers[sess.game.Index][id]
		s.pub.PublishUser(ctx, id, realtime.Event{Type: "live.you", Data: map[string]any{
			"correct": a.Correct, "points": a.Points, "score": p.Score, "place": sess.game.Place(id), "players": len(sess.game.Players),
		}})
	}
}

// End — репетитор заканчивает игру досрочно.
func (s *Service) End(ctx context.Context, id, teacherID uuid.UUID) error {
	sess, owner, err := s.get(ctx, id, teacherID)
	if err != nil {
		return err
	}
	if !owner {
		return domain.ErrForbidden
	}
	sess.mu.Lock()
	defer sess.mu.Unlock()
	if sess.game.Phase == PhaseEnded {
		return domain.ErrConflict // уже закончена: второй раз не начислять XP
	}
	if sess.timer != nil {
		sess.timer.Stop()
	}
	sess.game.End()
	s.finish(ctx, sess)
	return nil
}

// finish — конец игры: история, XP за верные, итоги всем, уборка из памяти
// через keepEnded. Вызывается под sess.mu.
func (s *Service) finish(ctx context.Context, sess *session) {
	at := s.now()
	if err := s.repo.EndSession(ctx, sess.meta.ID, at); err != nil {
		slog.WarnContext(ctx, "live: end session", slog.Any("err", err))
	}
	sess.meta.EndedAt = &at
	if s.xp != nil {
		for id, n := range sess.answers {
			if err := s.xp.AwardXP(ctx, id, n*domain.XPQuizCorrect, "live"); err != nil {
				slog.WarnContext(ctx, "award xp failed", slog.String("reason", "live"), slog.Any("err", err))
			}
		}
	}
	s.pub.PublishGroup(ctx, sess.meta.GroupID, realtime.Event{Type: "live.ended", GroupID: sess.meta.GroupID.String(), Data: sess.leaders()})
	time.AfterFunc(keepEnded, func() {
		s.mu.Lock()
		delete(s.sessions, sess.meta.ID)
		s.mu.Unlock()
	})
}

// Save — «Сохранить в журнал»: процент верных — оценкой каждому игравшему.
func (s *Service) Save(ctx context.Context, id, teacherID uuid.UUID) error {
	sess, owner, err := s.get(ctx, id, teacherID)
	if err != nil {
		return err
	}
	if !owner {
		return domain.ErrForbidden
	}
	sess.mu.Lock()
	defer sess.mu.Unlock()
	if sess.game.Phase != PhaseEnded {
		return domain.NewError("LIVE_NOT_ENDED", "finish the game first", domain.ErrConflict)
	}
	if sess.meta.SavedAt != nil {
		return domain.NewError("LIVE_SAVED", "already in the gradebook", domain.ErrConflict)
	}
	total := float64(len(sess.game.Questions))
	for pid := range sess.game.Players {
		pct := float64(sess.answers[pid]) * 100 / total
		if _, err := s.grades.CreateGrade(ctx, teacherID, sess.meta.GroupID, grades.CreateGradeRequest{
			StudentID: pid, Subject: "Живой тест: " + sess.title, Value: &pct, MaxValue: 100,
		}); err != nil {
			return fmt.Errorf("live.Save grade: %w", err)
		}
	}
	at := s.now()
	if err := s.repo.MarkSaved(ctx, sess.meta.ID, at); err != nil {
		return err
	}
	sess.meta.SavedAt = &at
	return nil
}

// Active — идущая игра группы (не законченная); nil — нет. Ученик, пропустивший
// событие о начале, находит игру так, открыв группу.
func (s *Service) Active(ctx context.Context, groupID, userID uuid.UUID) (*domain.LiveSession, error) {
	s.mu.Lock()
	var found *session
	for _, sess := range s.sessions {
		if sess.meta.GroupID == groupID && sess.meta.EndedAt == nil {
			found = sess
		}
	}
	s.mu.Unlock()
	if found == nil {
		return nil, nil
	}
	if _, _, err := s.get(ctx, found.meta.ID, userID); err != nil {
		return nil, err
	}
	meta := found.meta
	return &meta, nil
}

// State — снимок игры: при открытии экрана и после переподключения.
func (s *Service) State(ctx context.Context, id, userID uuid.UUID) (*Snapshot, error) {
	sess, owner, err := s.get(ctx, id, userID)
	if err != nil {
		return nil, err
	}
	sess.mu.Lock()
	defer sess.mu.Unlock()
	return sess.snapshot(userID, owner, s.now()), nil
}

func firstName(full string) string {
	for i, r := range full {
		if r == ' ' {
			return full[:i]
		}
	}
	return full
}

// Package live — живой тест на уроке: вопрос на общем экране, ученики
// отвечают с телефонов (docs/design/LIVE-QUIZ.md).
// game.go — ход игры без сети и базы: лобби → вопрос → итог вопроса → …
// → конец. Часы подаются снаружи, поэтому всё проверяется в тестах.
package live

import (
	"errors"
	"math"
	"sort"
	"time"

	"github.com/google/uuid"
)

// Phase — где сейчас игра.
type Phase string

const (
	PhaseLobby    Phase = "lobby"    // ученики подключаются
	PhaseQuestion Phase = "question" // идёт вопрос, принимаются ответы
	PhaseReveal   Phase = "reveal"   // правильный ответ и итоги вопроса
	PhaseEnded    Phase = "ended"
)

var (
	errWrongPhase   = errors.New("live: not now")
	errNotJoined    = errors.New("live: student did not join")
	errAlreadyAnswd = errors.New("live: already answered")
	errTimeUp       = errors.New("live: time is up")
)

// Question — вопрос игры; Check решает, верен ли ответ (правила видов
// вопросов — в quizzes).
type Question struct {
	ID    uuid.UUID
	Check func(raw string) bool
}

// Player — ученик в игре.
type Player struct {
	ID    uuid.UUID
	Name  string
	Score int
}

// Answer — ответ ученика на вопрос.
type Answer struct {
	Raw     string
	Correct bool
	Points  int
	After   time.Duration // от начала вопроса
}

// Game — одна игра. Не потокобезопасна: сервис держит её под своей блокировкой.
type Game struct {
	Questions []Question
	Limit     time.Duration // время на вопрос

	Phase     Phase
	Index     int // текущий вопрос
	StartedAt time.Time
	Players   map[uuid.UUID]*Player
	Answers   []map[uuid.UUID]Answer // по вопросам
}

func NewGame(qs []Question, limit time.Duration) *Game {
	return &Game{
		Questions: qs, Limit: limit, Phase: PhaseLobby,
		Players: map[uuid.UUID]*Player{},
		Answers: make([]map[uuid.UUID]Answer, len(qs)),
	}
}

// Join — ученик в игре; повторный вход (переподключился) ничего не меняет.
// Войти можно и посреди игры — с нулём очков.
func (g *Game) Join(id uuid.UUID, name string) {
	if _, ok := g.Players[id]; !ok && g.Phase != PhaseEnded {
		g.Players[id] = &Player{ID: id, Name: name}
	}
}

// Next — следующий вопрос (из лобби — первый). После последнего — конец.
func (g *Game) Next(now time.Time) error {
	switch g.Phase {
	case PhaseLobby:
		g.Index = 0
	case PhaseReveal:
		g.Index++
	default:
		return errWrongPhase
	}
	if g.Index >= len(g.Questions) {
		g.Phase = PhaseEnded
		return nil
	}
	g.Phase, g.StartedAt = PhaseQuestion, now
	g.Answers[g.Index] = map[uuid.UUID]Answer{}
	return nil
}

// Deadline — когда кончается время текущего вопроса.
func (g *Game) Deadline() time.Time { return g.StartedAt.Add(g.Limit) }

// Points — очки за верный ответ: 1000 сразу, 500 в последний
// миг, между ними — по прямой.
func Points(after, limit time.Duration) int {
	f := float64(after) / float64(limit)
	return int(math.Round(1000 * (1 - min(max(f, 0), 1)/2)))
}

// Answer — ответ ученика; время считает сервер.
func (g *Game) Answer(student uuid.UUID, raw string, now time.Time) (Answer, error) {
	if g.Phase != PhaseQuestion {
		return Answer{}, errWrongPhase
	}
	p, ok := g.Players[student]
	if !ok {
		return Answer{}, errNotJoined
	}
	if now.After(g.Deadline()) {
		return Answer{}, errTimeUp
	}
	answers := g.Answers[g.Index]
	if _, done := answers[student]; done {
		return Answer{}, errAlreadyAnswd
	}
	a := Answer{Raw: raw, After: now.Sub(g.StartedAt)}
	if g.Questions[g.Index].Check(raw) {
		a.Correct, a.Points = true, Points(a.After, g.Limit)
		p.Score += a.Points
	}
	answers[student] = a
	return a, nil
}

// AllAnswered — ответили все в игре: вопрос можно закрыть раньше.
func (g *Game) AllAnswered() bool {
	return g.Phase == PhaseQuestion && len(g.Answers[g.Index]) >= len(g.Players)
}

// Reveal закрывает вопрос: время вышло, ответили все или репетитор нажал.
func (g *Game) Reveal() error {
	if g.Phase != PhaseQuestion {
		return errWrongPhase
	}
	g.Phase = PhaseReveal
	return nil
}

// End — досрочный конец.
func (g *Game) End() { g.Phase = PhaseEnded }

// Ranking — игроки по очкам (при равенстве — по имени, чтобы порядок был
// стабильным).
func (g *Game) Ranking() []*Player {
	out := make([]*Player, 0, len(g.Players))
	for _, p := range g.Players {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		return out[i].Name < out[j].Name
	})
	return out
}

// Place — место ученика (с 1); 0 — его нет в игре.
func (g *Game) Place(student uuid.UUID) int {
	for i, p := range g.Ranking() {
		if p.ID == student {
			return i + 1
		}
	}
	return 0
}

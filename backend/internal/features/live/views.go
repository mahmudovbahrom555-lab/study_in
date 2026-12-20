package live

import (
	"time"

	"github.com/google/uuid"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
)

// Что видят экраны. Правильные ответы уходят только в итоге вопроса.

type optionView struct {
	ID   uuid.UUID `json:"id"`
	Body string    `json:"body"`
}

type questionView struct {
	Index       int          `json:"index"` // с 0
	Total       int          `json:"total"`
	QuestionID  uuid.UUID    `json:"question_id"`
	Body        string       `json:"body"`
	Kind        string       `json:"kind"`
	Options     []optionView `json:"options"`
	SecondsLeft int          `json:"seconds_left"` // по часам сервера
}

type revealView struct {
	QuestionID uuid.UUID         `json:"question_id"`
	Correct    []uuid.UUID       `json:"correct"`
	Picks      map[uuid.UUID]int `json:"picks"` // сколько выбрали каждый вариант
	Leaders    []leaderView      `json:"leaders,omitempty"`
}

type leaderView struct {
	Name  string `json:"name"`
	Score int    `json:"score"`
}

// Snapshot — игра целиком для открывшего экран (переподключился — то же).
type Snapshot struct {
	Session  domain.LiveSession `json:"session"`
	Title    string             `json:"title"`
	Phase    Phase              `json:"phase"`
	Players  []string           `json:"players,omitempty"` // репетитору — лобби
	Question *questionView      `json:"question,omitempty"`
	Reveal   *revealView        `json:"reveal,omitempty"`
	MyScore  int                `json:"my_score,omitempty"`
	MyPlace  int                `json:"my_place,omitempty"`
	Answered bool               `json:"answered,omitempty"` // ученик уже ответил на текущий
	// AnsweredCount — репетитору: сколько ответили на текущий вопрос.
	AnsweredCount int `json:"answered_count,omitempty"`
}

// Методы ниже вызываются под sess.mu.

func (sess *session) lobby() map[string]any {
	names := make([]string, 0, len(sess.game.Players))
	for _, p := range sess.game.Ranking() {
		names = append(names, p.Name)
	}
	return map[string]any{"players": names}
}

func (sess *session) question(now time.Time) *questionView {
	g := sess.game
	q := sess.questions[g.Index]
	opts := make([]optionView, len(sess.options[g.Index]))
	for i, o := range sess.options[g.Index] {
		opts[i] = optionView{ID: o.ID, Body: o.Body}
	}
	kind := q.Kind
	if kind == "" {
		kind = domain.QuestionSingle
	}
	left := int(g.Deadline().Sub(now).Round(time.Second).Seconds())
	return &questionView{Index: g.Index, Total: len(g.Questions), QuestionID: q.ID, Body: q.Body,
		Kind: kind, Options: opts, SecondsLeft: max(left, 0)}
}

func (sess *session) reveal() *revealView {
	g := sess.game
	v := &revealView{QuestionID: g.Questions[g.Index].ID, Picks: map[uuid.UUID]int{}}
	for _, o := range sess.options[g.Index] {
		if o.IsCorrect {
			v.Correct = append(v.Correct, o.ID)
		}
	}
	for _, a := range g.Answers[g.Index] {
		for _, id := range splitIDs(a.Raw) {
			v.Picks[id]++
		}
	}
	v.Leaders = sess.leaders()
	return v
}

// leaders — первые 3 на общем экране, если репетитор не выключил рейтинг;
// остальные видят своё место только у себя (решение владельца 2026-12-20).
func (sess *session) leaders() []leaderView {
	if !sess.meta.ShowRanking {
		return nil
	}
	var out []leaderView
	for i, p := range sess.game.Ranking() {
		if i == 3 {
			break
		}
		out = append(out, leaderView{Name: p.Name, Score: p.Score})
	}
	return out
}

func (sess *session) snapshot(user uuid.UUID, owner bool, now time.Time) *Snapshot {
	g := sess.game
	sn := &Snapshot{Session: sess.meta, Title: sess.title, Phase: g.Phase}
	if owner {
		sn.Players = sess.lobby()["players"].([]string)
	} else if p, ok := g.Players[user]; ok {
		sn.MyScore, sn.MyPlace = p.Score, g.Place(user)
	}
	switch g.Phase {
	case PhaseQuestion:
		sn.Question = sess.question(now)
		_, sn.Answered = g.Answers[g.Index][user]
		if owner {
			sn.AnsweredCount = len(g.Answers[g.Index])
		}
	case PhaseReveal:
		sn.Question = sess.question(now)
		sn.Reveal = sess.reveal()
	case PhaseEnded:
		sn.Reveal = &revealView{Leaders: sess.leaders()} // итоги после переподключения
	}
	return sn
}

// splitIDs — варианты из ответа: один id или несколько через запятую.
func splitIDs(raw string) []uuid.UUID {
	var out []uuid.UUID
	start := 0
	for i := 0; i <= len(raw); i++ {
		if i == len(raw) || raw[i] == ',' {
			if id, err := uuid.Parse(raw[start:i]); err == nil {
				out = append(out, id)
			}
			start = i + 1
		}
	}
	return out
}

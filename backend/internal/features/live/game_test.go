package live

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

func q(right string) Question {
	return Question{ID: uuid.New(), Check: func(raw string) bool { return raw == right }}
}

func TestPoints_FasterIsMore(t *testing.T) {
	limit := 20 * time.Second
	cases := map[time.Duration]int{0: 1000, 10 * time.Second: 750, 20 * time.Second: 500, 30 * time.Second: 500}
	for after, want := range cases {
		if got := Points(after, limit); got != want {
			t.Errorf("Points(%v) = %d, want %d", after, got, want)
		}
	}
}

func TestGame_FullRound(t *testing.T) {
	t0 := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)
	a, b := uuid.New(), uuid.New()
	g := NewGame([]Question{q("x"), q("y")}, 20*time.Second)
	g.Join(a, "Ali")
	g.Join(b, "Bek")
	g.Join(a, "Ali") // переподключился — не второй игрок

	if _, err := g.Answer(a, "x", t0); !errors.Is(err, errWrongPhase) {
		t.Fatalf("answer in the lobby: %v", err)
	}
	if err := g.Next(t0); err != nil || g.Phase != PhaseQuestion || g.Index != 0 {
		t.Fatalf("start: %v %s", err, g.Phase)
	}
	ans, err := g.Answer(a, "x", t0.Add(4*time.Second))
	if err != nil || !ans.Correct || ans.Points != 900 {
		t.Fatalf("fast right answer: %+v %v", ans, err)
	}
	if _, err := g.Answer(a, "x", t0.Add(5*time.Second)); !errors.Is(err, errAlreadyAnswd) {
		t.Fatalf("second answer: %v", err)
	}
	if g.AllAnswered() {
		t.Fatal("Bek has not answered yet")
	}
	if ans, _ := g.Answer(b, "nope", t0.Add(6*time.Second)); ans.Correct || ans.Points != 0 {
		t.Fatalf("wrong answer scores nothing: %+v", ans)
	}
	if !g.AllAnswered() {
		t.Fatal("both answered — the question can close early")
	}
	if err := g.Reveal(); err != nil || g.Phase != PhaseReveal {
		t.Fatal(err)
	}

	t1 := t0.Add(time.Minute)
	_ = g.Next(t1)
	if _, err := g.Answer(b, "y", t1.Add(21*time.Second)); !errors.Is(err, errTimeUp) {
		t.Fatalf("late answer: %v", err)
	}
	_ = g.Reveal()
	if err := g.Next(t1); err != nil || g.Phase != PhaseEnded {
		t.Fatalf("after the last question the game ends: %v %s", err, g.Phase)
	}

	if g.Place(a) != 1 || g.Place(b) != 2 || g.Place(uuid.New()) != 0 {
		t.Fatalf("places: Ali %d, Bek %d", g.Place(a), g.Place(b))
	}
}

func TestGame_JoinMidGameAndStrangers(t *testing.T) {
	t0 := time.Now()
	g := NewGame([]Question{q("x")}, 10*time.Second)
	_ = g.Next(t0)
	late := uuid.New()
	g.Join(late, "Late")
	if _, err := g.Answer(late, "x", t0.Add(time.Second)); err != nil {
		t.Fatalf("joined mid-question can answer: %v", err)
	}
	if _, err := g.Answer(uuid.New(), "x", t0); !errors.Is(err, errNotJoined) {
		t.Fatalf("not joined: %v", err)
	}
	g.End()
	g.Join(uuid.New(), "After")
	if len(g.Players) != 1 {
		t.Fatal("nobody joins an ended game")
	}
}

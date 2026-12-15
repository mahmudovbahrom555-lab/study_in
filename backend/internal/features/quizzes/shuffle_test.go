package quizzes

import (
	"testing"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
)

func shuffleSample() []QuestionResponse {
	opts := func(bodies ...string) []OptionResponse {
		out := make([]OptionResponse, len(bodies))
		for i, b := range bodies {
			out[i] = OptionResponse{Body: b, Position: int16(i)}
		}
		return out
	}
	return []QuestionResponse{
		{Body: "q1", Kind: domain.QuestionSingle, Options: opts("a", "b", "c", "d")},
		{Body: "q2", Kind: domain.QuestionMultiple, Options: opts("e", "f", "g")},
		{Body: "q3", Kind: domain.QuestionMatch, Options: opts("left1", "left2")},
		{Body: "q4", Kind: domain.QuestionText},
		{Body: "q5", Kind: domain.QuestionSingle, Options: opts("h", "i")},
	}
}

// Ничего не теряется, номера по порядку, пары не трогаем.
func TestShuffleForStudent_KeepsEverything(t *testing.T) {
	qs := shuffleSample()
	shuffleForStudent(qs)
	seen := map[string]bool{}
	for i, q := range qs {
		seen[q.Body] = true
		if q.Position != int16(i) {
			t.Errorf("question %s at %d has position %d", q.Body, i, q.Position)
		}
		for j, o := range q.Options {
			if o.Position != int16(j) {
				t.Errorf("%s option %s at %d has position %d", q.Body, o.Body, j, o.Position)
			}
		}
		if q.Body == "q3" && (q.Options[0].Body != "left1" || q.Options[1].Body != "left2") {
			t.Errorf("match left parts moved: %+v", q.Options)
		}
	}
	if len(seen) != 5 {
		t.Fatalf("lost questions: %v", seen)
	}
}

// Порядок действительно меняется: за 50 раз хотя бы раз не исходный
// (вероятность обратного — (1/120)^50).
func TestShuffleForStudent_ChangesOrder(t *testing.T) {
	for range 50 {
		qs := shuffleSample()
		shuffleForStudent(qs)
		for i, q := range qs {
			if q.Body != shuffleSample()[i].Body {
				return
			}
		}
	}
	t.Fatal("order never changed")
}

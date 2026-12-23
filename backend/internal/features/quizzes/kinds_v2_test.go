package quizzes

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
)

const wave1 = `1. Заполните пропуски:
I [went|go] to the park yesterday. It [was] sunny.

2. Соберите предложение
Порядок: I / go / to school / every day

3. Соедините пары
apple = olma
book = kitob
water = suv

4. 2 + 2 = 4?
a) *Верно
b) Неверно`

func TestParse_Wave1Kinds(t *testing.T) {
	qs := ParseQuizText(wave1)
	if len(qs) != 4 {
		t.Fatalf("got %d: %+v", len(qs), qs)
	}
	want := []string{domain.QuestionCloze, domain.QuestionOrder, domain.QuestionMatch, domain.QuestionSingle}
	for i, k := range want {
		if qs[i].Kind != k || len(qs[i].Problems) > 0 {
			t.Errorf("q%d: %q %v, want %q", i+1, qs[i].Kind, qs[i].Problems, k)
		}
	}
	if !strings.Contains(qs[0].Body, "I {1} to the park") || strings.Contains(qs[0].Body, "went") {
		t.Errorf("cloze body leaks answers: %q", qs[0].Body)
	}
	if QuestionPoints(qs[0]) != 2 || QuestionPoints(qs[2]) != 3 || QuestionPoints(qs[1]) != 1 {
		t.Errorf("points: cloze %d match %d order %d", QuestionPoints(qs[0]), QuestionPoints(qs[2]), QuestionPoints(qs[1]))
	}
	if qs[2].Options[1].Body != "book" || qs[2].Options[1].Match != "kitob" {
		t.Errorf("pairs: %+v", qs[2].Options)
	}
	// «2 + 2 = 4?» — одна строка с «=» не превращается в пары.
	if qs[3].Body != "2 + 2 = 4?" {
		t.Errorf("q4 body %q", qs[3].Body)
	}
	again := ParseQuizText(FormatQuizText(qs, "ru"))
	for i := range qs {
		if again[i].Kind != qs[i].Kind || again[i].Body != qs[i].Body || len(again[i].Options) != len(qs[i].Options) {
			t.Errorf("round trip q%d: %+v vs %+v", i+1, again[i], qs[i])
		}
	}
}

func i16(v int16) *int16   { return &v }
func str(s string) *string { return &s }

func TestCheck_Wave1PartialCredit(t *testing.T) {
	cloze := []*domain.Option{
		{Body: "went", IsCorrect: true, Blank: i16(1)}, {Body: "go", IsCorrect: true, Blank: i16(1)},
		{Body: "was", IsCorrect: true, Blank: i16(2)},
	}
	js := func(v any) string { b, _ := json.Marshal(v); return string(b) }
	if a := checkAnswer(domain.QuestionCloze, js([]string{" Go ", "is"}), cloze); a == nil || a.earned != 1 || a.correct {
		t.Errorf("cloze 1 of 2: %+v", a)
	}
	if a := checkAnswer(domain.QuestionCloze, js([]string{"went", "WAS."}), cloze); a == nil || a.earned != 2 || !a.correct {
		t.Errorf("cloze 2 of 2: %+v", a)
	}
	if a := checkAnswer(domain.QuestionCloze, js([]string{"", " "}), cloze); a != nil {
		t.Errorf("empty cloze counted: %+v", a)
	}

	w := []*domain.Option{
		{ID: uuid.New(), Body: "I", Position: 0}, {ID: uuid.New(), Body: "go", Position: 1},
		{ID: uuid.New(), Body: "to", Position: 2}, {ID: uuid.New(), Body: "to", Position: 3},
	}
	ids := func(o ...*domain.Option) string {
		var s []string
		for _, x := range o {
			s = append(s, x.ID.String())
		}
		return strings.Join(s, ",")
	}
	if a := checkAnswer(domain.QuestionOrder, ids(w[0], w[1], w[3], w[2]), w); a == nil || !a.correct {
		t.Errorf("order with swapped equal words: %+v", a)
	}
	if a := checkAnswer(domain.QuestionOrder, ids(w[1], w[0], w[2], w[3]), w); a == nil || a.correct {
		t.Errorf("wrong order accepted: %+v", a)
	}
	if a := checkAnswer(domain.QuestionOrder, ids(w[0], w[1], w[2]), w); a == nil || a.correct {
		t.Errorf("missing word accepted: %+v", a)
	}

	m := []*domain.Option{
		{ID: uuid.New(), Body: "apple", Match: str("olma")},
		{ID: uuid.New(), Body: "book", Match: str("kitob")},
	}
	pick := js(map[string]string{m[0].ID.String(): "Olma", m[1].ID.String(): "olma"})
	if a := checkAnswer(domain.QuestionMatch, pick, m); a == nil || a.earned != 1 || a.correct {
		t.Errorf("match 1 of 2: %+v", a)
	}
}

func TestStudentQuestion_NoAnswersLeak(t *testing.T) {
	cloze := &QuestionResponse{Kind: domain.QuestionCloze}
	studentQuestion(cloze, []*domain.Option{{Body: "went", Blank: i16(1)}, {Body: "was", Blank: i16(2)}})
	if cloze.Blanks != 2 || len(cloze.Options) != 0 {
		t.Errorf("cloze sent %+v", cloze)
	}

	var order []*domain.Option
	for i, w := range strings.Fields("a b c d e f g h") {
		order = append(order, &domain.Option{ID: uuid.New(), Body: w, Position: int16(i)})
	}
	same := 0
	for n := 0; n < 20; n++ {
		q := &QuestionResponse{Kind: domain.QuestionOrder}
		studentQuestion(q, order)
		var got []string
		for _, o := range q.Options {
			got = append(got, o.Body)
			if o.IsCorrect != nil {
				t.Fatal("order exposes is_correct")
			}
		}
		if strings.Join(got, "") == "abcdefgh" {
			same++
		}
	}
	if same > 2 {
		t.Errorf("order not shuffled: %d of 20 in the right order", same)
	}

	match := &QuestionResponse{Kind: domain.QuestionMatch}
	studentQuestion(match, []*domain.Option{{ID: uuid.New(), Body: "apple", Match: str("olma")}, {ID: uuid.New(), Body: "book", Match: str("kitob")}})
	if len(match.Matches) != 2 || match.Options[0].Match != nil || match.Options[0].IsCorrect != nil {
		t.Errorf("match sent %+v", match)
	}
}

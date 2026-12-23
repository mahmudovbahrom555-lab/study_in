package quizzes

import (
	"testing"

	"github.com/google/uuid"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
)

func TestParse_Kinds(t *testing.T) {
	qs := ParseQuizText(`1. Столица Узбекистана?
a) *Ташкент
b) Самарканд

2. Выберите глаголы
a) *run
b) table
c) *eat

3. I ___ (go) to school every day.
Ответ: go

4. O‘zbekiston poytaxti?
Javob: Toshkent; Tashkent

5. 2+2?
a) 3
b) 4
Ответы: 5-b`)
	if len(qs) != 5 {
		t.Fatalf("got %d questions: %+v", len(qs), qs)
	}
	want := []string{domain.QuestionSingle, domain.QuestionMultiple, domain.QuestionText, domain.QuestionText, domain.QuestionSingle}
	for i, k := range want {
		if qs[i].Kind != k || len(qs[i].Problems) > 0 {
			t.Errorf("q%d: kind %q problems %v, want %q", i+1, qs[i].Kind, qs[i].Problems, k)
		}
	}
	if len(qs[3].Options) != 2 || qs[3].Options[1].Body != "Tashkent" {
		t.Errorf("accepted answers: %+v", qs[3].Options)
	}
	if !qs[4].Options[1].IsCorrect {
		t.Error("answer key after a text question still applies")
	}
	// Туда и обратно через текст — то же самое.
	again := ParseQuizText(FormatQuizText(qs, "ru"))
	for i := range qs {
		if again[i].Kind != qs[i].Kind || len(again[i].Options) != len(qs[i].Options) {
			t.Errorf("round trip q%d: %+v vs %+v", i+1, again[i], qs[i])
		}
	}
}

func TestCheckAnswer(t *testing.T) {
	a, b, c := uuid.New(), uuid.New(), uuid.New()
	multi := []*domain.Option{{ID: a, Body: "run", IsCorrect: true}, {ID: b, Body: "table"}, {ID: c, Body: "eat", IsCorrect: true}}
	text := []*domain.Option{{Body: "Toshkent", IsCorrect: true}, {Body: "o‘zbek", IsCorrect: true}}

	cases := []struct {
		name, kind, raw string
		opts            []*domain.Option
		want            *bool
	}{
		{"multi exact", domain.QuestionMultiple, a.String() + "," + c.String(), multi, ptr(true)},
		{"multi order-free", domain.QuestionMultiple, c.String() + ", " + a.String(), multi, ptr(true)},
		{"multi one missing", domain.QuestionMultiple, a.String(), multi, ptr(false)},
		{"multi one extra", domain.QuestionMultiple, a.String() + "," + b.String() + "," + c.String(), multi, ptr(false)},
		{"multi foreign id", domain.QuestionMultiple, a.String() + "," + c.String() + "," + uuid.NewString(), multi, ptr(false)},
		{"multi nothing known", domain.QuestionMultiple, uuid.NewString(), multi, nil},
		{"text case/space/dot", domain.QuestionText, "  toshKENT. ", text, ptr(true)},
		{"text apostrophe variant", domain.QuestionText, "O'zbek", text, ptr(true)},
		{"text wrong", domain.QuestionText, "Samarqand", text, ptr(false)},
		{"text empty", domain.QuestionText, "   ", text, nil},
		{"single", domain.QuestionSingle, a.String(), multi, ptr(true)},
		{"single foreign", domain.QuestionSingle, uuid.NewString(), multi, nil},
	}
	for _, c := range cases {
		got := checkAnswer(c.kind, c.raw, c.opts)
		switch {
		case c.want == nil && got != nil:
			t.Errorf("%s: want no answer, got %+v", c.name, got)
		case c.want != nil && (got == nil || got.correct != *c.want):
			t.Errorf("%s: got %+v, want correct=%v", c.name, got, *c.want)
		}
	}
}

func ptr(b bool) *bool { return &b }

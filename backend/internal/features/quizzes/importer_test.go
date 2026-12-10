package quizzes

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
)

func correctIndex(q ParsedQuestion) int {
	for i, o := range q.Options {
		if o.IsCorrect {
			return i
		}
	}
	return -1
}

func TestParse_MarkedOptions(t *testing.T) {
	qs := ParseQuizText(`1. She ___ to school every day.
a) go
b) *goes
c) going

2) Choose the past form of "eat":
а) eated
б) ate +
в) eaten`)
	require.Len(t, qs, 2)
	assert.Equal(t, "She ___ to school every day.", qs[0].Body)
	assert.Equal(t, []string{"go", "goes", "going"}, []string{qs[0].Options[0].Body, qs[0].Options[1].Body, qs[0].Options[2].Body})
	assert.Equal(t, 1, correctIndex(qs[0]))
	assert.Equal(t, 1, correctIndex(qs[1]), "кириллица и «+» в конце")
	assert.Equal(t, "ate", qs[1].Options[1].Body)
	assert.Empty(t, qs[0].Problems)
	assert.Empty(t, qs[1].Problems)
}

func TestParse_AnswerKeyAtEnd(t *testing.T) {
	qs := ParseQuizText(`1. 2 + 2 = ?
a) 3
b) 4
c) 5
2. Capital of Uzbekistan?
a) Samarkand
b) Bukhara
c) Tashkent

Ответы: 1-b, 2c`)
	require.Len(t, qs, 2)
	assert.Equal(t, 1, correctIndex(qs[0]))
	assert.Equal(t, 2, correctIndex(qs[1]))
	assert.Empty(t, qs[1].Problems)
}

func TestParse_UzbekKeyAndBullets(t *testing.T) {
	qs := ParseQuizText(`Savol 1. Qaysi so‘z fe’l?
- kitob
- yozmoq
- chiroyli

Javoblar: 1-b`)
	require.Len(t, qs, 1)
	assert.Equal(t, 1, correctIndex(qs[0]))
}

func TestParse_UnnumberedSeparatedByBlankLines(t *testing.T) {
	qs := ParseQuizText(`What colour is the sky?
a) green
b) blue *

Which is a fruit?
a) apple ✓
b) chair`)
	require.Len(t, qs, 2)
	assert.Equal(t, "Which is a fruit?", qs[1].Body)
	assert.Equal(t, 0, correctIndex(qs[1]))
}

func TestParse_ProblemsAreReportedNotGuessed(t *testing.T) {
	qs := ParseQuizText(`1. No answer marked
a) one
b) two

2. Two marked
a) *one
b) *two

3. Only one option
a) *alone`)
	require.Len(t, qs, 3)
	assert.Equal(t, []string{problemNoCorrect}, qs[0].Problems)
	// Два отмечено — это «несколько верных»; ошибкой он становится в Import,
	// пока виды вопросов выключены (TestImport_KindsBehindFlag).
	assert.Empty(t, qs[1].Problems)
	assert.Equal(t, domain.QuestionMultiple, qs[1].Kind)
	assert.Equal(t, []string{problemFewOptions}, qs[2].Problems)
}

func TestParse_MultilineQuestionAndWindowsNewlines(t *testing.T) {
	qs := ParseQuizText("1. Read the text:\r\nTom has a cat.\r\nWhat does Tom have?\r\na) a dog\r\nb) +a cat\r\n")
	require.Len(t, qs, 1)
	assert.Equal(t, "Read the text:\nTom has a cat.\nWhat does Tom have?", qs[0].Body)
	assert.Equal(t, 1, correctIndex(qs[0]))
}

func TestFormatQuizText_RoundTrip(t *testing.T) {
	in := []ParsedQuestion{
		{Body: "She ___ to school\nevery day.", Options: []ParsedOption{{Body: "go"}, {Body: "goes", IsCorrect: true}, {Body: "going"}}},
		{Body: "Столица Узбекистана?", Options: []ParsedOption{{Body: "Ташкент", IsCorrect: true}, {Body: "Самарканд"}}},
		{Body: "O‘zbekiston poytaxti?", Options: []ParsedOption{{Body: "Buxoro"}, {Body: "* Toshkent", IsCorrect: true}}},
	}
	got := ParseQuizText(FormatQuizText(in))
	if len(got) != len(in) {
		t.Fatalf("got %d questions, want %d:\n%s", len(got), len(in), FormatQuizText(in))
	}
	want := []ParsedQuestion{
		{Body: "She ___ to school every day.", Options: []ParsedOption{{Body: "go"}, {Body: "goes", IsCorrect: true}, {Body: "going"}}},
		in[1],
		{Body: "O‘zbekiston poytaxti?", Options: []ParsedOption{{Body: "Buxoro"}, {Body: "Toshkent", IsCorrect: true}}},
	}
	for i := range want {
		if got[i].Body != want[i].Body || len(got[i].Problems) > 0 || len(got[i].Options) != len(want[i].Options) {
			t.Fatalf("q%d: got %+v, want %+v", i, got[i], want[i])
		}
		for j := range want[i].Options {
			if got[i].Options[j] != want[i].Options[j] {
				t.Errorf("q%d opt%d: got %+v, want %+v", i, j, got[i].Options[j], want[i].Options[j])
			}
		}
	}
}

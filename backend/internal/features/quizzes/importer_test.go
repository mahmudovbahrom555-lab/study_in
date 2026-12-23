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
	got := ParseQuizText(FormatQuizText(in, "ru"))
	if len(got) != len(in) {
		t.Fatalf("got %d questions, want %d:\n%s", len(got), len(in), FormatQuizText(in, "ru"))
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

// Тест из Word: таблица ответов под вопросами (номера сверху, буквы снизу).
// Word копирует ячейки через табуляцию, телефон — иногда по одной на строку.
const threeQuestions = `1. She ___ to school.
a) go
b) goes
c) going

2. They ___ tea.
a) drinks
b) drink
c) drinking

3. He ___ TV.
a) watch
b) watching
c) watches
`

func correctAll(qs []ParsedQuestion) []int {
	out := make([]int, len(qs))
	for i, q := range qs {
		out[i] = correctIndex(q)
	}
	return out
}

func TestParse_AnswerTables(t *testing.T) {
	for name, key := range map[string]string{
		"rows, tabs":             "Ответы:\n1\t2\t3\nB\tB\tC",
		"cells one per line":     "Ответы:\n1\n2\n3\nb\nb\nc",
		"vertical, one per line": "Ответы\n1\nb\n2\nb\n3\nc",
		"vertical, tabs":         "Javoblar\n1\tб\n2\tб\n3\tв",
		"no heading, rows":       "1\t2\t3\nb\tb\tc",
		"no heading, vertical":   "1\tb\n2\tb\n3\tc",
	} {
		qs := ParseQuizText(threeQuestions + "\n" + key)
		require.Len(t, qs, 3, name)
		assert.Equal(t, []int{1, 1, 2}, correctAll(qs), name)
		assert.Equal(t, "watches", qs[2].Options[2].Body, name+": the table is not glued to the last option")
	}
}

// Пустой бланк «Ответы: 1 2 3 …» для ученика — не ключ и не вопрос.
func TestParse_EmptyAnswerSheet(t *testing.T) {
	for _, sheet := range []string{"Ответы:\n1\t2\t3\n\t\t", "1\t2\t3\n\t\t"} {
		qs := ParseQuizText(threeQuestions + "\n" + sheet)
		require.Len(t, qs, 3)
		assert.Equal(t, []int{-1, -1, -1}, correctAll(qs))
		assert.Equal(t, []string{problemNoCorrect}, qs[2].Problems)
		assert.Equal(t, "watches", qs[2].Options[2].Body)
	}
}

// Отметка касанием дописывает строку ключа — она важнее таблицы выше.
func TestParse_TappedKeyWinsAndNumbers(t *testing.T) {
	qs := ParseQuizText(threeQuestions + "\nОтветы:\n1\t2\t3\nb\tb\tc\nОтветы: 3-a")
	assert.Equal(t, []int{1, 1, 0}, correctAll(qs))
	text := "11. A?\na) x\nb) y\n\n12. B?\na) x\nb) y\nОтветы: 12-a"
	qs = ParseQuizText(text)
	assert.Equal(t, []int{11, 12}, []int{qs[0].Number, qs[1].Number}, "the key goes by these numbers")
	assert.Equal(t, []int{-1, 0}, correctAll(qs))
}

package quizzes

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
	assert.Equal(t, []string{problemManyCorrect}, qs[1].Problems)
	assert.Equal(t, []string{problemFewOptions}, qs[2].Problems)
}

func TestParse_MultilineQuestionAndWindowsNewlines(t *testing.T) {
	qs := ParseQuizText("1. Read the text:\r\nTom has a cat.\r\nWhat does Tom have?\r\na) a dog\r\nb) +a cat\r\n")
	require.Len(t, qs, 1)
	assert.Equal(t, "Read the text:\nTom has a cat.\nWhat does Tom have?", qs[0].Body)
	assert.Equal(t, 1, correctIndex(qs[0]))
}

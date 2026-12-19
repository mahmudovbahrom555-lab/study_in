package quizzes

import (
	"testing"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
)

func TestNearMiss(t *testing.T) {
	cases := []struct {
		got, want string
		near      bool
	}{
		{"beautifull", "beautiful", true}, // лишняя буква
		{"beautful", "beautiful", true},   // пропущена
		{"beautiful", "beautiful", false}, // это верно, не «почти»
		{"shcool", "school", true},        // две соседние переставлены
		{"whrite", "write", true},         // лишняя в середине
		{"maktab", "makteb", true},        // другая буква
		{"go", "do", false},               // короткое слово — уже другое слово
		{"went", "want", false},           // 4 буквы — тоже
		{"school", "schoool", true},
		{"school", "scholar", false}, // две правки
		{"1945", "1946", false},      // числа — никогда
		{"o‘qituvchi", "o‘qituvchy", true},
	}
	for _, c := range cases {
		if got := nearMiss(c.got, c.want); got != c.near {
			t.Errorf("nearMiss(%q, %q) = %v, want %v", c.got, c.want, got, c.near)
		}
	}
}

// «Впишите ответ» с опечаткой: неверно, без баллов, но с пометкой «почти».
func TestCheckText_AlmostDoesNotScore(t *testing.T) {
	opts := []*domain.Option{{Body: "beautiful", IsCorrect: true}}
	a := checkAnswer(domain.QuestionText, "Beautifull", opts)
	if a == nil || a.correct || !a.almost {
		t.Fatalf("got %+v, want wrong but almost", a)
	}
	a = checkAnswer(domain.QuestionText, "ugly", opts)
	if a.almost {
		t.Error("a different word is not «almost»")
	}
}

// Пропуски: балл только за точные; опечатка в другом пропуске — «почти».
func TestCheckCloze_AlmostKeepsPartialScore(t *testing.T) {
	one, two := int16(1), int16(2)
	opts := []*domain.Option{{Body: "went", Blank: &one}, {Body: "yesterday", Blank: &two}}
	a := checkCloze(`["went","yestarday"]`, opts)
	if a == nil || a.correct || !a.almost || a.earned != 1 {
		t.Fatalf("got %+v, want 1 point, almost", a)
	}
}

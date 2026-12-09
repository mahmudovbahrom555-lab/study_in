package ai

import (
	"testing"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
)

func q(text string, correct int, opts ...string) domain.QuizSnapshotQuestion {
	out := domain.QuizSnapshotQuestion{Text: text}
	for i, o := range opts {
		out.Options = append(out.Options, domain.QuizSnapshotOption{Text: o, IsCorrect: i == correct})
	}
	return out
}

const rawGen = `{"title":"T","questions":[
 {"text":"She ___ to school.","topic_tags":["x"],"options":[{"text":"go","is_correct":false},{"text":"goes","is_correct":true}],"explanation":"e"},
 {"text":"Они ___ дома.","options":[{"text":"есть","is_correct":true},{"text":"был","is_correct":false}]},
 {"text":"2+2?","options":[{"text":"4","is_correct":true},{"text":"5","is_correct":false}]}]}`

func TestCountEdited(t *testing.T) {
	cases := []struct {
		name  string
		raw   string
		final []domain.QuizSnapshotQuestion
		want  int
	}{
		{"unchanged, extra fields ignored", rawGen, []domain.QuizSnapshotQuestion{
			q("She ___ to school.", 1, "go", "goes"), q("Они ___ дома.", 0, "есть", "был"), q("2+2?", 0, "4", "5")}, 0},
		{"deleted question is not an edit", rawGen, []domain.QuizSnapshotQuestion{q("2+2?", 0, "4", "5")}, 0},
		{"answer key changed", rawGen, []domain.QuizSnapshotQuestion{q("2+2?", 1, "4", "5")}, 1},
		{"text fixed + new question", rawGen, []domain.QuizSnapshotQuestion{
			q("She ___ to school every day.", 1, "go", "goes"), q("Новый?", 0, "да", "нет")}, 2},
		{"whitespace only is not an edit", rawGen, []domain.QuizSnapshotQuestion{q(" 2+2? ", 0, "4 ", "5")}, 0},
		{"duplicate published twice counts once", rawGen, []domain.QuizSnapshotQuestion{q("2+2?", 0, "4", "5"), q("2+2?", 0, "4", "5")}, 1},
		{"unreadable raw", "not json", []domain.QuizSnapshotQuestion{q("2+2?", 0, "4", "5")}, 1},
	}
	for _, c := range cases {
		if got := countEdited(c.raw, c.final); got != c.want {
			t.Errorf("%s: got %d, want %d", c.name, got, c.want)
		}
	}
}

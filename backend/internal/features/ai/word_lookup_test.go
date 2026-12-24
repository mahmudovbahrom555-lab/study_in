package ai

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
)

func newLookup(features []string, reply string) (*WordLookup, *fakeLLM, *fakeUsage) {
	llm := &fakeLLM{key: true, reply: reply}
	usage := &fakeUsage{}
	gate := NewGate(features, map[string]int{FeatureWordLookup: 2}, usage, llm.IsConfigured)
	return NewWordLookup(gate, llm, usage), llm, usage
}

func TestWordLookup_StudentGetsTranslationsAndDecoys(t *testing.T) {
	l, llm, usage := newLookup([]string{"dictionary"},
		`{"translations":["достигать"," добиваться ",""],"decoys":["получать","улучшать","принимать","лишний"]}`)
	out, err := l.Lookup(context.Background(), uuid.New(), domain.RoleStudent, "achieve", "ru")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(out.Translations, "|") != "достигать|добиваться" || len(out.Decoys) != 3 {
		t.Errorf("got %+v", out)
	}
	if !strings.Contains(llm.last.Messages[0].Content, "<<<achieve>>>") || !strings.Contains(llm.last.Messages[0].Content, "Russian") {
		t.Errorf("prompt: %s", llm.last.Messages[0].Content)
	}
	if len(usage.logged) != 1 || usage.logged[0].Feature != FeatureWordLookup {
		t.Errorf("usage: %+v", usage.logged)
	}
}

func TestWordLookup_GateAndEmptyAnswer(t *testing.T) {
	l, llm, _ := newLookup(nil, `{}`)
	if _, err := l.Lookup(context.Background(), uuid.New(), domain.RoleStudent, "go", "ru"); !errors.Is(err, ErrAIDisabled) {
		t.Errorf("flag off: %v", err)
	}
	l, _, _ = newLookup([]string{"dictionary"}, `{}`)
	if _, err := l.Lookup(context.Background(), uuid.New(), domain.RoleTeacher, "go", "ru"); !errors.Is(err, domain.ErrForbidden) {
		t.Errorf("tutor: %v", err)
	}
	l, llm, usage := newLookup([]string{"dictionary"}, `{"translations":[],"decoys":[]}`)
	student := uuid.New()
	if _, err := l.Lookup(context.Background(), student, domain.RoleStudent, "asdfgh", "ru"); !errors.Is(err, ErrNoTranslation) {
		t.Errorf("no translation: %v", err)
	}
	if usage.logged[0].Feature != FeatureWordLookup+"_failed" || llm.calls != 1 {
		t.Errorf("a failed lookup must be logged apart and not counted: %+v", usage.logged[0])
	}
}

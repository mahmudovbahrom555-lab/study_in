package ai

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/features/quizzes"
	oai "github.com/mahmudovbahrom555-lab/study_in/backend/internal/infrastructure/openai"
)

type fakeLLM struct {
	key   bool
	reply string
	calls int
	last  oai.ChatRequest
}

func (f *fakeLLM) IsConfigured() bool { return f.key }
func (f *fakeLLM) Chat(_ context.Context, req oai.ChatRequest) (*oai.ChatResponse, error) {
	f.calls++
	f.last = req
	return &oai.ChatResponse{Content: f.reply, Model: "gpt-4o-mini", TokensIn: 100, TokensOut: 200}, nil
}

type fakeQuizzes map[uuid.UUID]*domain.Quiz

func (f fakeQuizzes) GetQuizByID(_ context.Context, id uuid.UUID) (*domain.Quiz, error) {
	return f[id], nil
}

type fakeUsage struct{ logged []*domain.AITokenUsage }

func (f *fakeUsage) LogUsage(_ context.Context, u *domain.AITokenUsage) error {
	f.logged = append(f.logged, u)
	return nil
}
func (f *fakeUsage) MonthlyTokens(context.Context, uuid.UUID) (int, error) { return 0, nil }
func (f *fakeUsage) MonthlyCount(_ context.Context, userID uuid.UUID, feature string) (int, error) {
	n := 0
	for _, u := range f.logged {
		if u.UserID == userID && u.Feature == feature {
			n++
		}
	}
	return n, nil
}

type fakeSessions struct {
	created []*domain.AIGenerationSession
	linked  map[uuid.UUID]uuid.UUID
}

func (f *fakeSessions) CreateSession(_ context.Context, s *domain.AIGenerationSession) error {
	s.ID = uuid.New()
	f.created = append(f.created, s)
	return nil
}
func (f *fakeSessions) LinkQuiz(_ context.Context, sessionID, quizID uuid.UUID) error {
	if f.linked == nil {
		f.linked = map[uuid.UUID]uuid.UUID{}
	}
	f.linked[sessionID] = quizID
	return nil
}
func (f *fakeSessions) SyncCounts(context.Context, uuid.UUID) error           { return nil }
func (f *fakeSessions) SyncCountsByQuestion(context.Context, uuid.UUID) error { return nil }
func (f *fakeSessions) RawOutputByQuiz(context.Context, uuid.UUID) (uuid.UUID, string, bool, error) {
	return uuid.Nil, "", false, nil
}
func (f *fakeSessions) SaveFinal(context.Context, uuid.UUID, []byte, int) error { return nil }
func (f *fakeSessions) TeacherStats(context.Context, uuid.UUID) (*domain.TeacherGenerationStats, error) {
	return nil, nil
}

const goodReply = `{"questions":[
 {"text":"She ___ to school.","options":[{"text":"go","is_correct":false},{"text":"goes","is_correct":true},{"text":"going","is_correct":false},{"text":"gone","is_correct":false}]},
 {"text":"Они ___ дома.","options":[{"text":"есть","is_correct":true},{"text":" ","is_correct":false},{"text":"был","is_correct":false}]},
 {"text":"","options":[{"text":"x","is_correct":true}]}]}`

type draftEnv struct {
	d       *QuizDrafter
	llm     *fakeLLM
	usage   *fakeUsage
	sess    *fakeSessions
	teacher uuid.UUID
	quiz    *domain.Quiz
}

func newDraftEnv(features []string, limit int) *draftEnv {
	teacher := uuid.New()
	quiz := &domain.Quiz{ID: uuid.New(), GroupID: uuid.New(), TeacherID: teacher}
	llm := &fakeLLM{key: true, reply: goodReply}
	usage := &fakeUsage{}
	sess := &fakeSessions{}
	gate := NewGate(features, map[string]int{FeatureQuizDraft: limit}, usage, llm.IsConfigured)
	return &draftEnv{
		d:   NewQuizDrafter(gate, llm, fakeQuizzes{quiz.ID: quiz}, usage, sess),
		llm: llm, usage: usage, sess: sess, teacher: teacher, quiz: quiz,
	}
}

func (e *draftEnv) draft(role domain.Role, req DraftRequest) (*DraftResponse, error) {
	return e.d.Draft(context.Background(), e.teacher, role, e.quiz.ID, req)
}

func TestDraft_HappyPath_TextRoundTripsThroughImporter(t *testing.T) {
	e := newDraftEnv([]string{"ai_quizzes"}, 20)
	res, err := e.draft(domain.RoleTeacher, DraftRequest{Source: "Present Simple, A1", Count: 5, Lang: "en"})
	if err != nil {
		t.Fatal(err)
	}
	parsed := quizzes.ParseQuizText(res.Text)
	if len(parsed) != 2 { // the question with empty text is dropped
		t.Fatalf("got %d questions:\n%s", len(parsed), res.Text)
	}
	if !parsed[0].Options[1].IsCorrect || len(parsed[0].Problems) > 0 {
		t.Errorf("q1: %+v", parsed[0])
	}
	if len(parsed[1].Options) != 2 { // the blank option is dropped
		t.Errorf("q2 options: %+v", parsed[1].Options)
	}
	if res.Used != 1 || res.Limit != 20 {
		t.Errorf("quota %d/%d, want 1/20", res.Used, res.Limit)
	}
	if !strings.Contains(e.llm.last.Messages[0].Content, "Write 5 questions in English") {
		t.Errorf("prompt: %s", e.llm.last.Messages[0].Content)
	}
	if len(e.sess.created) != 1 || *e.sess.created[0].RawOutput != goodReply ||
		e.sess.linked[e.sess.created[0].ID] != e.quiz.ID {
		t.Errorf("session not recorded/linked: %+v", e.sess)
	}
}

func TestDraft_GateRefusesBeforeCallingAI(t *testing.T) {
	cases := []struct {
		name     string
		features []string
		key      bool
		role     domain.Role
		want     error
	}{
		{"flag off", nil, true, domain.RoleTeacher, ErrAIDisabled},
		{"no API key", []string{"ai_quizzes"}, false, domain.RoleTeacher, ErrAIDisabled},
		{"student", []string{"ai_quizzes"}, true, domain.RoleStudent, domain.ErrForbidden},
		{"parent", []string{"ai_quizzes"}, true, domain.RoleParent, domain.ErrForbidden},
	}
	for _, c := range cases {
		e := newDraftEnv(c.features, 20)
		e.llm.key = c.key
		_, err := e.draft(c.role, DraftRequest{Source: "fractions"})
		if !errors.Is(err, c.want) {
			t.Errorf("%s: err %v, want %v", c.name, err, c.want)
		}
		if e.llm.calls != 0 {
			t.Errorf("%s: AI was called", c.name)
		}
	}
}

func TestDraft_MonthlyLimit(t *testing.T) {
	e := newDraftEnv([]string{"ai_quizzes"}, 2)
	for i := 0; i < 2; i++ {
		if _, err := e.draft(domain.RoleTeacher, DraftRequest{Source: "fractions"}); err != nil {
			t.Fatal(err)
		}
	}
	_, err := e.draft(domain.RoleTeacher, DraftRequest{Source: "fractions"})
	if !errors.Is(err, ErrAILimit) || !errors.Is(err, domain.ErrRateLimit) {
		t.Fatalf("third draft: %v, want AI_LIMIT (429)", err)
	}
	if e.llm.calls != 2 {
		t.Errorf("AI called %d times, want 2", e.llm.calls)
	}
}

func TestDraft_EmptyAnswerIsLoggedButNotCounted(t *testing.T) {
	e := newDraftEnv([]string{"ai_quizzes"}, 1)
	e.llm.reply = `{"questions":[]}`
	if _, err := e.draft(domain.RoleTeacher, DraftRequest{Source: "something odd"}); !errors.Is(err, ErrAIEmptyDraft) {
		t.Fatalf("err %v, want AI_EMPTY_DRAFT", err)
	}
	if len(e.usage.logged) != 1 || e.usage.logged[0].Feature != "quiz_draft_failed" {
		t.Fatalf("usage: %+v", e.usage.logged)
	}
	e.llm.reply = goodReply
	if _, err := e.draft(domain.RoleTeacher, DraftRequest{Source: "fractions"}); err != nil {
		t.Fatalf("failed attempt used up the limit: %v", err)
	}
}

func TestDraft_OnlyOwnUnpublishedQuiz(t *testing.T) {
	e := newDraftEnv([]string{"ai_quizzes"}, 20)
	other := uuid.New()
	if _, err := e.d.Draft(context.Background(), other, domain.RoleTeacher, e.quiz.ID, DraftRequest{Source: "x"}); !errors.Is(err, domain.ErrForbidden) {
		t.Errorf("other teacher: %v", err)
	}
	e.quiz.IsPublished = true
	if _, err := e.draft(domain.RoleTeacher, DraftRequest{Source: "x"}); !errors.Is(err, domain.ErrConflict) {
		t.Errorf("published quiz: %v", err)
	}
	if _, err := e.draft(domain.RoleTeacher, DraftRequest{Source: "   "}); err == nil {
		t.Error("empty source accepted")
	}
	if e.llm.calls != 0 {
		t.Errorf("AI was called %d times", e.llm.calls)
	}
}

func TestDraft_CountClamped(t *testing.T) {
	e := newDraftEnv([]string{"ai_quizzes"}, 0)
	for _, c := range []struct{ in, want int }{{0, 10}, {1, 3}, {99, 20}} {
		if _, err := e.draft(domain.RoleTeacher, DraftRequest{Source: "x", Count: c.in}); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(e.llm.last.Messages[0].Content, "Write "+strconv.Itoa(c.want)+" questions") {
			t.Errorf("count %d: prompt %q", c.in, e.llm.last.Messages[0].Content[:30])
		}
	}
}

func TestGate_NilAndUnknownFeatureAreOff(t *testing.T) {
	var g *Gate
	if g.Enabled(FeatureMentor) {
		t.Error("nil gate enabled a feature")
	}
	g = NewGate([]string{"ai_mentor", "ai_writing"}, nil, &fakeUsage{}, func() bool { return true })
	if g.Enabled("unknown") {
		t.Error("unknown feature enabled")
	}
	if err := g.Check(context.Background(), uuid.New(), domain.RoleTeacher, FeatureMentor); !errors.Is(err, domain.ErrForbidden) {
		t.Errorf("teacher on student feature: %v", err)
	}
	if err := g.Check(context.Background(), uuid.New(), domain.RoleStudent, FeatureWriting); err != nil {
		t.Errorf("student writing with flag on: %v", err)
	}
}

const kindsReply = `{"questions":[
 {"kind":"single","text":"2 + 2 = ?","options":[{"text":"3","is_correct":false},{"text":"4","is_correct":true},{"text":"5","is_correct":false},{"text":"6","is_correct":false}]},
 {"kind":"multiple","text":"Even numbers","options":[{"text":"2","is_correct":true},{"text":"3","is_correct":false},{"text":"4","is_correct":true},{"text":"5","is_correct":false}]},
 {"kind":"text","text":"Capital of Uzbekistan","options":[{"text":"Tashkent","is_correct":true},{"text":"Toshkent","is_correct":true}]},
 {"kind":"cloze","text":"I {1} to school yesterday. It {2} sunny.","options":[{"text":"went","blank":1,"is_correct":true},{"text":"was","blank":2,"is_correct":true}]},
 {"kind":"order","text":"Put the words in order","options":[{"text":"I","is_correct":true},{"text":"go","is_correct":true},{"text":"to school","is_correct":true}]},
 {"kind":"match","text":"Match the words","options":[{"text":"cat","match":"mushuk","is_correct":true},{"text":"dog","match":"it","is_correct":true},{"text":"bird","match":"qush","is_correct":true}]}]}`

func TestDraft_NewKindsRoundTripThroughImporter(t *testing.T) {
	e := newDraftEnv([]string{"ai_quizzes"}, 20)
	e.d.WithKinds(true, true)
	e.llm.reply = kindsReply
	res, err := e.draft(domain.RoleTeacher, DraftRequest{Source: "Mixed", Count: 6, Lang: "en"})
	if err != nil {
		t.Fatal(err)
	}
	parsed := quizzes.ParseQuizText(res.Text)
	want := []string{domain.QuestionSingle, domain.QuestionMultiple, domain.QuestionText,
		domain.QuestionCloze, domain.QuestionOrder, domain.QuestionMatch}
	if len(parsed) != len(want) {
		t.Fatalf("got %d questions:\n%s", len(parsed), res.Text)
	}
	for i, q := range parsed {
		if q.Kind != want[i] || len(q.Problems) > 0 {
			t.Errorf("q%d: kind %q problems %v, want %q\n%s", i+1, q.Kind, q.Problems, want[i], res.Text)
		}
	}
	for _, kind := range []string{`"multiple"`, `"cloze"`, `"match"`} {
		if !strings.Contains(e.llm.last.SystemPrompt, kind) {
			t.Errorf("system prompt lacks %s", kind)
		}
	}
}

func TestDraft_KindsOffKeepsOnlySingle(t *testing.T) {
	e := newDraftEnv([]string{"ai_quizzes"}, 20)
	e.llm.reply = kindsReply
	res, err := e.draft(domain.RoleTeacher, DraftRequest{Source: "Mixed", Count: 6, Lang: "en"})
	if err != nil {
		t.Fatal(err)
	}
	if parsed := quizzes.ParseQuizText(res.Text); len(parsed) != 1 || parsed[0].Kind != domain.QuestionSingle {
		t.Fatalf("want only the single question:\n%s", res.Text)
	}
	if strings.Contains(e.llm.last.SystemPrompt, `"cloze"`) || strings.Contains(e.llm.last.SystemPrompt, `"multiple"`) {
		t.Error("kinds off, but the prompt offers them")
	}
}

func TestDraft_OnlyFirstWaveKinds(t *testing.T) {
	e := newDraftEnv([]string{"ai_quizzes"}, 20)
	e.d.WithKinds(true, false)
	e.llm.reply = kindsReply
	res, err := e.draft(domain.RoleTeacher, DraftRequest{Source: "Mixed", Count: 6, Lang: "en"})
	if err != nil {
		t.Fatal(err)
	}
	if parsed := quizzes.ParseQuizText(res.Text); len(parsed) != 3 {
		t.Fatalf("want single, multiple, text:\n%s", res.Text)
	}
}

func TestDraft_LabelsInTheAppLanguage(t *testing.T) {
	for _, c := range []struct{ ui, lang, answer, order string }{
		{"uz", "en", "Javob: Tashkent", "Tartib: I / go / to school"},
		{"en", "ru", "Answer: Tashkent", "Order: I / go / to school"},
		{"", "uz", "Javob: Tashkent", "Tartib: I / go / to school"}, // старое приложение — язык теста
	} {
		e := newDraftEnv([]string{"ai_quizzes"}, 20)
		e.d.WithKinds(true, true)
		e.llm.reply = kindsReply
		res, err := e.draft(domain.RoleTeacher, DraftRequest{Source: "Mixed", Count: 6, Lang: c.lang, UILang: c.ui})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(res.Text, c.answer) || !strings.Contains(res.Text, c.order) {
			t.Errorf("ui %q: want %q and %q:\n%s", c.ui, c.answer, c.order, res.Text)
		}
		for i, q := range quizzes.ParseQuizText(res.Text) {
			if len(q.Problems) > 0 {
				t.Errorf("ui %q q%d: %v", c.ui, i+1, q.Problems)
			}
		}
	}
}

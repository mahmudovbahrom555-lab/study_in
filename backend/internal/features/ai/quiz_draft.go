package ai

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/features/ai/prompts"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/features/quizzes"
	oai "github.com/mahmudovbahrom555-lab/study_in/backend/internal/infrastructure/openai"
)

// LLM — то, что генерации теста нужно от сервиса ИИ.
type LLM interface {
	IsConfigured() bool
	Chat(ctx context.Context, req oai.ChatRequest) (*oai.ChatResponse, error)
}

// QuizReader — чей тест и опубликован ли он.
type QuizReader interface {
	GetQuizByID(ctx context.Context, id uuid.UUID) (*domain.Quiz, error)
}

// QuizDrafter делает черновик теста по теме или тексту репетитора. Черновик —
// это текст в формате вставки: репетитор правит его в обычном окне, проверка
// и сохранение идут через quizzes.Import. Ответ модели сохраняется в
// ai_generation_sessions — пара для оценки промптов и будущего обучения.
type QuizDrafter struct {
	gate     *Gate
	llm      LLM
	quizzes  QuizReader
	tokens   TokenRepository
	sessions GenerationSessionRepository
	// kinds — flag quiz_kinds (multiple, text); kinds2 — quiz_kinds_v2
	// (cloze, order, match): ИИ даёт те же виды, что принимает вставка.
	kinds, kinds2 bool
}

// WithKinds — какие виды вопросов, кроме single, просить у модели.
func (d *QuizDrafter) WithKinds(kinds, kinds2 bool) *QuizDrafter {
	d.kinds, d.kinds2 = kinds, kinds2
	return d
}

func NewQuizDrafter(gate *Gate, llm LLM, quizzes QuizReader, tokens TokenRepository, sessions GenerationSessionRepository) *QuizDrafter {
	return &QuizDrafter{gate: gate, llm: llm, quizzes: quizzes, tokens: tokens, sessions: sessions}
}

// DraftRequest — тема («Present Simple, A1») или учебный текст.
type DraftRequest struct {
	Source string `json:"source"`
	Count  int    `json:"count"`
	Lang   string `json:"lang"`
	// UILang — язык приложения репетитора: на нём служебные слова черновика
	// («Ответ:»). Старые версии его не шлют — тогда язык теста.
	UILang string `json:"ui_lang"`
}

// DraftResponse — черновик и сколько генераций осталось в этом месяце.
type DraftResponse struct {
	Text  string `json:"text"`
	Used  int    `json:"used"`
	Limit int    `json:"limit"`
}

const (
	draftMaxSource    = 6000
	draftMinCount     = 3
	draftMaxCount     = 20
	draftDefaultCount = 10
)

var (
	errDraftSource = domain.NewError("VALIDATION", "source is required (up to 6000 characters)", domain.ErrValidation)
	// ErrAIEmptyDraft — модель не дала ни одного вопроса (отказ по содержанию
	// или испорченный ответ). В лимит не засчитывается.
	ErrAIEmptyDraft = domain.NewError("AI_EMPTY_DRAFT", "no questions were generated, try another topic", domain.ErrValidation)
)

func (d *QuizDrafter) Draft(ctx context.Context, teacherID uuid.UUID, role domain.Role, quizID uuid.UUID, req DraftRequest) (*DraftResponse, error) {
	source := strings.TrimSpace(req.Source)
	if source == "" || len([]rune(source)) > draftMaxSource {
		return nil, errDraftSource
	}
	if err := d.gate.Check(ctx, teacherID, role, FeatureQuizDraft); err != nil {
		return nil, err
	}
	q, err := d.quizzes.GetQuizByID(ctx, quizID)
	if err != nil {
		return nil, fmt.Errorf("ai.Draft quiz: %w", err)
	}
	if q == nil {
		return nil, domain.ErrNotFound
	}
	if q.TeacherID != teacherID {
		return nil, domain.ErrForbidden
	}
	if q.IsPublished {
		return nil, domain.ErrConflict
	}

	count := req.Count
	switch {
	case count == 0:
		count = draftDefaultCount
	case count < draftMinCount:
		count = draftMinCount
	case count > draftMaxCount:
		count = draftMaxCount
	}
	resp, err := d.llm.Chat(ctx, oai.ChatRequest{
		SystemPrompt: prompts.QuizDraftSystem + prompts.QuizDraftKinds(d.kinds, d.kinds2),
		Messages:     []oai.ChatMessage{{Role: "user", Content: prompts.QuizDraftUserPrompt(source, count, req.Lang)}},
		MaxTokens:    250 * count,
		JSONMode:     true,
	})
	if err != nil {
		return nil, fmt.Errorf("ai.Draft chat: %w", err)
	}

	parsed := d.parseDraft(resp.Content)
	// Расход пишется всегда; неудачная попытка — под отдельным ключом, чтобы
	// деньги были видны, а лимит репетитора не уменьшался.
	feature := FeatureQuizDraft
	if len(parsed) == 0 {
		feature = FeatureQuizDraft + "_failed"
	}
	if err := d.tokens.LogUsage(ctx, &domain.AITokenUsage{
		ID: uuid.New(), UserID: teacherID, Model: resp.Model,
		TokensIn: resp.TokensIn, TokensOut: resp.TokensOut, Feature: feature,
		CostUSD: oai.CalcCostUSD(resp.Model, resp.TokensIn, resp.TokensOut), CreatedAt: time.Now(),
	}); err != nil {
		return nil, fmt.Errorf("ai.Draft usage: %w", err)
	}
	if len(parsed) == 0 {
		return nil, ErrAIEmptyDraft
	}
	d.recordSession(ctx, q, resp, len(parsed))

	used, limit, err := d.gate.Quota(ctx, teacherID, FeatureQuizDraft)
	if err != nil {
		return nil, err
	}
	return &DraftResponse{Text: quizzes.FormatQuizText(parsed, cmp.Or(req.UILang, req.Lang)), Used: used, Limit: limit}, nil
}

// recordSession — ответ модели рядом с тестом; итог репетитора допишет
// OnPublish. Ошибка здесь не мешает репетитору получить черновик.
func (d *QuizDrafter) recordSession(ctx context.Context, q *domain.Quiz, resp *oai.ChatResponse, n int) {
	if d.sessions == nil {
		return
	}
	version, raw, groupID := prompts.QuizDraftVersion, resp.Content, q.GroupID
	sess := &domain.AIGenerationSession{
		TeacherID: q.TeacherID, GroupID: &groupID, GeneratedCount: n,
		ModelUsed: resp.Model, PromptTokens: resp.TokensIn, CompletionTokens: resp.TokensOut,
		PromptVersion: &version, RawOutput: &raw, CreatedAt: time.Now(),
	}
	if err := d.sessions.CreateSession(ctx, sess); err != nil {
		slog.WarnContext(ctx, "ai: draft session", slog.Any("err", err))
		return
	}
	if err := d.sessions.LinkQuiz(ctx, sess.ID, q.ID); err != nil {
		slog.WarnContext(ctx, "ai: draft link", slog.Any("err", err))
	}
}

// draftQuestion — вопрос в ответе модели; kind пуст у ответов старого вида.
type draftQuestion struct {
	Kind    string `json:"kind"`
	Text    string `json:"text"`
	Options []struct {
		Text      string `json:"text"`
		IsCorrect bool   `json:"is_correct"`
		Blank     int    `json:"blank"`
		Match     string `json:"match"`
	} `json:"options"`
}

// allowed — вид, который принимает вставка (иначе проверка отметит его).
func (d *QuizDrafter) allowed(kind string) bool {
	switch kind {
	case domain.QuestionSingle:
		return true
	case domain.QuestionMultiple, domain.QuestionText:
		return d.kinds
	case domain.QuestionCloze, domain.QuestionOrder, domain.QuestionMatch:
		return d.kinds2
	}
	return false
}

// parseDraft — вопросы из ответа модели; пустые вопросы и варианты, а также
// вопросы невключённых видов отброшены. Остальное (нет верного, два верных)
// покажет проверка в окне вставки.
func (d *QuizDrafter) parseDraft(raw string) []quizzes.ParsedQuestion {
	var out struct {
		Questions []draftQuestion `json:"questions"`
	}
	if json.Unmarshal([]byte(raw), &out) != nil {
		return nil
	}
	var qs []quizzes.ParsedQuestion
	for _, q := range out.Questions {
		kind := q.Kind
		if kind == "" {
			kind = domain.QuestionSingle
		}
		if !d.allowed(kind) {
			continue
		}
		pq := quizzes.ParsedQuestion{Body: strings.TrimSpace(q.Text), Kind: kind}
		for _, o := range q.Options {
			body := strings.TrimSpace(o.Text)
			match := strings.TrimSpace(o.Match)
			if body == "" || (kind == domain.QuestionMatch && match == "") ||
				(kind == domain.QuestionCloze && o.Blank < 1) {
				continue
			}
			pq.Options = append(pq.Options, quizzes.ParsedOption{
				Body: body, IsCorrect: o.IsCorrect, Blank: o.Blank, Match: match,
			})
		}
		if pq.Body != "" && len(pq.Options) > 0 {
			qs = append(qs, pq)
		}
	}
	return qs
}

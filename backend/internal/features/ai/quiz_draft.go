package ai

import (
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
}

func NewQuizDrafter(gate *Gate, llm LLM, quizzes QuizReader, tokens TokenRepository, sessions GenerationSessionRepository) *QuizDrafter {
	return &QuizDrafter{gate: gate, llm: llm, quizzes: quizzes, tokens: tokens, sessions: sessions}
}

// DraftRequest — тема («Present Simple, A1») или учебный текст.
type DraftRequest struct {
	Source string `json:"source"`
	Count  int    `json:"count"`
	Lang   string `json:"lang"`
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
		SystemPrompt: prompts.QuizDraftSystem,
		Messages:     []oai.ChatMessage{{Role: "user", Content: prompts.QuizDraftUserPrompt(source, count, req.Lang)}},
		MaxTokens:    250 * count,
		Temperature:  0.7,
		JSONMode:     true,
	})
	if err != nil {
		return nil, fmt.Errorf("ai.Draft chat: %w", err)
	}

	parsed := parseDraft(resp.Content)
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
	return &DraftResponse{Text: quizzes.FormatQuizText(parsed), Used: used, Limit: limit}, nil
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

// parseDraft — вопросы из ответа модели; пустые вопросы и варианты отброшены.
// Остальное (нет верного, два верных) покажет проверка в окне вставки.
func parseDraft(raw string) []quizzes.ParsedQuestion {
	var out struct {
		Questions []domain.QuizSnapshotQuestion `json:"questions"`
	}
	if json.Unmarshal([]byte(raw), &out) != nil {
		return nil
	}
	var qs []quizzes.ParsedQuestion
	for _, q := range out.Questions {
		pq := quizzes.ParsedQuestion{Body: strings.TrimSpace(q.Text)}
		for _, o := range q.Options {
			if body := strings.TrimSpace(o.Text); body != "" {
				pq.Options = append(pq.Options, quizzes.ParsedOption{Body: body, IsCorrect: o.IsCorrect})
			}
		}
		if pq.Body != "" && len(pq.Options) > 0 {
			qs = append(qs, pq)
		}
	}
	return qs
}

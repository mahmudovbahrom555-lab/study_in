package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/features/ai/prompts"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/features/dictionary"
	oai "github.com/mahmudovbahrom555-lab/study_in/backend/internal/infrastructure/openai"
)

// WordLookup — перевод слова для «Моего словаря» (docs/design/DICTIONARY.md).
type WordLookup struct {
	gate   *Gate
	llm    LLM
	tokens TokenRepository
}

func NewWordLookup(gate *Gate, llm LLM, tokens TokenRepository) *WordLookup {
	return &WordLookup{gate: gate, llm: llm, tokens: tokens}
}

// ErrNoTranslation — модель не дала перевода (не слово, опечатка, неуместное).
// В лимит не засчитывается; ученик пишет перевод сам.
var ErrNoTranslation = domain.NewError("NO_TRANSLATION", "no translation found, type it yourself", domain.ErrValidation)

func (l *WordLookup) Lookup(ctx context.Context, studentID uuid.UUID, role domain.Role, word, lang string) (*dictionary.Lookup, error) {
	if err := l.gate.Check(ctx, studentID, role, FeatureWordLookup); err != nil {
		return nil, err
	}
	resp, err := l.llm.Chat(ctx, oai.ChatRequest{
		SystemPrompt: prompts.WordLookupSystem,
		Messages:     []oai.ChatMessage{{Role: "user", Content: prompts.WordLookupUserPrompt(word, lang)}},
		MaxTokens:    800,
		JSONMode:     true,
	})
	if err != nil {
		return nil, fmt.Errorf("ai.Lookup chat: %w", err)
	}
	out := parseLookup(resp.Content)
	feature := FeatureWordLookup
	if out == nil {
		feature = FeatureWordLookup + "_failed"
	}
	if err := l.tokens.LogUsage(ctx, &domain.AITokenUsage{
		ID: uuid.New(), UserID: studentID, Model: resp.Model,
		TokensIn: resp.TokensIn, TokensOut: resp.TokensOut, Feature: feature,
		CostUSD: oai.CalcCostUSD(resp.Model, resp.TokensIn, resp.TokensOut), CreatedAt: time.Now(),
	}); err != nil {
		return nil, fmt.Errorf("ai.Lookup usage: %w", err)
	}
	if out == nil {
		return nil, ErrNoTranslation
	}
	return out, nil
}

// parseLookup — непустые короткие строки; без переводов — nil.
func parseLookup(raw string) *dictionary.Lookup {
	var in dictionary.Lookup
	if json.Unmarshal([]byte(raw), &in) != nil {
		return nil
	}
	pick := func(xs []string, n int) []string {
		var out []string
		for _, x := range xs {
			x = strings.Join(strings.Fields(x), " ")
			if x != "" && len([]rune(x)) <= 60 && len(out) < n {
				out = append(out, x)
			}
		}
		return out
	}
	out := &dictionary.Lookup{Translations: pick(in.Translations, 3), Decoys: pick(in.Decoys, 3)}
	if len(out.Translations) == 0 {
		return nil
	}
	return out
}

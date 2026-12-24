package ai

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
)

// Функции ИИ. Ключ совпадает с feature в ai_token_usage: по нему же
// считается месячный лимит и расходы каждой функции.
const (
	FeatureQuizDraft   = "quiz_draft"  // тест по теме или тексту — репетитор
	FeatureQuizFromDoc = "quiz_gen"    // тест из загруженного документа — репетитор
	FeatureMentor      = "mentor"      // ИИ-наставник (чат) — ученик
	FeatureWriting     = "writing"     // проверка сочинений — ученик
	FeatureRecExplain  = "rec_explain" // пояснение рекомендации — репетитор
	FeatureWordLookup  = "word_lookup" // перевод слова в «Мой словарь» — ученик
)

// gateRule — кто может пользоваться функцией и каким флагом APP_FEATURES она
// включается. Без флага функция выключена, даже если ключ OpenAI задан.
type gateRule struct {
	flag  string
	roles []domain.Role
}

// Функции, где ИИ отвечает ученику (а учениками бывают дети), включаются
// только вместе с проверкой согласия родителя и правилами сервиса для
// несовершеннолетних — флаги ai_mentor и ai_writing до этого не включать.
// Исключение — перевод слова (word_lookup): модель получает только слово,
// без данных ученика; так решил владелец 2026-12-24 (docs/design/DICTIONARY.md).
var gateRules = map[string]gateRule{
	FeatureQuizDraft:   {flag: "ai_quizzes", roles: []domain.Role{domain.RoleTeacher}},
	FeatureQuizFromDoc: {flag: "ai_quiz_docs", roles: []domain.Role{domain.RoleTeacher}},
	FeatureMentor:      {flag: "ai_mentor", roles: []domain.Role{domain.RoleStudent}},
	FeatureWriting:     {flag: "ai_writing", roles: []domain.Role{domain.RoleStudent}},
	FeatureRecExplain:  {flag: "ai_insights", roles: []domain.Role{domain.RoleTeacher}},
	FeatureWordLookup:  {flag: "dictionary", roles: []domain.Role{domain.RoleStudent}},
}

var (
	ErrAIDisabled = domain.NewError("AI_DISABLED", "this AI feature is turned off", domain.ErrForbidden)
	ErrAILimit    = domain.NewError("AI_LIMIT", "monthly limit for this AI feature is used up", domain.ErrRateLimit)
)

// UsageCounter — сколько раз пользователь вызвал функцию в этом месяце.
type UsageCounter interface {
	MonthlyCount(ctx context.Context, userID uuid.UUID, feature string) (int, error)
}

// Gate — единая точка, через которую проходит любое обращение к ИИ: включена
// ли функция (флаг + ключ), можно ли этой роли, не исчерпан ли месячный лимит.
// Лимиты меняются переменными окружения, без релиза приложения.
type Gate struct {
	enabled    map[string]bool
	limits     map[string]int // в месяц на пользователя; нет записи или 0 — без лимита
	usage      UsageCounter
	configured func() bool
}

// NewGate: features — APP_FEATURES; configured — задан ли ключ сервиса ИИ.
func NewGate(features []string, limits map[string]int, usage UsageCounter, configured func() bool) *Gate {
	enabled := make(map[string]bool, len(features))
	for _, f := range features {
		enabled[f] = true
	}
	return &Gate{enabled: enabled, limits: limits, usage: usage, configured: configured}
}

// Enabled — функция включена флагом и ключ ИИ задан. Nil-шлюз всё запрещает.
func (g *Gate) Enabled(feature string) bool {
	if g == nil {
		return false
	}
	rule, ok := gateRules[feature]
	return ok && g.enabled[rule.flag] && g.configured != nil && g.configured()
}

// Check — можно ли этому пользователю вызвать функцию прямо сейчас.
func (g *Gate) Check(ctx context.Context, userID uuid.UUID, role domain.Role, feature string) error {
	if !g.Enabled(feature) {
		return ErrAIDisabled
	}
	allowed := false
	for _, r := range gateRules[feature].roles {
		allowed = allowed || r == role
	}
	if !allowed {
		return domain.ErrForbidden
	}
	used, limit, err := g.Quota(ctx, userID, feature)
	if err != nil {
		return err
	}
	if limit > 0 && used >= limit {
		return ErrAILimit
	}
	return nil
}

// Quota — использовано в этом месяце и лимит (0 — без лимита).
func (g *Gate) Quota(ctx context.Context, userID uuid.UUID, feature string) (used, limit int, err error) {
	limit = g.limits[feature]
	if limit <= 0 {
		return 0, 0, nil
	}
	used, err = g.usage.MonthlyCount(ctx, userID, feature)
	if err != nil {
		return 0, 0, fmt.Errorf("ai.Gate usage: %w", err)
	}
	return used, limit, nil
}

package quizzes

import (
	"sort"
	"strings"
	"unicode"

	"github.com/google/uuid"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
)

// checkedAnswer — ответ ученика на один вопрос после проверки.
type checkedAnswer struct {
	correct  bool
	optionID *uuid.UUID // «один верный»
	text     *string    // вписанный ответ или id вариантов через запятую
	body     string     // что показать ученику: вариант(ы) или его текст
}

func kindOrSingle(k string) string {
	if k == "" {
		return domain.QuestionSingle
	}
	return k
}

// checkAnswer проверяет ответ по виду вопроса. raw: «один верный» — id
// варианта; «несколько верных» — id через запятую; «впишите ответ» — текст.
// nil — ответа нет или он не про этот вопрос (чужой id).
func checkAnswer(kind, raw string, opts []*domain.Option) *checkedAnswer {
	switch kind {
	case domain.QuestionText:
		typed := strings.TrimSpace(raw)
		if typed == "" {
			return nil
		}
		got := normalizeAnswer(typed)
		ans := &checkedAnswer{text: &typed, body: typed}
		for _, o := range opts {
			if o.IsCorrect && normalizeAnswer(o.Body) == got {
				ans.correct = true
			}
		}
		return ans
	case domain.QuestionMultiple:
		chosen := map[uuid.UUID]bool{}
		for _, part := range strings.Split(raw, ",") {
			if id, err := uuid.Parse(strings.TrimSpace(part)); err == nil {
				chosen[id] = true
			}
		}
		var ids, bodies []string
		correct, known := true, 0
		for _, o := range opts {
			if chosen[o.ID] {
				known++
				ids = append(ids, o.ID.String())
				bodies = append(bodies, o.Body)
			}
			// засчитывается, только если отмечены ровно верные
			if chosen[o.ID] != o.IsCorrect {
				correct = false
			}
		}
		if known == 0 {
			return nil
		}
		sort.Strings(ids)
		text := strings.Join(ids, ",")
		return &checkedAnswer{correct: correct && known == len(chosen), text: &text, body: strings.Join(bodies, "; ")}
	default:
		id, err := uuid.Parse(strings.TrimSpace(raw))
		if err != nil {
			return nil
		}
		for _, o := range opts {
			if o.ID == id {
				oid := o.ID
				return &checkedAnswer{correct: o.IsCorrect, optionID: &oid, body: o.Body}
			}
		}
		return nil
	}
}

// normalizeAnswer — сравнение вписанного ответа без придирок к регистру,
// пробелам, точке в конце, ё/е и виду апострофа (o‘zbek / o'zbek / oʻzbek).
func normalizeAnswer(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.NewReplacer("‘", "'", "’", "'", "ʻ", "'", "ʼ", "'", "`", "'", "ё", "е", "«", "", "»", "", "\"", "").Replace(s)
	s = strings.Join(strings.Fields(s), " ")
	return strings.TrimRightFunc(s, func(r rune) bool {
		return r == '.' || r == '!' || r == '?' || unicode.IsSpace(r)
	})
}

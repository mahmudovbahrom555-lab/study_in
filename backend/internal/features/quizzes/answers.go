package quizzes

import (
	"encoding/json"
	"slices"
	"sort"
	"strings"
	"unicode"

	"github.com/google/uuid"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
)

// checkedAnswer — ответ ученика на один вопрос после проверки.
type checkedAnswer struct {
	correct  bool       // всё верно
	earned   int16      // баллов: у пропусков и пар — за каждый верный, иначе 0/1
	optionID *uuid.UUID // «один верный»
	text     *string    // вписанный ответ или id вариантов через запятую
	body     string     // что показать ученику: вариант(ы) или его текст
	// almost — неверно, но от верного отличается одной буквой (опечатка).
	// Баллы не меняет: в языковом тесте написание — тоже то, что проверяют;
	// ученик видит «Почти — проверьте написание» вместо «Неверно».
	almost bool
}

// partialKind — вид, где баллы начисляются за каждый пропуск или пару.
func partialKind(k string) bool {
	return k == domain.QuestionCloze || k == domain.QuestionMatch
}

// correctText — правильный ответ для показа ученику после попытки.
func correctText(kind string, opts []*domain.Option) string {
	var parts []string
	switch kind {
	case domain.QuestionCloze:
		// Первый допустимый ответ каждого пропуска — по номеру пропуска.
		first := map[int16]string{}
		var blanks int16
		for _, o := range opts {
			if o.Blank == nil {
				continue
			}
			if _, ok := first[*o.Blank]; !ok {
				first[*o.Blank] = o.Body
			}
			blanks = max(blanks, *o.Blank)
		}
		for n := int16(1); n <= blanks; n++ {
			parts = append(parts, first[n])
		}
		return strings.Join(parts, " · ")
	case domain.QuestionOrder:
		sorted := slices.Clone(opts)
		sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Position < sorted[j].Position })
		for _, o := range sorted {
			parts = append(parts, o.Body)
		}
		return strings.Join(parts, " ")
	case domain.QuestionMatch:
		for _, o := range opts {
			if o.Match != nil {
				parts = append(parts, o.Body+" = "+*o.Match)
			}
		}
		return strings.Join(parts, "; ")
	}
	for _, o := range opts {
		if o.IsCorrect {
			parts = append(parts, o.Body)
		}
	}
	return strings.Join(parts, "; ")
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
	case domain.QuestionCloze:
		return checkCloze(raw, opts)
	case domain.QuestionOrder:
		return checkOrder(raw, opts)
	case domain.QuestionMatch:
		return checkMatch(raw, opts)
	case domain.QuestionText:
		typed := strings.TrimSpace(raw)
		if typed == "" {
			return nil
		}
		got := normalizeAnswer(typed)
		ans := &checkedAnswer{text: &typed, body: typed}
		var accepted []string
		for _, o := range opts {
			if o.IsCorrect {
				accepted = append(accepted, normalizeAnswer(o.Body))
			}
		}
		ans.correct = slices.Contains(accepted, got)
		ans.almost = !ans.correct && nearMissAny(got, accepted)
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

// checkCloze: raw — JSON-массив ответов по порядку пропусков. Балл за каждый
// верный пропуск.
func checkCloze(raw string, opts []*domain.Option) *checkedAnswer {
	var typed []string
	if json.Unmarshal([]byte(raw), &typed) != nil || len(typed) == 0 {
		return nil
	}
	accepted := map[int16][]string{}
	var blanks int16
	for _, o := range opts {
		if o.Blank != nil {
			accepted[*o.Blank] = append(accepted[*o.Blank], normalizeAnswer(o.Body))
			blanks = max(blanks, *o.Blank)
		}
	}
	var earned int16
	almost := false
	shown := make([]string, len(typed))
	for i, t := range typed {
		shown[i] = strings.TrimSpace(t)
		got, ok := normalizeAnswer(t), accepted[int16(i+1)]
		if slices.Contains(ok, got) {
			earned++
		} else if nearMissAny(got, ok) {
			almost = true
		}
	}
	if strings.Join(shown, "") == "" {
		return nil
	}
	text := raw
	correct := earned == blanks
	return &checkedAnswer{correct: correct, almost: !correct && almost, earned: earned, text: &text, body: strings.Join(shown, " · ")}
}

// checkOrder: raw — id кусочков через запятую в порядке ученика. Сравниваются
// тексты, а не id: два одинаковых слова можно поставить в любом порядке.
func checkOrder(raw string, opts []*domain.Option) *checkedAnswer {
	byID := map[uuid.UUID]*domain.Option{}
	for _, o := range opts {
		byID[o.ID] = o
	}
	var got []string
	for _, part := range strings.Split(raw, ",") {
		id, err := uuid.Parse(strings.TrimSpace(part))
		if err != nil || byID[id] == nil {
			continue
		}
		got = append(got, byID[id].Body)
	}
	if len(got) == 0 {
		return nil
	}
	want := make([]*domain.Option, len(opts))
	copy(want, opts)
	sort.SliceStable(want, func(i, j int) bool { return want[i].Position < want[j].Position })
	correct := len(got) == len(want)
	for i := 0; correct && i < len(want); i++ {
		correct = normalizeAnswer(got[i]) == normalizeAnswer(want[i].Body)
	}
	text := raw
	return &checkedAnswer{correct: correct, text: &text, body: strings.Join(got, " ")}
}

// checkMatch: raw — JSON {id левой части: выбранная правая}. Балл за каждую пару.
func checkMatch(raw string, opts []*domain.Option) *checkedAnswer {
	var picks map[string]string
	if json.Unmarshal([]byte(raw), &picks) != nil || len(picks) == 0 {
		return nil
	}
	var earned int16
	var shown []string
	for _, o := range opts {
		pick, ok := picks[o.ID.String()]
		if !ok {
			continue
		}
		shown = append(shown, o.Body+" = "+pick)
		if o.Match != nil && normalizeAnswer(pick) == normalizeAnswer(*o.Match) {
			earned++
		}
	}
	if len(shown) == 0 {
		return nil
	}
	text := raw
	return &checkedAnswer{correct: int(earned) == len(opts), earned: earned, text: &text, body: strings.Join(shown, "; ")}
}

// nearMissAny — got отличается одной буквой хотя бы от одного верного ответа.
func nearMissAny(got string, accepted []string) bool {
	for _, a := range accepted {
		if nearMiss(got, a) {
			return true
		}
	}
	return false
}

// nearMiss — опечатка в одну букву: лишняя, пропущенная, другая или две
// соседние переставлены. Только для слов длиннее 4 букв (в коротких одна
// буква — уже другое слово: «go»/«do») и не для чисел (12 и 21 — разные).
func nearMiss(got, want string) bool {
	g, w := []rune(got), []rune(want)
	if len(w) <= 4 || got == want || hasDigit(w) || hasDigit(g) {
		return false
	}
	if d := len(g) - len(w); d < -1 || d > 1 {
		return false
	}
	return editDistanceAtMostOne(g, w)
}

func hasDigit(r []rune) bool {
	return slices.ContainsFunc(r, unicode.IsDigit)
}

// editDistanceAtMostOne — расстояние Дамерау–Левенштейна не больше 1.
func editDistanceAtMostOne(a, b []rune) bool {
	i := 0
	for i < len(a) && i < len(b) && a[i] == b[i] {
		i++
	}
	switch {
	case len(a) == len(b):
		if i == len(a) {
			return true
		}
		// замена одной буквы или перестановка двух соседних
		if string(a[i+1:]) == string(b[i+1:]) {
			return true
		}
		return i+1 < len(a) && a[i] == b[i+1] && a[i+1] == b[i] && string(a[i+2:]) == string(b[i+2:])
	case len(a) == len(b)+1:
		return string(a[i+1:]) == string(b[i:]) // лишняя буква у ученика
	default:
		return string(a[i:]) == string(b[i+1:]) // пропущена буква
	}
}

// IsCorrect — верен ли ответ ученика по правилам вида вопроса (для живого
// теста: те же правила, что в обычном).
func IsCorrect(kind, raw string, opts []*domain.Option) bool {
	a := checkAnswer(kindOrSingle(kind), raw, opts)
	return a != nil && a.correct
}

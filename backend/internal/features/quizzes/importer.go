package quizzes

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
)

// Разбор теста, вставленного текстом (из Word, Telegram, сайта). Понимает то,
// как репетиторы обычно хранят тесты:
//
//	1. Вопрос                 — номер «1.» / «1)» / «Q1.» / «Вопрос 1.»
//	a) вариант                — буквы a–f или а–е, либо «- вариант»
//	b) *правильный вариант    — «*» / «+» в начале или конце, «✓», «(+)»
//	Ответы: 1-b, 2-a          — или ключ в конце (Ответы / Javoblar / Answers / Key)
//
// Виды вопросов: отмечено несколько верных — «несколько верных»; под
// вопросом без вариантов строка «Ответ: go; goes» — «впишите ответ»
// (допустимые ответы через «;»).
//
// Вопросы без номеров разделяются пустой строкой. Результат — черновик:
// репетитор проверяет его перед сохранением, поэтому сомнительные места
// попадают в Problems, а не угадываются.

// ParsedOption — вариант ответа из текста.
type ParsedOption struct {
	Body      string `json:"body"`
	IsCorrect bool   `json:"is_correct"`
}

// ParsedQuestion — вопрос из текста.
type ParsedQuestion struct {
	Body string `json:"body"`
	// Kind — domain.QuestionSingle | QuestionMultiple | QuestionText; у «впишите
	// ответ» Options — допустимые ответы (все IsCorrect).
	Kind    string         `json:"kind"`
	Options []ParsedOption `json:"options"`
	// Problems — что не так с вопросом (нет правильного ответа, их несколько,
	// меньше двух вариантов). Пусто — вопрос готов.
	Problems []string `json:"problems,omitempty"`
}

const (
	problemNoCorrect   = "no_correct"   // не отмечен правильный ответ
	problemManyCorrect = "many_correct" // отмечено несколько правильных
	problemFewOptions  = "few_options"  // меньше двух вариантов
	problemTooLong     = "too_long"     // текст длиннее допустимого
	problemKindOff     = "kind_off"     // вид вопроса ещё не включён (quiz_kinds)
)

var (
	reQuestion = regexp.MustCompile(`^(?i:q|в|вопрос|savol|question)?\s*(\d{1,3})\s*[.)]\s*(.+)$`)
	reOption   = regexp.MustCompile(`^([a-fA-Fа-еА-Е])\s*[).]\s*(.*)$`)
	reBullet   = regexp.MustCompile(`^[-•–]\s+(.+)$`)
	reKeyHead  = regexp.MustCompile(`^(?i:ответы|ответ|ключ|answers?|key|javoblar|kalit(?:lar)?)\s*[:\-–]?\s*(.*)$`)
	reKeyPair  = regexp.MustCompile(`(\d{1,3})\s*[-–.)=:]?\s*([a-fA-Fа-еА-Е])\b`)
	// Ответ под вопросом без вариантов: «Ответ: go; goes».
	reAnswer = regexp.MustCompile(`^(?i:правильный ответ|ответ|answer|javob|to['‘’ʻ]?g['‘’ʻ]?ri javob)\s*[:\-–]\s*(.+)$`)
	// Строка целиком из пар «1-b, 2-a» — это ключ, а не вписанный ответ.
	reKeyOnly = regexp.MustCompile(`^(?:\s*\d{1,3}\s*[-–.)=:]?\s*[a-fA-Fа-еА-Е]\b[\s,;.]*)+$`)
)

// letterIndex: a/а → 0, b/б → 1 … Кириллица идёт по порядку «а б в г д е».
func letterIndex(r rune) int {
	switch {
	case r >= 'a' && r <= 'f':
		return int(r - 'a')
	case r >= 'A' && r <= 'F':
		return int(r - 'A')
	case r >= 'а' && r <= 'е':
		return int(r - 'а')
	case r >= 'А' && r <= 'Е':
		return int(r - 'А')
	}
	return -1
}

// stripCorrectMark убирает пометку правильного ответа и говорит, была ли она.
func stripCorrectMark(s string) (string, bool) {
	s = strings.TrimSpace(s)
	marked := false
	for _, p := range []string{"*", "+", "✓", "✔", "✅"} {
		if strings.HasPrefix(s, p) {
			s, marked = strings.TrimSpace(strings.TrimPrefix(s, p)), true
		}
		if strings.HasSuffix(s, p) {
			s, marked = strings.TrimSpace(strings.TrimSuffix(s, p)), true
		}
	}
	for _, p := range []string{"(+)", "(*)", "(правильный)", "(to‘g‘ri)", "(correct)"} {
		if strings.HasSuffix(strings.ToLower(s), p) {
			s, marked = strings.TrimSpace(s[:len(s)-len(p)]), true
		}
	}
	return s, marked
}

// ParseQuizText разбирает текст теста в черновик вопросов.
func ParseQuizText(text string) []ParsedQuestion {
	type q struct {
		num     int
		body    []string
		opts    []ParsedOption
		answers []string // «впишите ответ»
	}
	var qs []*q
	var cur *q
	key := map[int]int{}
	inKey := false

	flush := func() {
		if cur != nil && (len(cur.body) > 0 || len(cur.opts) > 0 || len(cur.answers) > 0) {
			qs = append(qs, cur)
		}
		cur = nil
	}
	readKey := func(s string) {
		for _, m := range reKeyPair.FindAllStringSubmatch(s, -1) {
			n, _ := strconv.Atoi(m[1])
			r, _ := utf8.DecodeRuneInString(m[2])
			if idx := letterIndex(r); idx >= 0 {
				key[n] = idx
			}
		}
	}

	for _, raw := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		line := strings.TrimSpace(raw)
		if inKey {
			readKey(line)
			continue
		}
		if line == "" {
			// Пустая строка завершает вопрос, у которого уже есть варианты.
			if cur != nil && len(cur.opts) > 0 {
				flush()
			}
			continue
		}
		if m := reAnswer.FindStringSubmatch(line); m != nil && cur != nil &&
			len(cur.body) > 0 && len(cur.opts) == 0 && !reKeyOnly.MatchString(m[1]) {
			for _, a := range strings.Split(m[1], ";") {
				if a = strings.TrimSpace(a); a != "" {
					cur.answers = append(cur.answers, a)
				}
			}
			flush()
			continue
		}
		if m := reKeyHead.FindStringSubmatch(line); m != nil {
			flush()
			inKey = true
			readKey(m[1])
			continue
		}
		if m := reOption.FindStringSubmatch(line); m != nil && cur != nil && len(cur.body) > 0 {
			body, ok := stripCorrectMark(m[2])
			cur.opts = append(cur.opts, ParsedOption{Body: body, IsCorrect: ok})
			continue
		}
		if m := reBullet.FindStringSubmatch(line); m != nil && cur != nil && len(cur.body) > 0 {
			body, ok := stripCorrectMark(m[1])
			cur.opts = append(cur.opts, ParsedOption{Body: body, IsCorrect: ok})
			continue
		}
		if m := reQuestion.FindStringSubmatch(line); m != nil {
			flush()
			n, _ := strconv.Atoi(m[1])
			cur = &q{num: n, body: []string{strings.TrimSpace(m[2])}}
			continue
		}
		switch {
		case cur == nil:
			cur = &q{body: []string{line}}
		case len(cur.opts) == 0:
			cur.body = append(cur.body, line)
		default:
			// Строка после вариантов без пустой строки: продолжение варианта.
			last := &cur.opts[len(cur.opts)-1]
			last.Body = strings.TrimSpace(last.Body + " " + line)
		}
	}
	flush()

	out := make([]ParsedQuestion, 0, len(qs))
	for i, x := range qs {
		pq := ParsedQuestion{Body: strings.Join(x.body, "\n"), Kind: domain.QuestionSingle, Options: x.opts}
		if len(x.answers) > 0 {
			pq.Kind = domain.QuestionText
			pq.Options = nil
			for _, a := range x.answers {
				pq.Options = append(pq.Options, ParsedOption{Body: a, IsCorrect: true})
			}
		}
		num := x.num
		if num == 0 {
			num = i + 1
		}
		if idx, ok := key[num]; ok && idx < len(pq.Options) {
			for j := range pq.Options {
				pq.Options[j].IsCorrect = j == idx
			}
		}
		correct := 0
		for _, o := range pq.Options {
			if o.IsCorrect {
				correct++
			}
			if utf8.RuneCountInString(o.Body) > 500 {
				pq.Problems = appendOnce(pq.Problems, problemTooLong)
			}
		}
		if utf8.RuneCountInString(pq.Body) > 2000 {
			pq.Problems = appendOnce(pq.Problems, problemTooLong)
		}
		switch {
		case pq.Kind == domain.QuestionText:
			// хотя бы один допустимый ответ есть — иначе это не «впишите ответ»
		case len(pq.Options) < 2:
			pq.Problems = append(pq.Problems, problemFewOptions)
		case correct == 0:
			pq.Problems = append(pq.Problems, problemNoCorrect)
		case correct > 1:
			pq.Kind = domain.QuestionMultiple
		}
		out = append(out, pq)
	}
	return out
}

func appendOnce(list []string, v string) []string {
	for _, x := range list {
		if x == v {
			return list
		}
	}
	return append(list, v)
}

// optionLetters — буквы, которые понимает ParseQuizText (a–f).
const optionLetters = "abcdef"

// FormatQuizText — обратное к ParseQuizText: вопросы в том же текстовом виде,
// в каком репетитор вставляет тест. Так тест от ИИ открывается в обычном окне
// вставки, и репетитор правит и проверяет его тем же способом. Переносы строк
// внутри текста заменяются пробелами, лишние варианты (больше шести) отброшены.
func FormatQuizText(qs []ParsedQuestion) string {
	var b strings.Builder
	for i, q := range qs {
		if i > 0 {
			b.WriteString("\n")
		}
		fmt.Fprintf(&b, "%d. %s\n", i+1, oneLine(q.Body))
		if q.Kind == domain.QuestionText {
			answers := make([]string, 0, len(q.Options))
			for _, o := range q.Options {
				answers = append(answers, oneLine(o.Body))
			}
			fmt.Fprintf(&b, "Ответ: %s\n", strings.Join(answers, "; "))
			continue
		}
		for j, o := range q.Options {
			if j >= len(optionLetters) {
				break
			}
			body, _ := stripCorrectMark(oneLine(o.Body))
			mark := ""
			if o.IsCorrect {
				mark = "*"
			}
			fmt.Fprintf(&b, "%c) %s%s\n", optionLetters[j], mark, body)
		}
	}
	return b.String()
}

func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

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
// (допустимые ответы через «;»). Волна 1:
//
//	I [went|go] to the park. It [was] sunny.   — пропуски в тексте (cloze)
//	Порядок: I / go / to school                — соберите предложение
//	apple = olma                               — пары (две строки и больше)
//
// Вопросы без номеров разделяются пустой строкой. Результат — черновик:
// репетитор проверяет его перед сохранением, поэтому сомнительные места
// попадают в Problems, а не угадываются.

// ParsedOption — вариант ответа из текста.
type ParsedOption struct {
	Body      string `json:"body"`
	IsCorrect bool   `json:"is_correct"`
	Blank     int    `json:"blank,omitempty"` // cloze: номер пропуска (с 1)
	Match     string `json:"match,omitempty"` // match: правая часть пары
}

// ParsedQuestion — вопрос из текста.
type ParsedQuestion struct {
	Body string `json:"body"`
	// Number — номер вопроса, по которому к нему применяется ключ ответов
	// (из текста или по порядку). Приложение дописывает ключ «Ответы: 3-b».
	Number int `json:"number"`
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
	// Соберите предложение: «Порядок: I / go / to school».
	reOrder = regexp.MustCompile(`^(?i:порядок|tartib|order)\s*:\s*(.+)$`)
	// Пара «apple = olma» — знак «=» с пробелами вокруг.
	rePair = regexp.MustCompile(`^(.+?)\s+=\s+(.+)$`)
	// Пропуск в тексте: [went] или [went|go].
	reBlank = regexp.MustCompile(`\[([^\[\]\n]+)\]`)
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

// keyCell — ячейка таблицы ответов: номер вопроса, буква ответа или пустая.
type keyCell struct {
	num    int // > 0 — номер вопроса
	letter int // индекс ответа; -1 — пустая ячейка
}

// keyCells — строка таблицы ответов, если она вся из номеров и букв. Word
// разделяет ячейки табуляцией: пустая ячейка между ними тоже считается,
// иначе ответы съедут.
func keyCells(raw string) ([]keyCell, bool) {
	raw = strings.Trim(raw, " \r")
	var fields []string
	if strings.Contains(raw, "\t") {
		fields = strings.Split(raw, "\t")
	} else {
		fields = strings.Fields(raw)
	}
	cells := make([]keyCell, 0, len(fields))
	for _, f := range fields {
		f = strings.TrimRight(strings.TrimSpace(f), ".)")
		if n, err := strconv.Atoi(f); err == nil && n > 0 && n < 1000 {
			cells = append(cells, keyCell{num: n})
			continue
		}
		r, size := utf8.DecodeRuneInString(f)
		switch {
		case f == "":
			cells = append(cells, keyCell{letter: -1})
		case size == len(f) && letterIndex(r) >= 0:
			cells = append(cells, keyCell{letter: letterIndex(r)})
		default:
			return nil, false
		}
	}
	return cells, len(cells) > 0
}

// keyFromCells: подряд идущие номера и подряд идущие ответы за ними
// сопоставляются по порядку — «1 2 3 / b a c» (строками), «1 / b / 2 / a»
// (по ячейке на строку) и «1 b» в одной строке. Уже известные номера
// (ключ строкой «Ответы: 3-a», в том числе отмеченный касанием) не меняются.
func keyFromCells(cells []keyCell, key map[int]int) {
	var nums []int
	for i := 0; i < len(cells); {
		if cells[i].num > 0 {
			nums = append(nums, cells[i].num)
			i++
			continue
		}
		j := 0
		for ; i < len(cells) && cells[i].num == 0; i++ {
			if j < len(nums) && cells[i].letter >= 0 {
				if _, ok := key[nums[j]]; !ok {
					key[nums[j]] = cells[i].letter
				}
			}
			j++
		}
		nums = nums[:0]
	}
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
		answers []string    // «впишите ответ»
		order   []string    // соберите предложение, в верном порядке
		pairs   [][2]string // пары
	}
	var qs []*q
	var cur *q
	key := map[int]int{}
	inKey := false
	var cells []keyCell // таблица ответов, читается после всего текста

	flush := func() {
		if cur != nil && (len(cur.body) > 0 || len(cur.opts) > 0 || len(cur.answers) > 0 ||
			len(cur.order) > 0 || len(cur.pairs) > 0) {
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
			if c, ok := keyCells(raw); ok {
				cells = append(cells, c...)
			} else {
				readKey(line)
			}
			continue
		}
		if line == "" {
			// Пустая строка завершает вопрос, у которого уже есть варианты или пары.
			if cur != nil && (len(cur.opts) > 0 || len(cur.pairs) > 1) {
				flush()
			}
			continue
		}
		bare := cur != nil && len(cur.body) > 0 && len(cur.opts) == 0 && len(cur.answers) == 0
		if m := reOrder.FindStringSubmatch(line); m != nil && bare && len(cur.pairs) == 0 {
			for _, part := range strings.Split(m[1], "/") {
				if part = strings.TrimSpace(part); part != "" {
					cur.order = append(cur.order, part)
				}
			}
			flush()
			continue
		}
		if m := rePair.FindStringSubmatch(line); m != nil && bare && !reQuestion.MatchString(line) {
			cur.pairs = append(cur.pairs, [2]string{strings.TrimSpace(m[1]), strings.TrimSpace(m[2])})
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
			if c, ok := keyCells(m[1]); ok {
				cells = append(cells, c...)
			} else {
				readKey(m[1])
			}
			continue
		}
		// Таблица ответов без заголовка после вопросов: «1 2 3» или «1 b».
		if c, ok := keyCells(raw); ok && len(c) > 1 && c[0].num > 0 &&
			((cur != nil && len(cur.opts) > 0) || (cur == nil && len(qs) > 0)) {
			flush()
			inKey = true
			cells = append(cells, c...)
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
	keyFromCells(cells, key)

	out := make([]ParsedQuestion, 0, len(qs))
	for i, x := range qs {
		// Одна строка «a = b» — не пары, а продолжение текста вопроса.
		if len(x.pairs) == 1 {
			x.body = append(x.body, x.pairs[0][0]+" = "+x.pairs[0][1])
			x.pairs = nil
		}
		pq := ParsedQuestion{Body: strings.Join(x.body, "\n"), Kind: domain.QuestionSingle, Options: x.opts}
		switch {
		case len(x.order) > 0:
			pq.Kind = domain.QuestionOrder
			for _, w := range x.order {
				pq.Options = append(pq.Options, ParsedOption{Body: w, IsCorrect: true})
			}
		case len(x.pairs) > 0:
			pq.Kind = domain.QuestionMatch
			for _, p := range x.pairs {
				pq.Options = append(pq.Options, ParsedOption{Body: p[0], Match: p[1], IsCorrect: true})
			}
		case len(x.opts) == 0 && len(x.answers) == 0 && reBlank.MatchString(pq.Body):
			pq.Kind = domain.QuestionCloze
			pq.Body, pq.Options = parseBlanks(pq.Body)
		}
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
		pq.Number = num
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
		case pq.Kind == domain.QuestionText, pq.Kind == domain.QuestionCloze:
			// ответ есть по построению
		case pq.Kind == domain.QuestionOrder || pq.Kind == domain.QuestionMatch:
			if len(pq.Options) < 2 {
				pq.Problems = append(pq.Problems, problemFewOptions)
			}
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

// parseBlanks: «I [went|go] home» → «I {1} home» и допустимые ответы пропуска 1.
func parseBlanks(body string) (string, []ParsedOption) {
	var opts []ParsedOption
	n := 0
	out := reBlank.ReplaceAllStringFunc(body, func(m string) string {
		n++
		for _, a := range strings.Split(m[1:len(m)-1], "|") {
			if a = strings.TrimSpace(a); a != "" {
				opts = append(opts, ParsedOption{Body: a, IsCorrect: true, Blank: n})
			}
		}
		return fmt.Sprintf("{%d}", n)
	})
	return out, opts
}

// QuestionPoints — баллов за вопрос: у пропусков и пар — по одному за каждый.
func QuestionPoints(q ParsedQuestion) int16 {
	switch q.Kind {
	case domain.QuestionCloze:
		blanks := 0
		for _, o := range q.Options {
			blanks = max(blanks, o.Blank)
		}
		return int16(max(blanks, 1))
	case domain.QuestionMatch:
		return int16(max(len(q.Options), 1))
	}
	return 1
}

func appendOnce(list []string, v string) []string {
	for _, x := range list {
		if x == v {
			return list
		}
	}
	return append(list, v)
}

// formatLabels — служебные слова FormatQuizText; все есть в reAnswer/reOrder.
var formatLabels = map[string]struct{ answer, order string }{
	"ru": {"Ответ", "Порядок"},
	"uz": {"Javob", "Tartib"},
	"en": {"Answer", "Order"},
}

// optionLetters — буквы, которые понимает ParseQuizText (a–f).
const optionLetters = "abcdef"

// FormatQuizText — обратное к ParseQuizText: вопросы в том же текстовом виде,
// в каком репетитор вставляет тест. Так тест от ИИ открывается в обычном окне
// вставки, и репетитор правит и проверяет его тем же способом. Переносы строк
// внутри текста заменяются пробелами, лишние варианты (больше шести) отброшены.
// lang (ru | uz | en) — язык служебных слов «Ответ:» и «Порядок:»; разбор
// понимает все три.
func FormatQuizText(qs []ParsedQuestion, lang string) string {
	label, ok := formatLabels[lang]
	if !ok {
		label = formatLabels["ru"]
	}
	var b strings.Builder
	for i, q := range qs {
		if i > 0 {
			b.WriteString("\n")
		}
		switch q.Kind {
		case domain.QuestionCloze:
			// Текст для чтения — с переносами строк, как его написал репетитор.
			fmt.Fprintf(&b, "%d. %s\n", i+1, fillBlanks(q))
			continue
		case domain.QuestionOrder:
			parts := make([]string, 0, len(q.Options))
			for _, o := range q.Options {
				parts = append(parts, oneLine(o.Body))
			}
			fmt.Fprintf(&b, "%d. %s\n%s: %s\n", i+1, oneLine(q.Body), label.order, strings.Join(parts, " / "))
			continue
		case domain.QuestionMatch:
			fmt.Fprintf(&b, "%d. %s\n", i+1, oneLine(q.Body))
			for _, o := range q.Options {
				fmt.Fprintf(&b, "%s = %s\n", oneLine(o.Body), oneLine(o.Match))
			}
			continue
		}
		fmt.Fprintf(&b, "%d. %s\n", i+1, oneLine(q.Body))
		if q.Kind == domain.QuestionText {
			answers := make([]string, 0, len(q.Options))
			for _, o := range q.Options {
				answers = append(answers, oneLine(o.Body))
			}
			fmt.Fprintf(&b, "%s: %s\n", label.answer, strings.Join(answers, "; "))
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

// fillBlanks возвращает в текст пропусков их ответы: {1} → [went|go].
func fillBlanks(q ParsedQuestion) string {
	body := q.Body
	for n := 1; strings.Contains(body, fmt.Sprintf("{%d}", n)); n++ {
		var answers []string
		for _, o := range q.Options {
			if o.Blank == n {
				answers = append(answers, oneLine(o.Body))
			}
		}
		body = strings.Replace(body, fmt.Sprintf("{%d}", n), "["+strings.Join(answers, "|")+"]", 1)
	}
	return body
}

func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

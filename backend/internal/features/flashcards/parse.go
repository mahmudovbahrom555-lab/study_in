package flashcards

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// Строка колоды: «apple = olma» (пробелы вокруг «=» не обязательны:
// «apple=olma»), табуляция (вставка из Excel), «apple — olma», «apple - olma».
// Тире — только с пробелами, иначе «well-known» разорвалось бы пополам.
var reCard = regexp.MustCompile(`^(.+?)(?:\s*=\s*|\t+|\s+[—–-]\s+)(.+)$`)

// Нумерация списка в начале строки: «1. », «2) », «- », «• ».
var reListPrefix = regexp.MustCompile(`^(?:\d{1,3}[.)]\s+|[-•*]\s+)`)

const (
	maxCards    = 500
	maxCardText = 300
)

type parsedCard struct{ front, back string }

// parseDeck разбирает колоду из текста. Повторы слова пропускает молча
// (вторая копия только мешала бы); skipped — непустые строки, которые не
// удалось понять: репетитору стоит о них сказать.
func parseDeck(text string) (out []parsedCard, skipped int) {
	seen := map[string]bool{}
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		line = reListPrefix.ReplaceAllString(strings.TrimSpace(line), "")
		if line == "" {
			continue
		}
		m := reCard.FindStringSubmatch(line)
		if m == nil {
			skipped++
			continue
		}
		front, back := strings.TrimSpace(m[1]), strings.TrimSpace(m[2])
		if front == "" || back == "" || utf8.RuneCountInString(front) > maxCardText || utf8.RuneCountInString(back) > maxCardText {
			skipped++
			continue
		}
		key := strings.ToLower(front)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, parsedCard{front, back})
		if len(out) == maxCards {
			break
		}
	}
	return out, skipped
}

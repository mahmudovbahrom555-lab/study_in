package flashcards

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// Строка колоды: «apple = olma», «apple — olma», «apple - olma» (с пробелами).
var reCard = regexp.MustCompile(`^(.+?)\s+(?:=|—|–|-)\s+(.+)$`)

// Нумерация списка в начале строки: «1. », «2) », «- », «• ».
var reListPrefix = regexp.MustCompile(`^(?:\d{1,3}[.)]\s+|[-•*]\s+)`)

const (
	maxCards    = 500
	maxCardText = 300
)

type parsedCard struct{ front, back string }

// parseDeck разбирает колоду из текста; строки без разделителя пропускаются,
// повторы слова — тоже (вторая копия только мешала бы).
func parseDeck(text string) []parsedCard {
	seen := map[string]bool{}
	var out []parsedCard
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		line = reListPrefix.ReplaceAllString(strings.TrimSpace(line), "")
		m := reCard.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		front, back := strings.TrimSpace(m[1]), strings.TrimSpace(m[2])
		if front == "" || back == "" || utf8.RuneCountInString(front) > maxCardText || utf8.RuneCountInString(back) > maxCardText {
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
	return out
}

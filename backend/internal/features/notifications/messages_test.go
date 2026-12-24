package notifications

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRender_AllKindsAllLanguagesNoPlaceholdersLeft(t *testing.T) {
	p := map[string]string{"student": "Ali", "group": "English A1", "title": "Essay", "score": "90/100", "status": "пропуск занятия", "date": "09.12.2026", "left": "1", "time": "17:00",
		"url": "https://meet.google.com/abc-defg-hij", "week": "08.12–14.12", "grades": "3", "avg": "85%", "absences": "1", "late": "0", "overdue": "1", "package": "7/8"}
	for kind := range messages {
		for _, lang := range []string{"ru", "uz", "en", "xx"} {
			title, body, ok := render(kind, lang, p)
			assert.True(t, ok)
			assert.NotContains(t, title+body, "{", "%s/%s", kind, lang)
			assert.NotEmpty(t, strings.TrimSpace(title))
		}
	}
	title, body, _ := render(KindJoinRequest, "uz", p)
	assert.Equal(t, "Guruhga yangi ariza", title)
	assert.Contains(t, body, "Ali")
	assert.Equal(t, "missed the lesson", StatusWord("absent", "en"))
	assert.Equal(t, "опоздание", StatusWord("late", "xx"), "неизвестный язык — русский")
}

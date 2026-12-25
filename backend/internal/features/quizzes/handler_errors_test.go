package quizzes

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Ошибка с кодом доходит до приложения с этим кодом и верным статусом, а не
// 500 (пустой тест при публикации отдавал INTERNAL_ERROR).
func TestWriteServiceError_KeepsCodes(t *testing.T) {
	for _, c := range []struct {
		err    error
		status int
		code   string
	}{
		{errQuizEmpty, http.StatusBadRequest, "QUIZ_EMPTY"},
		{errTimeUp, http.StatusConflict, "TIME_UP"},
		{errNoInstantFeedback, http.StatusForbidden, "NO_INSTANT_FEEDBACK"},
		{errAudioFile, http.StatusBadRequest, "AUDIO_FILE_INVALID"},
	} {
		rec := httptest.NewRecorder()
		writeServiceError(rec, c.err)
		var body struct {
			Error struct{ Code string } `json:"error"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &body)
		if rec.Code != c.status || body.Error.Code != c.code {
			t.Errorf("%s: got %d %q", c.code, rec.Code, body.Error.Code)
		}
	}
}

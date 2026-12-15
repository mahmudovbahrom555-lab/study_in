package ai

import (
	"context"
	"encoding/json"
	"log/slog"
	"strings"

	"github.com/google/uuid"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
)

// OnPublish implements quizzes.PublishObserver: when a tutor publishes a quiz the
// AI generated, the published version is saved next to the model's raw answer.
// The pair "model output → what the tutor actually gave students" is the dataset
// for evaluating prompts and, later, training our own model. Quizzes not made
// by AI are skipped. Errors are logged, publishing never fails because of this.
func (s *Service) OnPublish(ctx context.Context, quizID uuid.UUID, final []domain.QuizSnapshotQuestion) {
	if s.genSess == nil {
		return
	}
	sessionID, raw, ok, err := s.genSess.RawOutputByQuiz(ctx, quizID)
	if err != nil {
		slog.WarnContext(ctx, "ai: raw output by quiz", slog.Any("err", err))
		return
	}
	if !ok {
		return
	}
	snapshot, err := json.Marshal(final)
	if err != nil {
		slog.WarnContext(ctx, "ai: marshal final quiz", slog.Any("err", err))
		return
	}
	if err := s.genSess.SaveFinal(ctx, sessionID, snapshot, countEdited(raw, final)); err != nil {
		slog.WarnContext(ctx, "ai: save final quiz", slog.Any("err", err))
	}
}

// countEdited — how many published questions are not exactly one of the
// generated ones (same text, same options in the same order, same key).
// Unreadable raw output counts every published question as edited.
func countEdited(raw string, final []domain.QuizSnapshotQuestion) int {
	var generated struct {
		Questions []domain.QuizSnapshotQuestion `json:"questions"`
	}
	_ = json.Unmarshal([]byte(raw), &generated)
	left := map[string]int{}
	for _, q := range generated.Questions {
		left[questionKey(q)]++
	}
	edited := 0
	for _, q := range final {
		k := questionKey(q)
		if left[k] > 0 {
			left[k]--
			continue
		}
		edited++
	}
	return edited
}

func questionKey(q domain.QuizSnapshotQuestion) string {
	var b strings.Builder
	b.WriteString(strings.TrimSpace(q.Text))
	for _, o := range q.Options {
		b.WriteString("\x00")
		b.WriteString(strings.TrimSpace(o.Text))
		if o.IsCorrect {
			b.WriteString("\x01")
		}
	}
	return b.String()
}

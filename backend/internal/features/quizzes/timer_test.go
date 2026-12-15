package quizzes_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/features/quizzes"
)

// timedQuiz — опубликованный тест на 10 минут с одним вопросом; attempt
// начат 11 минут назад (срок и минута запаса уже прошли), если late.
func timedQuiz(t *testing.T, strict, instant, late bool) (*quizzes.Service, *domain.QuizAttempt, uuid.UUID, uuid.UUID) {
	t.Helper()
	ctx := context.Background()
	mg, gid := newGroups(teacherID)
	mg.addMember(gid, studentID)
	repo := newMemRepo()
	svc := quizzes.NewService(repo, mg, nil).WithTimer(strict)
	limit := 10
	q, err := svc.CreateQuiz(ctx, teacherID, gid, quizzes.CreateQuizRequest{
		Title: "Timed", MaxAttempts: 1, TimeLimit: &limit, InstantFeedback: instant,
	})
	require.NoError(t, err)
	qst, right := addQuestionWithCorrectOption(t, svc, q.ID)
	_, err = svc.Publish(ctx, q.ID, teacherID, true)
	require.NoError(t, err)
	a, err := svc.StartAttempt(ctx, q.ID, studentID)
	require.NoError(t, err)
	if late {
		repo.attempts[a.ID].StartedAt = time.Now().Add(-11*time.Minute - time.Second)
	}
	return svc, a, qst, right
}

func TestTimer_SecondsLeftByServerClock(t *testing.T) {
	svc, a, _, _ := timedQuiz(t, true, false, false)
	left, err := svc.AttemptSecondsLeft(context.Background(), a)
	require.NoError(t, err)
	require.NotNil(t, left)
	assert.InDelta(t, 600, *left, 2)

	q := &domain.Quiz{}
	assert.Nil(t, quizzes.SecondsLeft(q, a, time.Now()), "без лимита — без таймера")
}

func TestTimer_LateAnswersDoNotCount(t *testing.T) {
	svc, a, qst, right := timedQuiz(t, true, false, true)
	res, err := svc.SubmitAttempt(context.Background(), a.ID, studentID, quizzes.SubmitAnswersRequest{
		Answers: map[string]string{qst.String(): right.String()},
	})
	require.NoError(t, err, "сдать можно и после срока — попытка закрывается")
	assert.Equal(t, int16(0), *res.Attempt.Score, "присланное после срока не засчитано")
}

func TestTimer_InTimeAnswersCount(t *testing.T) {
	svc, a, qst, right := timedQuiz(t, true, false, false)
	res, err := svc.SubmitAttempt(context.Background(), a.ID, studentID, quizzes.SubmitAnswersRequest{
		Answers: map[string]string{qst.String(): right.String()},
	})
	require.NoError(t, err)
	assert.Equal(t, int16(1), *res.Attempt.Score)
}

// Флаг выключен (в Play старые версии без отсчёта) — лимит только показывается.
func TestTimer_NotStrictWithoutFlag(t *testing.T) {
	svc, a, qst, right := timedQuiz(t, false, false, true)
	res, err := svc.SubmitAttempt(context.Background(), a.ID, studentID, quizzes.SubmitAnswersRequest{
		Answers: map[string]string{qst.String(): right.String()},
	})
	require.NoError(t, err)
	assert.Equal(t, int16(1), *res.Attempt.Score)
}

func TestTimer_NoCheckAfterTimeUp(t *testing.T) {
	svc, a, qst, right := timedQuiz(t, true, true, true)
	_, err := svc.CheckAnswer(context.Background(), a.ID, studentID, quizzes.CheckAnswerRequest{QuestionID: qst, Answer: right.String()})
	var de *domain.Error
	require.ErrorAs(t, err, &de)
	assert.Equal(t, "TIME_UP", de.Code)
}

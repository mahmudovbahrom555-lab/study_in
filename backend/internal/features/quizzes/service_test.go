package quizzes_test

import (
	"context"
	"encoding/json"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/features/quizzes"
)

// --- in-memory repo ---

type memRepo struct {
	quizzes   map[uuid.UUID]*domain.Quiz
	questions map[uuid.UUID]*domain.Question
	options   map[uuid.UUID]*domain.Option
	attempts  map[uuid.UUID]*domain.QuizAttempt
	answers   map[uuid.UUID][]*domain.StudentAnswer
	// «ответ сразу»: [attempt, question] → первый проверенный ответ
	checks map[[2]uuid.UUID]string
}

func newMemRepo() *memRepo {
	return &memRepo{
		quizzes:   make(map[uuid.UUID]*domain.Quiz),
		questions: make(map[uuid.UUID]*domain.Question),
		options:   make(map[uuid.UUID]*domain.Option),
		attempts:  make(map[uuid.UUID]*domain.QuizAttempt),
		answers:   make(map[uuid.UUID][]*domain.StudentAnswer),
	}
}

func (r *memRepo) CreateQuiz(_ context.Context, q *domain.Quiz) error {
	cp := *q
	r.quizzes[q.ID] = &cp
	return nil
}
func (r *memRepo) GetQuizByID(_ context.Context, id uuid.UUID) (*domain.Quiz, error) {
	q, ok := r.quizzes[id]
	if !ok || q.DeletedAt != nil {
		return nil, nil
	}
	cp := *q
	return &cp, nil
}
func (r *memRepo) ListGroupQuizzes(_ context.Context, groupID uuid.UUID) ([]*domain.Quiz, error) {
	var out []*domain.Quiz
	for _, q := range r.quizzes {
		if q.GroupID == groupID && q.DeletedAt == nil {
			cp := *q
			out = append(out, &cp)
		}
	}
	return out, nil
}
func (r *memRepo) SoftDeleteQuiz(_ context.Context, id uuid.UUID) error {
	if q, ok := r.quizzes[id]; ok {
		now := time.Now()
		q.DeletedAt = &now
	}
	return nil
}
func (r *memRepo) PublishQuiz(_ context.Context, id uuid.UUID, published bool) error {
	if q, ok := r.quizzes[id]; ok {
		q.IsPublished = published
	}
	return nil
}
func (r *memRepo) CreateQuestion(_ context.Context, q *domain.Question) error {
	cp := *q
	r.questions[q.ID] = &cp
	return nil
}
func (r *memRepo) GetQuestion(_ context.Context, id uuid.UUID) (*domain.Question, error) {
	q, ok := r.questions[id]
	if !ok {
		return nil, nil
	}
	cp := *q
	return &cp, nil
}
func (r *memRepo) ListQuestions(_ context.Context, quizID uuid.UUID) ([]*domain.Question, error) {
	var out []*domain.Question
	for _, q := range r.questions {
		if q.QuizID == quizID {
			cp := *q
			out = append(out, &cp)
		}
	}
	// Как в Postgres (ORDER BY position): map отдаёт порядок случайно.
	sort.Slice(out, func(i, j int) bool { return out[i].Position < out[j].Position })
	return out, nil
}
func (r *memRepo) UpdateQuestion(_ context.Context, q *domain.Question) error {
	cp := *q
	r.questions[q.ID] = &cp
	return nil
}
func (r *memRepo) DeleteQuestion(_ context.Context, id uuid.UUID) error {
	delete(r.questions, id)
	return nil
}

func (r *memRepo) CreateOption(_ context.Context, o *domain.Option) error {
	cp := *o
	r.options[o.ID] = &cp
	return nil
}
func (r *memRepo) ListOptions(_ context.Context, questionID uuid.UUID) ([]*domain.Option, error) {
	var out []*domain.Option
	for _, o := range r.options {
		if o.QuestionID == questionID {
			cp := *o
			out = append(out, &cp)
		}
	}
	return out, nil
}
func (r *memRepo) StudentResults(_ context.Context, _ uuid.UUID) ([]quizzes.StudentResult, error) {
	return nil, nil
}

func (r *memRepo) QuestionStats(_ context.Context, _ uuid.UUID) ([]quizzes.QuestionStat, error) {
	return nil, nil
}

func (r *memRepo) CountGroupStudents(_ context.Context, _ uuid.UUID) (int, error) { return 1, nil }

func (r *memRepo) DeleteOption(_ context.Context, id uuid.UUID) error {
	delete(r.options, id)
	return nil
}

func (r *memRepo) CreateAttempt(_ context.Context, a *domain.QuizAttempt) error {
	cp := *a
	r.attempts[a.ID] = &cp
	return nil
}
func (r *memRepo) GetAttempt(_ context.Context, id uuid.UUID) (*domain.QuizAttempt, error) {
	a, ok := r.attempts[id]
	if !ok {
		return nil, nil
	}
	cp := *a
	return &cp, nil
}
func (r *memRepo) ListAttempts(_ context.Context, quizID uuid.UUID, studentID *uuid.UUID) ([]*domain.QuizAttempt, error) {
	var out []*domain.QuizAttempt
	for _, a := range r.attempts {
		if a.QuizID == quizID && (studentID == nil || a.StudentID == *studentID) {
			cp := *a
			out = append(out, &cp)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].StartedAt.Before(out[j].StartedAt) })
	return out, nil
}
func (r *memRepo) SetQuizAudio(_ context.Context, quizID uuid.UUID, fileID *uuid.UUID) error {
	if q, ok := r.quizzes[quizID]; ok {
		q.AudioFileID = fileID
	}
	return nil
}
func (r *memRepo) LockCheck(_ context.Context, attemptID, questionID uuid.UUID, answer string) (string, error) {
	if r.checks == nil {
		r.checks = map[[2]uuid.UUID]string{}
	}
	k := [2]uuid.UUID{attemptID, questionID}
	if prev, ok := r.checks[k]; ok {
		return prev, nil
	}
	r.checks[k] = answer
	return answer, nil
}
func (r *memRepo) LockedAnswers(_ context.Context, attemptID uuid.UUID) (map[uuid.UUID]string, error) {
	out := map[uuid.UUID]string{}
	for k, v := range r.checks {
		if k[0] == attemptID {
			out[k[1]] = v
		}
	}
	return out, nil
}
func (r *memRepo) FinishAttempt(_ context.Context, id uuid.UUID, score, maxScore int16) error {
	if a, ok := r.attempts[id]; ok {
		now := time.Now()
		a.FinishedAt = &now
		a.Score = &score
		a.MaxScore = maxScore
	}
	return nil
}
func (r *memRepo) SaveAnswers(_ context.Context, ans []*domain.StudentAnswer) error {
	for _, a := range ans {
		cp := *a
		r.answers[a.AttemptID] = append(r.answers[a.AttemptID], &cp)
	}
	return nil
}
func (r *memRepo) GetAnswers(_ context.Context, attemptID uuid.UUID) ([]*domain.StudentAnswer, error) {
	return r.answers[attemptID], nil
}

// --- group checker ---

type memGroups struct {
	groups  map[uuid.UUID]*domain.Group
	members map[string]struct{}
}

func newGroups(teacherID uuid.UUID) (*memGroups, uuid.UUID) {
	gid := uuid.New()
	return &memGroups{
		groups:  map[uuid.UUID]*domain.Group{gid: {ID: gid, TeacherID: teacherID}},
		members: make(map[string]struct{}),
	}, gid
}
func (mg *memGroups) addMember(gid, sid uuid.UUID) {
	mg.members[gid.String()+":"+sid.String()] = struct{}{}
}
func (mg *memGroups) GetGroupByID(_ context.Context, id uuid.UUID) (*domain.Group, error) {
	g, ok := mg.groups[id]
	if !ok {
		return nil, nil
	}
	cp := *g
	return &cp, nil
}
func (mg *memGroups) GetMember(_ context.Context, gid, uid uuid.UUID) (*domain.GroupMember, error) {
	_, ok := mg.members[gid.String()+":"+uid.String()]
	if !ok {
		return nil, nil
	}
	return &domain.GroupMember{GroupID: gid, StudentID: uid}, nil
}

// --- helpers ---

var (
	teacherID = uuid.New()
	studentID = uuid.New()
)

func buildSvc() (*quizzes.Service, uuid.UUID) {
	mg, gid := newGroups(teacherID)
	mg.addMember(gid, studentID)
	return quizzes.NewService(newMemRepo(), mg, nil), gid
}

func addQuestionWithCorrectOption(t *testing.T, svc *quizzes.Service, quizID uuid.UUID) (uuid.UUID, uuid.UUID) {
	t.Helper()
	qst, err := svc.AddQuestion(context.Background(), quizID, teacherID, quizzes.CreateQuestionRequest{
		Body: "2+2=?", Points: 1,
	})
	require.NoError(t, err)
	opt, err := svc.AddOption(context.Background(), qst.ID, teacherID, quizzes.CreateOptionRequest{
		Body: "4", IsCorrect: true,
	})
	require.NoError(t, err)
	_, _ = svc.AddOption(context.Background(), qst.ID, teacherID, quizzes.CreateOptionRequest{
		Body: "3", IsCorrect: false,
	})
	return qst.ID, opt.ID
}

// --- tests ---

func TestCreateQuiz_Success(t *testing.T) {
	svc, gid := buildSvc()
	q, err := svc.CreateQuiz(context.Background(), teacherID, gid,
		quizzes.CreateQuizRequest{Title: "Тест 1", MaxAttempts: 1})
	require.NoError(t, err)
	assert.Equal(t, "Тест 1", q.Title)
	assert.False(t, q.IsPublished)
}

func TestCreateQuiz_ForbiddenForNonOwner(t *testing.T) {
	svc, gid := buildSvc()
	_, err := svc.CreateQuiz(context.Background(), uuid.New(), gid,
		quizzes.CreateQuizRequest{Title: "hack", MaxAttempts: 1})
	assert.ErrorIs(t, err, domain.ErrForbidden)
}

func TestPublish_EmptyQuizRefused(t *testing.T) {
	svc, gid := buildSvc()
	q, _ := svc.CreateQuiz(context.Background(), teacherID, gid,
		quizzes.CreateQuizRequest{Title: "Q", MaxAttempts: 1})
	_, err := svc.Publish(context.Background(), q.ID, teacherID, true)
	assert.ErrorIs(t, err, domain.ErrValidation, "без вопросов ученику нечего проходить")
	_, err = svc.Publish(context.Background(), q.ID, teacherID, false)
	assert.NoError(t, err, "снять с публикации пустой тест можно")
}

func TestPublish_TeacherOnly(t *testing.T) {
	svc, gid := buildSvc()
	q, _ := svc.CreateQuiz(context.Background(), teacherID, gid,
		quizzes.CreateQuizRequest{Title: "Q", MaxAttempts: 1})
	addQuestionWithCorrectOption(t, svc, q.ID)
	updated, err := svc.Publish(context.Background(), q.ID, teacherID, true)
	require.NoError(t, err)
	assert.True(t, updated.IsPublished)
}

type recPublish struct {
	quizID uuid.UUID
	final  []domain.QuizSnapshotQuestion
	calls  int
}

func (r *recPublish) OnPublish(_ context.Context, quizID uuid.UUID, final []domain.QuizSnapshotQuestion) {
	r.quizID, r.final, r.calls = quizID, final, r.calls+1
}

func TestPublish_SendsSnapshotToObserver(t *testing.T) {
	svc, gid := buildSvc()
	rec := &recPublish{}
	svc.SetPublishObserver(rec)
	q, _ := svc.CreateQuiz(context.Background(), teacherID, gid,
		quizzes.CreateQuizRequest{Title: "Q", MaxAttempts: 1})
	addQuestionWithCorrectOption(t, svc, q.ID)

	_, err := svc.Publish(context.Background(), q.ID, teacherID, true)
	require.NoError(t, err)
	require.Equal(t, 1, rec.calls)
	assert.Equal(t, q.ID, rec.quizID)
	// memRepo keeps options in a map: order is random here, by position in Postgres.
	require.Len(t, rec.final, 1)
	assert.Equal(t, "2+2=?", rec.final[0].Text)
	assert.ElementsMatch(t, []domain.QuizSnapshotOption{
		{Text: "4", IsCorrect: true}, {Text: "3", IsCorrect: false}}, rec.final[0].Options)

	_, err = svc.Publish(context.Background(), q.ID, teacherID, false)
	require.NoError(t, err)
	assert.Equal(t, 1, rec.calls, "unpublish is not a final version")
}

func TestAttemptsHistory_StudentAndTeacherSeeEveryAttempt(t *testing.T) {
	ctx := context.Background()
	svc, gid := buildSvc()
	q, _ := svc.CreateQuiz(ctx, teacherID, gid, quizzes.CreateQuizRequest{Title: "Q", MaxAttempts: 3})
	qID, correct := addQuestionWithCorrectOption(t, svc, q.ID)
	_, _ = svc.Publish(ctx, q.ID, teacherID, true)

	for _, right := range []bool{false, true} {
		a, err := svc.StartAttempt(ctx, q.ID, studentID)
		require.NoError(t, err)
		ans := quizzes.SubmitAnswersRequest{Answers: map[string]string{}}
		if right {
			ans.Answers[qID.String()] = correct.String()
		}
		_, err = svc.SubmitAttempt(ctx, a.ID, studentID, ans)
		require.NoError(t, err)
		time.Sleep(2 * time.Millisecond) // distinct started_at for ordering
	}

	mine, err := svc.MyAttempts(ctx, q.ID, studentID)
	require.NoError(t, err)
	require.Len(t, mine, 2)
	assert.Equal(t, int16(0), *mine[0].Score)
	assert.Equal(t, int16(1), *mine[1].Score)

	other, err := svc.MyAttempts(ctx, q.ID, uuid.New())
	require.NoError(t, err)
	assert.Empty(t, other)
}

func TestStartAttempt_StudentSuccess(t *testing.T) {
	svc, gid := buildSvc()
	q, _ := svc.CreateQuiz(context.Background(), teacherID, gid,
		quizzes.CreateQuizRequest{Title: "Q", MaxAttempts: 2})
	addQuestionWithCorrectOption(t, svc, q.ID)
	_, _ = svc.Publish(context.Background(), q.ID, teacherID, true)

	attempt, err := svc.StartAttempt(context.Background(), q.ID, studentID)
	require.NoError(t, err)
	assert.Equal(t, q.ID, attempt.QuizID)
	assert.Equal(t, int16(1), attempt.MaxScore)
}

func TestStartAttempt_NonMemberForbidden(t *testing.T) {
	svc, gid := buildSvc()
	q, _ := svc.CreateQuiz(context.Background(), teacherID, gid,
		quizzes.CreateQuizRequest{Title: "Q", MaxAttempts: 1})
	addQuestionWithCorrectOption(t, svc, q.ID)
	_, _ = svc.Publish(context.Background(), q.ID, teacherID, true)

	_, err := svc.StartAttempt(context.Background(), q.ID, uuid.New())
	assert.ErrorIs(t, err, domain.ErrForbidden)
}

func TestStartAttempt_AttemptsExhausted(t *testing.T) {
	svc, gid := buildSvc()
	q, _ := svc.CreateQuiz(context.Background(), teacherID, gid,
		quizzes.CreateQuizRequest{Title: "Q", MaxAttempts: 1})
	addQuestionWithCorrectOption(t, svc, q.ID)
	_, _ = svc.Publish(context.Background(), q.ID, teacherID, true)

	a, _ := svc.StartAttempt(context.Background(), q.ID, studentID)
	_, err := svc.SubmitAttempt(context.Background(), a.ID, studentID, quizzes.SubmitAnswersRequest{})
	require.NoError(t, err)
	_, err = svc.StartAttempt(context.Background(), q.ID, studentID)
	assert.ErrorIs(t, err, domain.ErrConflict)
}

// Закрыл приложение посреди теста — вернувшись, продолжает ту же попытку,
// а не упирается в «попытки закончились».
func TestStartAttempt_ResumesUnfinished(t *testing.T) {
	svc, gid := buildSvc()
	q, _ := svc.CreateQuiz(context.Background(), teacherID, gid,
		quizzes.CreateQuizRequest{Title: "Q", MaxAttempts: 1})
	addQuestionWithCorrectOption(t, svc, q.ID)
	_, _ = svc.Publish(context.Background(), q.ID, teacherID, true)

	first, err := svc.StartAttempt(context.Background(), q.ID, studentID)
	require.NoError(t, err)
	again, err := svc.StartAttempt(context.Background(), q.ID, studentID)
	require.NoError(t, err)
	assert.Equal(t, first.ID, again.ID)
	assert.Equal(t, first.StartedAt, again.StartedAt)
}

func TestSubmitAttempt_CorrectAnswer(t *testing.T) {
	svc, gid := buildSvc()
	q, _ := svc.CreateQuiz(context.Background(), teacherID, gid,
		quizzes.CreateQuizRequest{Title: "Math", MaxAttempts: 1})
	qstID, optID := addQuestionWithCorrectOption(t, svc, q.ID)
	_, _ = svc.Publish(context.Background(), q.ID, teacherID, true)

	attempt, _ := svc.StartAttempt(context.Background(), q.ID, studentID)
	result, err := svc.SubmitAttempt(context.Background(), attempt.ID, studentID, quizzes.SubmitAnswersRequest{
		Answers: map[string]string{qstID.String(): optID.String()},
	})
	require.NoError(t, err)
	require.NotNil(t, result.Attempt.Score)
	assert.Equal(t, int16(1), *result.Attempt.Score)
	assert.NotNil(t, result.Attempt.FinishedAt)
}

func TestSubmitAttempt_WrongAnswer(t *testing.T) {
	svc, gid := buildSvc()
	q, _ := svc.CreateQuiz(context.Background(), teacherID, gid,
		quizzes.CreateQuizRequest{Title: "Math", MaxAttempts: 1})
	qstID, _ := addQuestionWithCorrectOption(t, svc, q.ID)
	_, _ = svc.Publish(context.Background(), q.ID, teacherID, true)

	attempt, _ := svc.StartAttempt(context.Background(), q.ID, studentID)

	// Submit wrong option (random UUID that won't match any option).
	result, err := svc.SubmitAttempt(context.Background(), attempt.ID, studentID, quizzes.SubmitAnswersRequest{
		Answers: map[string]string{qstID.String(): uuid.New().String()},
	})
	require.NoError(t, err)
	require.NotNil(t, result.Attempt.Score)
	assert.Equal(t, int16(0), *result.Attempt.Score)
}

func TestAddQuestion_PublishedQuizForbidden(t *testing.T) {
	svc, gid := buildSvc()
	q, _ := svc.CreateQuiz(context.Background(), teacherID, gid,
		quizzes.CreateQuizRequest{Title: "Q", MaxAttempts: 1})
	addQuestionWithCorrectOption(t, svc, q.ID)
	_, _ = svc.Publish(context.Background(), q.ID, teacherID, true)

	_, err := svc.AddQuestion(context.Background(), q.ID, teacherID,
		quizzes.CreateQuestionRequest{Body: "X", Points: 1})
	assert.ErrorIs(t, err, domain.ErrConflict)
}

func TestListGroupQuizzes_StudentOnlySeesPublished(t *testing.T) {
	svc, gid := buildSvc()
	q1, _ := svc.CreateQuiz(context.Background(), teacherID, gid,
		quizzes.CreateQuizRequest{Title: "Published", MaxAttempts: 1})
	_, _ = svc.CreateQuiz(context.Background(), teacherID, gid,
		quizzes.CreateQuizRequest{Title: "Draft", MaxAttempts: 1})
	addQuestionWithCorrectOption(t, svc, q1.ID)
	_, _ = svc.Publish(context.Background(), q1.ID, teacherID, true)

	visible, err := svc.ListGroupQuizzes(context.Background(), gid, studentID, domain.RoleStudent)
	require.NoError(t, err)
	assert.Len(t, visible, 1)
	assert.Equal(t, "Published", visible[0].Title)
}

// TestSubmitAttempt_UnansweredQuestion — student skips a question entirely.
// Expected: QuestionResults has an item with SelectedOptionID == nil and IsCorrect == false.
func TestSubmitAttempt_UnansweredQuestion(t *testing.T) {
	svc, gid := buildSvc()
	q, _ := svc.CreateQuiz(context.Background(), teacherID, gid,
		quizzes.CreateQuizRequest{Title: "Skip Test", MaxAttempts: 1})
	qstID, _ := addQuestionWithCorrectOption(t, svc, q.ID)
	_, _ = svc.Publish(context.Background(), q.ID, teacherID, true)

	attempt, _ := svc.StartAttempt(context.Background(), q.ID, studentID)

	// Submit with empty answers map — question left unanswered.
	result, err := svc.SubmitAttempt(context.Background(), attempt.ID, studentID, quizzes.SubmitAnswersRequest{
		Answers: map[string]string{},
	})
	require.NoError(t, err)
	require.Len(t, result.QuestionResults, 1)

	item := result.QuestionResults[0]
	assert.Equal(t, qstID, item.QuestionID, "result item must correspond to the quiz question")
	assert.Nil(t, item.SelectedOptionID, "unanswered question: SelectedOptionID must be nil")
	assert.False(t, item.IsCorrect, "unanswered question: IsCorrect must be false")
	require.NotNil(t, result.Attempt.Score)
	assert.Equal(t, int16(0), *result.Attempt.Score, "unanswered question: score must be 0")
}

// TestSubmitAttempt_ResultItems_Count — number of items in QuestionResults must equal
// the number of questions in the quiz, regardless of how many answers were submitted.
func TestSubmitAttempt_ResultItems_Count(t *testing.T) {
	svc, gid := buildSvc()
	q, _ := svc.CreateQuiz(context.Background(), teacherID, gid,
		quizzes.CreateQuizRequest{Title: "Count Test", MaxAttempts: 1})

	// Add three questions.
	q1ID, q1Opt := addQuestionWithCorrectOption(t, svc, q.ID)
	q2ID, _ := addQuestionWithCorrectOption(t, svc, q.ID)
	addQuestionWithCorrectOption(t, svc, q.ID)
	_, _ = svc.Publish(context.Background(), q.ID, teacherID, true)

	attempt, _ := svc.StartAttempt(context.Background(), q.ID, studentID)

	// Answer only 2 out of 3 questions (one correct, one wrong uuid).
	result, err := svc.SubmitAttempt(context.Background(), attempt.ID, studentID, quizzes.SubmitAnswersRequest{
		Answers: map[string]string{
			q1ID.String(): q1Opt.String(),      // correct
			q2ID.String(): uuid.New().String(), // wrong option id
		},
	})
	require.NoError(t, err)
	assert.Len(t, result.QuestionResults, 3,
		"QuestionResults count must equal number of quiz questions")
}

// TestSubmitAttempt_QuestionWithNoCorrectOption — a question where no option has IsCorrect=true.
// CorrectOptionID will be uuid.Nil (zero-value). This is a data-integrity bug but the service
// must not panic and must return IsCorrect=false for any answer.
func TestSubmitAttempt_QuestionWithNoCorrectOption(t *testing.T) {
	svc, gid := buildSvc()
	q, _ := svc.CreateQuiz(context.Background(), teacherID, gid,
		quizzes.CreateQuizRequest{Title: "No Correct", MaxAttempts: 1})

	// Add a question with only wrong options.
	qst, err := svc.AddQuestion(context.Background(), q.ID, teacherID, quizzes.CreateQuestionRequest{
		Body: "trick question", Points: 1,
	})
	require.NoError(t, err)
	opt, err := svc.AddOption(context.Background(), qst.ID, teacherID, quizzes.CreateOptionRequest{
		Body: "always wrong", IsCorrect: false,
	})
	require.NoError(t, err)

	_, _ = svc.Publish(context.Background(), q.ID, teacherID, true)
	attempt, _ := svc.StartAttempt(context.Background(), q.ID, studentID)

	result, err := svc.SubmitAttempt(context.Background(), attempt.ID, studentID, quizzes.SubmitAnswersRequest{
		Answers: map[string]string{qst.ID.String(): opt.ID.String()},
	})
	require.NoError(t, err)
	require.Len(t, result.QuestionResults, 1)

	item := result.QuestionResults[0]
	// After fix: CorrectOptionID is nil (not zero UUID) when no option is marked correct.
	assert.Nil(t, item.CorrectOptionID,
		"when no option is correct, CorrectOptionID must be nil (omitted from JSON), not zero UUID")
	assert.False(t, item.IsCorrect, "selecting an option where none is correct must return IsCorrect=false")
}

func TestImport_DryRunThenSave(t *testing.T) {
	svc, gid := buildSvc()
	ctx := context.Background()
	q, err := svc.CreateQuiz(ctx, teacherID, gid, quizzes.CreateQuizRequest{Title: "Present Simple", MaxAttempts: 1})
	require.NoError(t, err)
	text := "1. She ___ every day.\na) go\nb) *goes\n\n2. They ___ tea.\na) drinks\nb) drink\n\nОтветы: 2-b"

	_, err = svc.Import(ctx, q.ID, uuid.New(), quizzes.ImportRequest{Text: text, DryRun: true})
	assert.ErrorIs(t, err, domain.ErrForbidden, "чужой репетитор")

	dry, err := svc.Import(ctx, q.ID, teacherID, quizzes.ImportRequest{Text: text, DryRun: true})
	require.NoError(t, err)
	assert.Len(t, dry.Questions, 2)
	assert.Zero(t, dry.Added)
	_, qs, _, err := svc.GetQuiz(ctx, q.ID, teacherID, domain.RoleTeacher)
	require.NoError(t, err)
	assert.Empty(t, qs, "черновик ничего не сохраняет")

	saved, err := svc.Import(ctx, q.ID, teacherID, quizzes.ImportRequest{Text: text})
	require.NoError(t, err)
	assert.Equal(t, 2, saved.Added)
	_, qs, opts, err := svc.GetQuiz(ctx, q.ID, teacherID, domain.RoleTeacher)
	require.NoError(t, err)
	require.Len(t, qs, 2)
	correct := 0
	for _, o := range opts[qs[1].ID] {
		if o.IsCorrect {
			correct++
			assert.Equal(t, "drink", o.Body)
		}
	}
	assert.Equal(t, 1, correct)
}

// Новые виды вопросов — за флагом quiz_kinds: старое приложение ученика их
// не покажет. Без флага — прежние ошибки; с флагом — сохраняются и
// проверяются, а ответы «впишите ответ» ученику не приходят.
func TestImport_KindsBehindFlag(t *testing.T) {
	ctx := context.Background()
	text := "1. Выберите глаголы\na) *run\nb) table\nc) *eat\n\n2. I ___ (go) to school.\nОтвет: go"

	svc, gid := buildSvc()
	q, _ := svc.CreateQuiz(ctx, teacherID, gid, quizzes.CreateQuizRequest{Title: "T", MaxAttempts: 1})
	dry, err := svc.Import(ctx, q.ID, teacherID, quizzes.ImportRequest{Text: text, DryRun: true})
	require.NoError(t, err)
	assert.Equal(t, []string{"many_correct"}, dry.Questions[0].Problems)
	assert.Equal(t, []string{"kind_off"}, dry.Questions[1].Problems)

	svc, gid = buildSvc()
	svc.WithKinds(true)
	q, _ = svc.CreateQuiz(ctx, teacherID, gid, quizzes.CreateQuizRequest{Title: "T", MaxAttempts: 1})
	saved, err := svc.Import(ctx, q.ID, teacherID, quizzes.ImportRequest{Text: text})
	require.NoError(t, err)
	require.Equal(t, 2, saved.Added)
	_, qs, opts, err := svc.GetQuiz(ctx, q.ID, teacherID, domain.RoleTeacher)
	require.NoError(t, err)
	assert.Equal(t, domain.QuestionMultiple, qs[0].Kind)
	assert.Equal(t, domain.QuestionText, qs[1].Kind)

	// Ученик отвечает: оба верных глагола и «Go.» — 2 из 2.
	_, _ = svc.Publish(ctx, q.ID, teacherID, true)
	a, err := svc.StartAttempt(ctx, q.ID, studentID)
	require.NoError(t, err)
	var picks []string
	for _, o := range opts[qs[0].ID] {
		if o.IsCorrect {
			picks = append(picks, o.ID.String())
		}
	}
	res, err := svc.SubmitAttempt(ctx, a.ID, studentID, quizzes.SubmitAnswersRequest{Answers: map[string]string{
		qs[0].ID.String(): strings.Join(picks, ","),
		qs[1].ID.String(): " Go. ",
	}})
	require.NoError(t, err)
	assert.Equal(t, int16(2), *res.Attempt.Score)
	assert.Equal(t, "go", res.QuestionResults[1].CorrectBody)
	assert.True(t, res.QuestionResults[1].Answered)
}

// Волна 1: пропуски и пары дают частичные баллы, максимум — по их числу.
func TestWave1_PartialScoreEndToEnd(t *testing.T) {
	ctx := context.Background()
	text := "1. Fill in:\nI [went] home. It [was] late.\n\n2. Order\nПорядок: I / go / home\n\n3. Pairs\napple = olma\nbook = kitob"

	svc, gid := buildSvc()
	q, _ := svc.CreateQuiz(ctx, teacherID, gid, quizzes.CreateQuizRequest{Title: "T", MaxAttempts: 1})
	dry, err := svc.Import(ctx, q.ID, teacherID, quizzes.ImportRequest{Text: text, DryRun: true})
	require.NoError(t, err)
	for _, pq := range dry.Questions {
		assert.Equal(t, []string{"kind_off"}, pq.Problems, "без флага quiz_kinds_v2 — %s", pq.Kind)
	}

	svc.WithKindsV2(true)
	_, err = svc.Import(ctx, q.ID, teacherID, quizzes.ImportRequest{Text: text})
	require.NoError(t, err)
	_, _ = svc.Publish(ctx, q.ID, teacherID, true)
	_, qs, opts, err := svc.GetQuiz(ctx, q.ID, teacherID, domain.RoleTeacher)
	require.NoError(t, err)
	require.Len(t, qs, 3)

	a, err := svc.StartAttempt(ctx, q.ID, studentID)
	require.NoError(t, err)
	assert.Equal(t, int16(5), a.MaxScore, "2 пропуска + порядок + 2 пары")

	words := opts[qs[1].ID]
	sort.Slice(words, func(i, j int) bool { return words[i].Position < words[j].Position })
	var order []string
	for _, o := range words {
		order = append(order, o.ID.String())
	}
	pairs := map[string]string{}
	for _, o := range opts[qs[2].ID] {
		pairs[o.ID.String()] = "olma" // верно только для apple
	}
	pairsJSON, _ := json.Marshal(pairs)
	res, err := svc.SubmitAttempt(ctx, a.ID, studentID, quizzes.SubmitAnswersRequest{Answers: map[string]string{
		qs[0].ID.String(): `["went","is"]`,
		qs[1].ID.String(): strings.Join(order, ","),
		qs[2].ID.String(): string(pairsJSON),
	}})
	require.NoError(t, err)
	assert.Equal(t, int16(3), *res.Attempt.Score, "1 пропуск + порядок + 1 пара")
	assert.Equal(t, "went · was", res.QuestionResults[0].CorrectBody)
}

// «Ответ сразу»: проверенный ответ фиксируется — после подсказки его не
// исправить ни повторной проверкой, ни при отправке.
func TestInstantFeedback_LocksCheckedAnswer(t *testing.T) {
	ctx := context.Background()
	svc, gid := buildSvc()

	plain, _ := svc.CreateQuiz(ctx, teacherID, gid, quizzes.CreateQuizRequest{Title: "P", MaxAttempts: 1})
	addQuestionWithCorrectOption(t, svc, plain.ID)
	_, _ = svc.Publish(ctx, plain.ID, teacherID, true)
	pa, _ := svc.StartAttempt(ctx, plain.ID, studentID)
	_, err := svc.CheckAnswer(ctx, pa.ID, studentID, quizzes.CheckAnswerRequest{QuestionID: uuid.New(), Answer: "x"})
	assert.ErrorIs(t, err, domain.ErrForbidden, "тест без «ответа сразу»")

	q, _ := svc.CreateQuiz(ctx, teacherID, gid, quizzes.CreateQuizRequest{Title: "Q", MaxAttempts: 1, InstantFeedback: true})
	q1, right1 := addQuestionWithCorrectOption(t, svc, q.ID)
	q2, right2 := addQuestionWithCorrectOption(t, svc, q.ID)
	_, _ = svc.Publish(ctx, q.ID, teacherID, true)
	_, _, opts, _ := svc.GetQuiz(ctx, q.ID, teacherID, domain.RoleTeacher)
	var wrong1 uuid.UUID
	for _, o := range opts[q1] {
		if !o.IsCorrect {
			wrong1 = o.ID
		}
	}

	a, err := svc.StartAttempt(ctx, q.ID, studentID)
	require.NoError(t, err)
	_, err = svc.CheckAnswer(ctx, a.ID, uuid.New(), quizzes.CheckAnswerRequest{QuestionID: q1, Answer: wrong1.String()})
	assert.ErrorIs(t, err, domain.ErrForbidden, "чужая попытка")

	item, err := svc.CheckAnswer(ctx, a.ID, studentID, quizzes.CheckAnswerRequest{QuestionID: q1, Answer: wrong1.String()})
	require.NoError(t, err)
	assert.False(t, item.IsCorrect)
	assert.Equal(t, "4", item.CorrectBody, "сразу видно правильный ответ")

	again, err := svc.CheckAnswer(ctx, a.ID, studentID, quizzes.CheckAnswerRequest{QuestionID: q1, Answer: right1.String()})
	require.NoError(t, err)
	assert.False(t, again.IsCorrect, "после подсказки ответ не исправить")

	res, err := svc.SubmitAttempt(ctx, a.ID, studentID, quizzes.SubmitAnswersRequest{Answers: map[string]string{
		q1.String(): right1.String(), // попытка подменить при отправке
		q2.String(): right2.String(),
	}})
	require.NoError(t, err)
	assert.Equal(t, int16(1), *res.Attempt.Score, "засчитан только q2")
}

type fakeAudio struct{ files map[uuid.UUID]*domain.File }

func (f fakeAudio) GetFile(_ context.Context, id uuid.UUID) (*domain.File, error) {
	return f.files[id], nil
}
func (f fakeAudio) MarkAttached(_ context.Context, id uuid.UUID) error {
	f.files[id].Status = domain.FileStatusAttached
	return nil
}
func (f fakeAudio) SignedURL(_ context.Context, file *domain.File) (string, error) {
	return "https://files/" + file.ID.String(), nil
}

func TestSetAudio_OwnAudioOnDraftOnly(t *testing.T) {
	ctx := context.Background()
	svc, gid := buildSvc()
	mine := &domain.File{ID: uuid.New(), OwnerID: teacherID, Purpose: domain.FilePurposeQuizAudio}
	homework := &domain.File{ID: uuid.New(), OwnerID: teacherID, Purpose: domain.FilePurposeSubmission}
	foreign := &domain.File{ID: uuid.New(), OwnerID: uuid.New(), Purpose: domain.FilePurposeQuizAudio}
	audio := fakeAudio{files: map[uuid.UUID]*domain.File{mine.ID: mine, homework.ID: homework, foreign.ID: foreign}}
	svc.WithAudio(audio)
	q, _ := svc.CreateQuiz(ctx, teacherID, gid, quizzes.CreateQuizRequest{Title: "Listening", MaxAttempts: 1})

	for _, bad := range []uuid.UUID{homework.ID, foreign.ID, uuid.New()} {
		_, err := svc.SetAudio(ctx, q.ID, teacherID, &bad)
		assert.ErrorIs(t, err, domain.ErrValidation)
	}
	_, err := svc.SetAudio(ctx, q.ID, uuid.New(), &mine.ID)
	assert.ErrorIs(t, err, domain.ErrForbidden, "чужой тест")

	got, err := svc.SetAudio(ctx, q.ID, teacherID, &mine.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.FileStatusAttached, mine.Status, "уборка не удалит запись")
	url, err := svc.AudioURL(ctx, got)
	require.NoError(t, err)
	assert.Equal(t, "https://files/"+mine.ID.String(), url)

	addQuestionWithCorrectOption(t, svc, q.ID)
	_, _ = svc.Publish(ctx, q.ID, teacherID, true)
	_, err = svc.SetAudio(ctx, q.ID, teacherID, nil)
	assert.ErrorIs(t, err, domain.ErrConflict, "опубликованный тест не меняем")
}

func TestImport_RefusesToSaveWithProblems(t *testing.T) {
	svc, gid := buildSvc()
	ctx := context.Background()
	q, _ := svc.CreateQuiz(ctx, teacherID, gid, quizzes.CreateQuizRequest{Title: "T", MaxAttempts: 1})
	_, err := svc.Import(ctx, q.ID, teacherID, quizzes.ImportRequest{Text: "1. Q?\na) x\nb) y"})
	assert.ErrorIs(t, err, domain.ErrValidation, "нет правильного ответа — не сохраняем")
}

type memXP struct{ total int }

func (m *memXP) AwardXP(_ context.Context, _ uuid.UUID, amount int, _ string) error {
	m.total += amount
	return nil
}

// Очки за тест — за каждый верный ответ.
func TestSubmitAttempt_AwardsXPPerCorrectAnswer(t *testing.T) {
	svc, gid := buildSvc()
	xp := &memXP{}
	svc.WithXP(xp)
	q, _ := svc.CreateQuiz(context.Background(), teacherID, gid,
		quizzes.CreateQuizRequest{Title: "Math", MaxAttempts: 1})
	q1, opt1 := addQuestionWithCorrectOption(t, svc, q.ID)
	q2, _ := addQuestionWithCorrectOption(t, svc, q.ID)
	_, _ = svc.Publish(context.Background(), q.ID, teacherID, true)

	attempt, _ := svc.StartAttempt(context.Background(), q.ID, studentID)
	_, err := svc.SubmitAttempt(context.Background(), attempt.ID, studentID, quizzes.SubmitAnswersRequest{
		Answers: map[string]string{q1.String(): opt1.String(), q2.String(): uuid.New().String()},
	})
	require.NoError(t, err)
	assert.Equal(t, domain.XPQuizCorrect, xp.total)
}

// recChanges — какие группы получили «задания изменились».
type recChanges struct{ groups []uuid.UUID }

func (r *recChanges) AssignmentsChanged(_ context.Context, g uuid.UUID) {
	r.groups = append(r.groups, g)
}

// Опубликовали или скрыли тест — у учеников открытый список обновится сам.
func TestPublish_TellsTheGroup(t *testing.T) {
	svc, gid := buildSvc()
	rec := &recChanges{}
	svc.WithChanges(rec)
	q, _ := svc.CreateQuiz(context.Background(), teacherID, gid,
		quizzes.CreateQuizRequest{Title: "Q", MaxAttempts: 1})
	addQuestionWithCorrectOption(t, svc, q.ID)
	_, _ = svc.Publish(context.Background(), q.ID, teacherID, true)
	_, _ = svc.Publish(context.Background(), q.ID, teacherID, false)
	assert.Equal(t, []uuid.UUID{gid, gid}, rec.groups)
}

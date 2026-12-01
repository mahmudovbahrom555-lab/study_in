package complaints_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/features/complaints"
)

type key struct {
	reporter uuid.UUID
	kind     string
	target   uuid.UUID
}

type memRepo struct {
	targets  map[uuid.UUID]*complaints.Details
	open     map[key]bool // открытые жалобы
	hidden   map[uuid.UUID]bool
	public   map[uuid.UUID]bool
	archived map[uuid.UUID]bool
	blocked  map[uuid.UUID]bool
	owners   map[uuid.UUID]uuid.UUID // пост/группа → автор/репетитор
}

func newRepo() *memRepo {
	return &memRepo{
		targets: map[uuid.UUID]*complaints.Details{}, open: map[key]bool{},
		hidden: map[uuid.UUID]bool{}, public: map[uuid.UUID]bool{},
		archived: map[uuid.UUID]bool{}, blocked: map[uuid.UUID]bool{},
		owners: map[uuid.UUID]uuid.UUID{},
	}
}

func (r *memRepo) TargetDetails(_ context.Context, _ string, id uuid.UUID) (*complaints.Details, bool, error) {
	d, ok := r.targets[id]
	if !ok || r.hidden[id] {
		return nil, false, nil
	}
	cp := *d
	cp.IsPublic = r.public[id]
	return &cp, true, nil
}

func (r *memRepo) Create(_ context.Context, rep uuid.UUID, kind string, id uuid.UUID, _ string) (bool, error) {
	k := key{rep, kind, id}
	if r.open[k] {
		return false, nil
	}
	r.open[k] = true
	return true, nil
}

func (r *memRepo) CountByTarget(_ context.Context, kind string, id uuid.UUID) (int, error) {
	n := 0
	for k, open := range r.open {
		if open && k.kind == kind && k.target == id {
			n++
		}
	}
	return n, nil
}

func (r *memRepo) CountByReporterSince(_ context.Context, rep uuid.UUID, _ time.Time) (int, error) {
	n := 0
	for k := range r.open {
		if k.reporter == rep {
			n++
		}
	}
	return n, nil
}

func (r *memRepo) ReporterLabel(context.Context, uuid.UUID) (string, error) {
	return "Asilya (teacher)", nil
}

func (r *memRepo) SetPostHidden(_ context.Context, id uuid.UUID, h bool) error {
	r.hidden[id] = h
	return nil
}

func (r *memRepo) SetGroupPublic(_ context.Context, id uuid.UUID, p bool) error {
	r.public[id] = p
	return nil
}

func (r *memRepo) SetGroupArchived(_ context.Context, id uuid.UUID, a bool) error {
	r.archived[id] = a
	return nil
}

func (r *memRepo) SetUserActive(_ context.Context, id uuid.UUID, active bool) error {
	r.blocked[id] = !active
	return nil
}

func (r *memRepo) OwnerOf(_ context.Context, _ string, id uuid.UUID) (uuid.UUID, bool, error) {
	o, ok := r.owners[id]
	return o, ok, nil
}

func (r *memRepo) ResolveTarget(_ context.Context, kind string, id uuid.UUID) error {
	for k := range r.open {
		if k.kind == kind && k.target == id {
			r.open[k] = false
		}
	}
	return nil
}

type sentMsg struct {
	text     string
	keyboard any
}

type memAdmin struct{ sent []sentMsg }

func (a *memAdmin) NotifyAdmins(_ context.Context, text string, keyboard any) error {
	a.sent = append(a.sent, sentMsg{text, keyboard})
	return nil
}

func setup() (*complaints.Service, *memRepo, *memAdmin) {
	repo, admin := newRepo(), &memAdmin{}
	return complaints.NewService(repo).WithNotifier(admin), repo, admin
}

// callbackData достаёт callback_data кнопок из клавиатуры сообщения.
func callbackData(keyboard any) []string {
	var out []string
	if keyboard == nil {
		return out
	}
	for _, row := range keyboard.(map[string]any)["inline_keyboard"].([][]map[string]string) {
		for _, b := range row {
			out = append(out, b["callback_data"])
		}
	}
	return out
}

func TestCreate_MessageShowsContentAndButtons(t *testing.T) {
	svc, repo, admin := setup()
	ctx := context.Background()
	reporter, group := uuid.New(), uuid.New()
	repo.targets[group] = &complaints.Details{Title: "IELTS", Text: "Описание: плохое слово"}
	repo.public[group] = true
	req := complaints.CreateRequest{TargetType: "group", TargetID: group, Reason: "adult"}

	require.NoError(t, svc.Create(ctx, reporter, req))
	require.Len(t, admin.sent, 1)
	assert.Contains(t, admin.sent[0].text, "IELTS")
	assert.Contains(t, admin.sent[0].text, "плохое слово", "владелец видит сам контент")
	data := strings.Join(callbackData(admin.sent[0].keyboard), " ")
	assert.Contains(t, data, "c:unlist:group:"+group.String())
	assert.Contains(t, data, "c:dismiss:group:")

	// Повторная жалоба того же человека — без второго сообщения.
	require.NoError(t, svc.Create(ctx, reporter, req))
	assert.Len(t, admin.sent, 1)
}

func TestCreate_AutoHidesPostAtThree(t *testing.T) {
	svc, repo, admin := setup()
	ctx := context.Background()
	post := uuid.New()
	repo.targets[post] = &complaints.Details{Title: "пост", Text: "текст"}
	req := complaints.CreateRequest{TargetType: "post", TargetID: post, Reason: "abuse"}

	for i := 0; i < 2; i++ {
		require.NoError(t, svc.Create(ctx, uuid.New(), req))
	}
	assert.False(t, repo.hidden[post])
	require.NoError(t, svc.Create(ctx, uuid.New(), req))
	assert.True(t, repo.hidden[post], "третья жалоба от другого человека скрывает пост")
	last := admin.sent[len(admin.sent)-1]
	assert.Contains(t, last.text, "автоматически")
	assert.Equal(t, []string{"c:restore:post:" + post.String()}, callbackData(last.keyboard))
}

func TestCallback_BlockThenUnblock(t *testing.T) {
	svc, repo, _ := setup()
	ctx := context.Background()
	user, reporter := uuid.New(), uuid.New()
	repo.targets[user] = &complaints.Details{Title: "X", Text: "Имя: X"}
	require.NoError(t, svc.Create(ctx, reporter, complaints.CreateRequest{TargetType: "user", TargetID: user, Reason: "danger"}))

	res, err := svc.HandleCallback(ctx, "c:block:user:"+user.String(), "Murod")
	require.NoError(t, err)
	assert.True(t, repo.blocked[user])
	assert.Contains(t, res.Note, "заблокирован")
	assert.Contains(t, res.Note, "Murod")
	assert.False(t, repo.open[key{reporter, "user", user}], "жалоба закрыта")
	assert.Equal(t, []string{"c:unblock:user:" + user.String()}, callbackData(res.Keyboard))

	res, err = svc.HandleCallback(ctx, "c:unblock:user:"+user.String(), "Murod")
	require.NoError(t, err)
	assert.False(t, repo.blocked[user])
	assert.Nil(t, res.Keyboard)
}

func TestCallback_DismissOnlyResolves(t *testing.T) {
	svc, repo, _ := setup()
	ctx := context.Background()
	post, reporter := uuid.New(), uuid.New()
	repo.targets[post] = &complaints.Details{Title: "p", Text: "t"}
	require.NoError(t, svc.Create(ctx, reporter, complaints.CreateRequest{TargetType: "post", TargetID: post, Reason: "spam"}))

	_, err := svc.HandleCallback(ctx, "c:dismiss:post:"+post.String(), "Asilya")
	require.NoError(t, err)
	assert.False(t, repo.hidden[post])
	assert.False(t, repo.open[key{reporter, "post", post}])

	res, err := svc.HandleCallback(ctx, "c:drop:post:x", "Asilya")
	require.NoError(t, err)
	assert.Equal(t, "Неизвестная кнопка", res.Toast)
}

func TestCreate_Validation(t *testing.T) {
	svc, repo, _ := setup()
	ctx := context.Background()
	id := uuid.New()
	repo.targets[id] = &complaints.Details{Title: "x"}

	var de *domain.Error
	err := svc.Create(ctx, uuid.New(), complaints.CreateRequest{TargetType: "chat", TargetID: id, Reason: "spam"})
	require.ErrorAs(t, err, &de)
	assert.Equal(t, "BAD_COMPLAINT", de.Code)

	err = svc.Create(ctx, uuid.New(), complaints.CreateRequest{TargetType: "post", TargetID: id, Reason: "boring"})
	require.ErrorAs(t, err, &de)

	err = svc.Create(ctx, uuid.New(), complaints.CreateRequest{TargetType: "post", TargetID: uuid.New(), Reason: "spam"})
	assert.ErrorIs(t, err, domain.ErrNotFound)
}

func TestCreate_DailyLimit(t *testing.T) {
	svc, repo, _ := setup()
	ctx := context.Background()
	reporter := uuid.New()
	for i := 0; i < 20; i++ {
		id := uuid.New()
		repo.targets[id] = &complaints.Details{Title: "u"}
		require.NoError(t, svc.Create(ctx, reporter, complaints.CreateRequest{TargetType: "user", TargetID: id, Reason: "spam"}))
	}
	id := uuid.New()
	repo.targets[id] = &complaints.Details{Title: "u"}
	err := svc.Create(ctx, reporter, complaints.CreateRequest{TargetType: "user", TargetID: id, Reason: "spam"})
	var de *domain.Error
	require.ErrorAs(t, err, &de)
	assert.Equal(t, "TOO_MANY_COMPLAINTS", de.Code)
}

func TestCallback_BlockGroupTutor(t *testing.T) {
	svc, repo, admin := setup()
	ctx := context.Background()
	group, tutor := uuid.New(), uuid.New()
	repo.targets[group] = &complaints.Details{Title: "IELTS", Text: "Репетитор: Anna"}
	repo.owners[group] = tutor
	require.NoError(t, svc.Create(ctx, uuid.New(), complaints.CreateRequest{TargetType: "group", TargetID: group, Reason: "danger"}))
	assert.Contains(t, strings.Join(callbackData(admin.sent[0].keyboard), " "), "c:blockowner:group:"+group.String())

	res, err := svc.HandleCallback(ctx, "c:blockowner:group:"+group.String(), "Murod")
	require.NoError(t, err)
	assert.True(t, repo.blocked[tutor], "репетитор группы заблокирован")
	assert.Equal(t, []string{"c:unblockowner:group:" + group.String()}, callbackData(res.Keyboard))

	_, err = svc.HandleCallback(ctx, "c:unblockowner:group:"+group.String(), "Murod")
	require.NoError(t, err)
	assert.False(t, repo.blocked[tutor])
}

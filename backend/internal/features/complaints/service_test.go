package complaints_test

import (
	"context"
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
	titles map[uuid.UUID]string
	rows   map[key]bool
}

func (r *memRepo) TargetTitle(_ context.Context, _ string, id uuid.UUID) (string, bool, error) {
	t, ok := r.titles[id]
	return t, ok, nil
}

func (r *memRepo) Create(_ context.Context, rep uuid.UUID, kind string, id uuid.UUID, _ string) (bool, error) {
	k := key{rep, kind, id}
	if r.rows[k] {
		return false, nil
	}
	r.rows[k] = true
	return true, nil
}

func (r *memRepo) CountByTarget(_ context.Context, kind string, id uuid.UUID) (int, error) {
	n := 0
	for k := range r.rows {
		if k.kind == kind && k.target == id {
			n++
		}
	}
	return n, nil
}

func (r *memRepo) CountByReporterSince(_ context.Context, rep uuid.UUID, _ time.Time) (int, error) {
	n := 0
	for k := range r.rows {
		if k.reporter == rep {
			n++
		}
	}
	return n, nil
}

func (r *memRepo) ReporterLabel(context.Context, uuid.UUID) (string, error) {
	return "Asilya (teacher)", nil
}

type memAdmin struct{ sent []string }

func (a *memAdmin) NotifyAdmins(_ context.Context, text string) error {
	a.sent = append(a.sent, text)
	return nil
}

func setup() (*complaints.Service, *memRepo, *memAdmin) {
	repo := &memRepo{titles: map[uuid.UUID]string{}, rows: map[key]bool{}}
	admin := &memAdmin{}
	return complaints.NewService(repo, admin), repo, admin
}

func TestCreate_NotifiesOwnersOnce(t *testing.T) {
	svc, repo, admin := setup()
	ctx := context.Background()
	reporter, group := uuid.New(), uuid.New()
	repo.titles[group] = "IELTS"
	req := complaints.CreateRequest{TargetType: "group", TargetID: group, Reason: "adult"}

	require.NoError(t, svc.Create(ctx, reporter, req))
	require.Len(t, admin.sent, 1)
	assert.Contains(t, admin.sent[0], "IELTS")
	assert.Contains(t, admin.sent[0], "непристойный")

	// Повторная жалоба того же человека — успех, но без второго сообщения.
	require.NoError(t, svc.Create(ctx, reporter, req))
	assert.Len(t, admin.sent, 1)
}

func TestCreate_Validation(t *testing.T) {
	svc, repo, _ := setup()
	ctx := context.Background()
	id := uuid.New()
	repo.titles[id] = "x"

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
		repo.titles[id] = "u"
		require.NoError(t, svc.Create(ctx, reporter, complaints.CreateRequest{TargetType: "user", TargetID: id, Reason: "spam"}))
	}
	id := uuid.New()
	repo.titles[id] = "u"
	err := svc.Create(ctx, reporter, complaints.CreateRequest{TargetType: "user", TargetID: id, Reason: "spam"})
	var de *domain.Error
	require.ErrorAs(t, err, &de)
	assert.Equal(t, "TOO_MANY_COMPLAINTS", de.Code)
}

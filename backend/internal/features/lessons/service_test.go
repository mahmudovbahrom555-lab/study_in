package lessons_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/features/lessons"
)

type memRepo struct {
	due       []lessons.DueLesson
	askedWD   int
	askedFrom string
	reminders map[string]bool
	notices   map[string]bool
	students  []uuid.UUID
	group     *domain.Group
}

func (r *memRepo) DueLessons(_ context.Context, wd int, from, _ string) ([]lessons.DueLesson, error) {
	r.askedWD, r.askedFrom = wd, from
	return r.due, nil
}
func (r *memRepo) ClaimReminder(_ context.Context, g uuid.UUID, d time.Time, s string) (bool, error) {
	k := g.String() + d.Format("2006-01-02") + s
	if r.reminders[k] {
		return false, nil
	}
	r.reminders[k] = true
	return true, nil
}
func (r *memRepo) StudentIDs(context.Context, uuid.UUID) ([]uuid.UUID, error) { return r.students, nil }
func (r *memRepo) ClaimNotice(_ context.Context, g, s uuid.UUID, d time.Time, kind string) (bool, error) {
	k := g.String() + s.String() + d.Format("2006-01-02") + kind
	if r.notices[k] {
		return false, nil
	}
	r.notices[k] = true
	return true, nil
}
func (r *memRepo) MemberGroup(_ context.Context, g, s uuid.UUID) (*domain.Group, error) {
	for _, id := range r.students {
		if id == s && r.group != nil && r.group.ID == g {
			return r.group, nil
		}
	}
	return nil, nil
}
func (r *memRepo) UserName(context.Context, uuid.UUID) (string, error) { return "Ali", nil }

type rec struct{ got []string }

func (r *rec) Notify(_ context.Context, u uuid.UUID, kind string, p map[string]string) error {
	r.got = append(r.got, u.String()+"|"+kind+"|"+p["group"]+"|"+p["time"]+p["student"])
	return nil
}

func TestReminders_OncePerLesson_TashkentTime(t *testing.T) {
	st := uuid.New()
	gid := uuid.New()
	repo := &memRepo{reminders: map[string]bool{}, notices: map[string]bool{}, students: []uuid.UUID{st},
		due: []lessons.DueLesson{{GroupID: gid, GroupName: "English A1", StartTime: "17:00"}}}
	r := &rec{}
	svc := lessons.NewService(repo, r)

	// 11:00 UTC в понедельник = 16:00 в Ташкенте → ищем занятия с 17:00.
	now := time.Date(2026, 12, 7, 11, 0, 0, 0, time.UTC)
	n, err := svc.SendReminders(context.Background(), now)
	require.NoError(t, err)
	assert.Equal(t, 1, n)
	assert.Equal(t, 1, repo.askedWD, "понедельник")
	assert.Equal(t, "17:00", repo.askedFrom)
	assert.Equal(t, []string{st.String() + "|lesson_soon|English A1|17:00"}, r.got)

	n, _ = svc.SendReminders(context.Background(), now.Add(time.Minute))
	assert.Zero(t, n, "второй раз о том же занятии не напоминаем")
	assert.Len(t, r.got, 1)
}

func TestNotice_ToTutorOncePerDayAndKind(t *testing.T) {
	st, teacher, gid := uuid.New(), uuid.New(), uuid.New()
	repo := &memRepo{reminders: map[string]bool{}, notices: map[string]bool{}, students: []uuid.UUID{st},
		group: &domain.Group{ID: gid, TeacherID: teacher, Name: "Math"}}
	r := &rec{}
	svc := lessons.NewService(repo, r)
	ctx := context.Background()

	require.NoError(t, svc.Notice(ctx, gid, st, "late"))
	require.NoError(t, svc.Notice(ctx, gid, st, "late"))
	require.NoError(t, svc.Notice(ctx, gid, st, "absent"))
	assert.Equal(t, []string{teacher.String() + "|student_late|Math|Ali", teacher.String() + "|student_absent|Math|Ali"}, r.got)

	assert.ErrorIs(t, svc.Notice(ctx, gid, uuid.New(), "late"), domain.ErrForbidden, "не участник группы")
	assert.ErrorIs(t, svc.Notice(ctx, gid, st, "sick"), domain.ErrValidation)
}
